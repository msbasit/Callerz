package db

import (
	"context"
	"database/sql"
	"log"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type SeedUser struct {
	Email       string
	Password    string
	DisplayName string
}

// DefaultTestUsers are pre-created in development for quick login.
var DefaultTestUsers = []SeedUser{
	{Email: "alice@test.local", Password: "test1234", DisplayName: "Alice"},
	{Email: "bob@test.local", Password: "test1234", DisplayName: "Bob"},
}

func SeedTestUsers(db *sql.DB, users []SeedUser) error {
	ctx := context.Background()
	for _, u := range users {
		email := strings.ToLower(strings.TrimSpace(u.Email))
		var exists int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
		if err != nil {
			return err
		}

		id := uuid.New().String()
		_, err = db.ExecContext(ctx,
			`INSERT INTO users (id, email, password_hash, display_name) VALUES (?, ?, ?, ?)`,
			id, email, string(hash), u.DisplayName,
		)
		if err != nil {
			return err
		}
		log.Printf("seed: created test user %s (%s)", u.DisplayName, email)
	}
	return nil
}
