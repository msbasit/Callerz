package meetings

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/models"
	"github.com/google/uuid"
)

var (
	ErrRoomNotFound   = errors.New("room not found")
	ErrNotMember      = errors.New("not a room member")
	ErrRoomFull       = errors.New("room is full")
	ErrInvalidInvite  = errors.New("invalid or expired invite")
)

type Service struct {
	db  *sql.DB
	cfg *config.Config
}

func NewService(db *sql.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

func (s *Service) CreateRoom(ctx context.Context, ownerID, name string, isPublic bool) (*models.Room, error) {
	id := uuid.New().String()
	slug := generateSlug()
	maxP := s.cfg.MaxRoomParticipants

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO rooms (id, slug, name, owner_id, is_public, max_participants) VALUES (?, ?, ?, ?, ?, ?)`,
		id, slug, name, ownerID, boolToInt(isPublic), maxP,
	)
	if err != nil {
		return nil, err
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO room_members (room_id, user_id, role) VALUES (?, ?, 'owner')`, id, ownerID,
	)
	if err != nil {
		return nil, err
	}

	return s.GetRoomBySlug(ctx, slug)
}

func (s *Service) ListRooms(ctx context.Context, userID string) ([]models.Room, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.id, r.slug, r.name, r.owner_id, r.is_public, r.max_participants, r.created_at,
		       (SELECT COUNT(*) FROM room_members rm WHERE rm.room_id = r.id) as member_count
		FROM rooms r
		INNER JOIN room_members rm ON rm.room_id = r.id AND rm.user_id = ?
		ORDER BY r.updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var r models.Room
		var isPublic int
		if err := rows.Scan(&r.ID, &r.Slug, &r.Name, &r.OwnerID, &isPublic, &r.MaxParticipants, &r.CreatedAt, &r.MemberCount); err != nil {
			return nil, err
		}
		r.IsPublic = isPublic == 1
		rooms = append(rooms, r)
	}
	return rooms, nil
}

func (s *Service) GetRoomBySlug(ctx context.Context, slug string) (*models.Room, error) {
	var r models.Room
	var isPublic int
	err := s.db.QueryRowContext(ctx, `
		SELECT r.id, r.slug, r.name, r.owner_id, r.is_public, r.max_participants, r.created_at,
		       (SELECT COUNT(*) FROM room_members rm WHERE rm.room_id = r.id)
		FROM rooms r WHERE r.slug = ?`, slug,
	).Scan(&r.ID, &r.Slug, &r.Name, &r.OwnerID, &isPublic, &r.MaxParticipants, &r.CreatedAt, &r.MemberCount)
	if err == sql.ErrNoRows {
		return nil, ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}
	r.IsPublic = isPublic == 1
	return &r, nil
}

func (s *Service) IsMember(ctx context.Context, roomID, userID string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM room_members WHERE room_id = ? AND user_id = ?`, roomID, userID,
	).Scan(&count)
	return count > 0, err
}

func (s *Service) JoinRoom(ctx context.Context, slug, userID string) (*models.Room, error) {
	room, err := s.GetRoomBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	member, err := s.IsMember(ctx, room.ID, userID)
	if err != nil {
		return nil, err
	}
	if member {
		return room, nil
	}

	if room.MemberCount >= room.MaxParticipants {
		return nil, ErrRoomFull
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO room_members (room_id, user_id, role) VALUES (?, ?, 'member')`, room.ID, userID,
	)
	if err != nil {
		return nil, err
	}
	return s.GetRoomBySlug(ctx, slug)
}

func (s *Service) JoinByInvite(ctx context.Context, token, userID string) (*models.Room, error) {
	var roomID, slug string
	var expiresAt sql.NullTime
	var maxUses sql.NullInt64
	var useCount int

	err := s.db.QueryRowContext(ctx, `
		SELECT it.room_id, r.slug, it.expires_at, it.max_uses, it.use_count
		FROM invite_tokens it
		INNER JOIN rooms r ON r.id = it.room_id
		WHERE it.token = ?`, token,
	).Scan(&roomID, &slug, &expiresAt, &maxUses, &useCount)
	if err == sql.ErrNoRows {
		return nil, ErrInvalidInvite
	}
	if err != nil {
		return nil, err
	}

	if expiresAt.Valid && time.Now().After(expiresAt.Time) {
		return nil, ErrInvalidInvite
	}
	if maxUses.Valid && int64(useCount) >= maxUses.Int64 {
		return nil, ErrInvalidInvite
	}

	room, err := s.JoinRoom(ctx, slug, userID)
	if err != nil {
		return nil, err
	}

	_, _ = s.db.ExecContext(ctx, `UPDATE invite_tokens SET use_count = use_count + 1 WHERE token = ?`, token)
	return room, nil
}

func (s *Service) CreateInvite(ctx context.Context, slug, creatorID string, expiresHours *int, maxUses *int) (string, error) {
	room, err := s.GetRoomBySlug(ctx, slug)
	if err != nil {
		return "", err
	}

	member, err := s.IsMember(ctx, room.ID, creatorID)
	if err != nil || !member {
		return "", ErrNotMember
	}

	token := generateToken(16)
	id := uuid.New().String()

	var expiresAt interface{}
	if expiresHours != nil {
		expiresAt = time.Now().Add(time.Duration(*expiresHours) * time.Hour)
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO invite_tokens (id, room_id, token, created_by, expires_at, max_uses) VALUES (?, ?, ?, ?, ?, ?)`,
		id, room.ID, token, creatorID, expiresAt, maxUses,
	)
	return token, err
}

func generateSlug() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func SlugValid(slug string) bool {
	slug = strings.TrimSpace(slug)
	return len(slug) >= 4 && len(slug) <= 32
}
