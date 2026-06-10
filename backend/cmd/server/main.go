package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/db"
	"github.com/callerz/callerz/internal/server"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer database.Close()

	if cfg.Env == "development" {
		if err := db.SeedTestUsers(database, db.DefaultTestUsers); err != nil {
			log.Fatalf("seed test users: %v", err)
		}
	}

	var staticFS fs.FS
	if staticDir := os.Getenv("CALLERZ_STATIC_DIR"); staticDir == "" {
		// Embedded static can be added via go:embed in production builds
		staticFS = nil
	}

	srv := server.New(cfg, database)
	handler := srv.Router(staticFS)

	log.Printf("Callerz listening on %s (env=%s)", cfg.Addr(), cfg.Env)
	if err := http.ListenAndServe(cfg.Addr(), handler); err != nil {
		log.Fatal(err)
	}
}
