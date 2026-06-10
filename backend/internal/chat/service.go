package chat

import (
	"context"
	"database/sql"
	"time"

	"github.com/callerz/callerz/internal/models"
	"github.com/google/uuid"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) SaveMessage(ctx context.Context, roomID, userID, content string, replyTo *string) (*models.Message, error) {
	id := uuid.New().String()
	now := time.Now().UTC()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO messages (id, room_id, user_id, content, reply_to, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, roomID, userID, content, replyTo, now,
	)
	if err != nil {
		return nil, err
	}

	var displayName string
	_ = s.db.QueryRowContext(ctx, `SELECT display_name FROM users WHERE id = ?`, userID).Scan(&displayName)

	return &models.Message{
		ID: id, RoomID: roomID, UserID: userID, DisplayName: displayName,
		Content: content, ReplyTo: replyTo, CreatedAt: now,
	}, nil
}

func (s *Service) History(ctx context.Context, roomID string, limit int, before *time.Time) ([]models.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var rows *sql.Rows
	var err error
	if before != nil {
		rows, err = s.db.QueryContext(ctx, `
			SELECT m.id, m.room_id, m.user_id, u.display_name, m.content, m.reply_to, m.created_at
			FROM messages m INNER JOIN users u ON u.id = m.user_id
			WHERE m.room_id = ? AND m.created_at < ?
			ORDER BY m.created_at DESC LIMIT ?`, roomID, before, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT m.id, m.room_id, m.user_id, u.display_name, m.content, m.reply_to, m.created_at
			FROM messages m INNER JOIN users u ON u.id = m.user_id
			WHERE m.room_id = ?
			ORDER BY m.created_at DESC LIMIT ?`, roomID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []models.Message
	for rows.Next() {
		var m models.Message
		var replyTo sql.NullString
		if err := rows.Scan(&m.ID, &m.RoomID, &m.UserID, &m.DisplayName, &m.Content, &replyTo, &m.CreatedAt); err != nil {
			return nil, err
		}
		if replyTo.Valid {
			m.ReplyTo = &replyTo.String
		}
		msgs = append(msgs, m)
	}

	// Reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}
