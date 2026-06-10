package middleware

import (
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	mu       sync.Mutex
	clients  map[string]*clientLimit
	limit    int
	window   time.Duration
}

type clientLimit struct {
	count   int
	resetAt time.Time
}

func RateLimit(rpm int) func(http.Handler) http.Handler {
	rl := &rateLimiter{
		clients: make(map[string]*clientLimit),
		limit:   rpm,
		window:  time.Minute,
	}
	return rl.middleware
}

func (rl *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			ip = fwd
		}

		rl.mu.Lock()
		now := time.Now()
		cl, ok := rl.clients[ip]
		if !ok || now.After(cl.resetAt) {
			cl = &clientLimit{count: 0, resetAt: now.Add(rl.window)}
			rl.clients[ip] = cl
		}
		cl.count++
		allowed := cl.count <= rl.limit
		rl.mu.Unlock()

		if !allowed {
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=*, microphone=*, display-capture=*")
		next.ServeHTTP(w, r)
	})
}
