package storage

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/models"
	"github.com/google/uuid"
)

var allowedMimes = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
	"application/pdf": true,
	"text/plain": true,
	"video/mp4": true, "video/webm": true,
	"audio/mpeg": true, "audio/ogg": true, "audio/webm": true,
}

type Service struct {
	db  *sql.DB
	cfg *config.Config
}

func NewService(db *sql.DB, cfg *config.Config) *Service {
	_ = os.MkdirAll(cfg.UploadDir, 0755)
	return &Service{db: db, cfg: cfg}
}

func (s *Service) Save(ctx context.Context, roomID, userID string, filename string, r io.Reader, size int64) (*models.FileMeta, error) {
	if size > s.cfg.MaxUploadMB*1024*1024 {
		return nil, fmt.Errorf("file too large")
	}

	ext := filepath.Ext(filename)
	stored := uuid.New().String() + ext
	destPath := filepath.Join(s.cfg.UploadDir, stored)

	f, err := os.Create(destPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	written, err := io.Copy(f, io.LimitReader(r, s.cfg.MaxUploadMB*1024*1024+1))
	if err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}
	if written > s.cfg.MaxUploadMB*1024*1024 {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("file too large")
	}

	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	base := strings.Split(mimeType, ";")[0]
	if !allowedMimes[base] {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("file type not allowed")
	}

	id := uuid.New().String()
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO files (id, room_id, user_id, filename, stored_name, mime_type, size_bytes, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, roomID, userID, filename, stored, base, written, now,
	)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, err
	}

	return &models.FileMeta{
		ID: id, RoomID: roomID, UserID: userID, Filename: filename,
		MimeType: base, SizeBytes: written,
		URL: fmt.Sprintf("/api/v1/files/%s", id), CreatedAt: now,
	}, nil
}

func (s *Service) List(ctx context.Context, roomID string) ([]models.FileMeta, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, user_id, filename, mime_type, size_bytes, created_at FROM files WHERE room_id = ? ORDER BY created_at DESC`,
		roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.FileMeta
	for rows.Next() {
		var f models.FileMeta
		if err := rows.Scan(&f.ID, &f.RoomID, &f.UserID, &f.Filename, &f.MimeType, &f.SizeBytes, &f.CreatedAt); err != nil {
			return nil, err
		}
		f.URL = fmt.Sprintf("/api/v1/files/%s", f.ID)
		files = append(files, f)
	}
	return files, nil
}

func (s *Service) Open(ctx context.Context, fileID string) (*models.FileMeta, string, error) {
	var f models.FileMeta
	var stored string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, room_id, user_id, filename, stored_name, mime_type, size_bytes, created_at FROM files WHERE id = ?`, fileID,
	).Scan(&f.ID, &f.RoomID, &f.UserID, &f.Filename, &stored, &f.MimeType, &f.SizeBytes, &f.CreatedAt)
	if err != nil {
		return nil, "", err
	}
	return &f, filepath.Join(s.cfg.UploadDir, stored), nil
}

func (s *Service) CleanupOld(ctx context.Context) error {
	cutoff := time.Now().AddDate(0, 0, -s.cfg.UploadRetentionDays)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, stored_name FROM files WHERE created_at < ?`, cutoff)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, stored string
		if err := rows.Scan(&id, &stored); err != nil {
			continue
		}
		_ = os.Remove(filepath.Join(s.cfg.UploadDir, stored))
		_, _ = s.db.ExecContext(ctx, `DELETE FROM files WHERE id = ?`, id)
	}
	return nil
}

func ServeFile(w http.ResponseWriter, path, mimeType, filename string) {
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	http.ServeFile(w, &http.Request{}, path)
}
