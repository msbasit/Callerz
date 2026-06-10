package server

import (
	"database/sql"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/callerz/callerz/internal/auth"
	"github.com/callerz/callerz/internal/chat"
	"github.com/callerz/callerz/internal/config"
	"github.com/callerz/callerz/internal/meetings"
	"github.com/callerz/callerz/internal/media"
	"github.com/callerz/callerz/internal/middleware"
	"github.com/callerz/callerz/internal/storage"
	"github.com/callerz/callerz/internal/ws"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Server struct {
	cfg *config.Config
	db  *sql.DB
	hub *ws.Hub
}

func New(cfg *config.Config, db *sql.DB) *Server {
	authSvc := auth.NewService(db, cfg)
	meetingSvc := meetings.NewService(db, cfg)
	chatSvc := chat.NewService(db)
	hub := ws.NewHub(authSvc, meetingSvc, chatSvc)

	s := &Server{cfg: cfg, db: db, hub: hub}
	go hub.Run()
	return s
}

func (s *Server) Router(staticFS fs.FS) http.Handler {
	cfg := s.cfg

	authSvc := auth.NewService(s.db, cfg)
	meetingSvc := meetings.NewService(s.db, cfg)
	mediaSvc := media.NewService(cfg)
	storageSvc := storage.NewService(s.db, cfg)

	authHandler := auth.NewHandler(authSvc)
	meetingHandler := meetings.NewHandler(meetingSvc, mediaSvc)
	storageHandler := storage.NewHandler(storageSvc, meetingSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.RateLimit(cfg.RateLimitRPM))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.PublicURL, "http://localhost:5173", "http://localhost:8080"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.With(authSvc.Middleware).Get("/me", authHandler.Me)
		})

		r.Group(func(r chi.Router) {
			r.Use(authSvc.Middleware)

			r.Route("/rooms", func(r chi.Router) {
				r.Post("/", meetingHandler.Create)
				r.Get("/", meetingHandler.List)
				r.Get("/{slug}", meetingHandler.Get)
				r.Post("/{slug}/join", meetingHandler.Join)
				r.Post("/{slug}/invite", meetingHandler.CreateInvite)
				r.Post("/join-invite", meetingHandler.JoinInvite)
				r.Get("/{slug}/files", storageHandler.List)
				r.Post("/{slug}/files", storageHandler.Upload)
			})

			r.Get("/webrtc/ice", meetingHandler.ICEConfig)
			r.Get("/files/{id}", storageHandler.Download)
		})
	})

	r.Get("/ws", s.hub.HandleWS)

	// Static frontend
	if staticFS != nil {
		r.Get("/*", spaHandler(staticFS))
	} else if dir := os.Getenv("CALLERZ_STATIC_DIR"); dir != "" {
		r.Get("/*", spaFileHandler(dir))
	}

	return r
}

func spaHandler(staticFS fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(staticFS))
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(staticFS, path); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	}
}

func spaFileHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		http.ServeFile(w, r, path)
	}
}
