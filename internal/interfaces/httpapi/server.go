package httpapi

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

//go:embed web/*
var webAssets embed.FS

type SnapshotProvider interface {
	Snapshot(context.Context) (domain.Snapshot, error)
}

type Server struct {
	dashboard SnapshotProvider
	logger    *slog.Logger
	static    http.Handler
}

func New(dashboard SnapshotProvider, logger *slog.Logger) *Server {
	sub, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(err)
	}
	return &Server{dashboard: dashboard, logger: logger, static: http.FileServer(http.FS(sub))}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/v1/snapshot", s.snapshot)
	mux.HandleFunc("GET /api/v1/events", s.events)
	mux.Handle("GET /", s.static)
	return securityHeaders(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	data, err := s.dashboard.Snapshot(ctx)
	if err != nil {
		s.logger.Error("snapshot failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "dashboard data unavailable"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	send := func() bool {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		data, err := s.dashboard.Snapshot(ctx)
		if err != nil {
			_, _ = w.Write([]byte("event: warning\ndata: {\"message\":\"data temporarily unavailable\"}\n\n"))
			flusher.Flush()
			return true
		}
		payload, _ := json.Marshal(data)
		if _, err := w.Write(append(append([]byte("event: snapshot\ndata: "), payload...), []byte("\n\n")...)); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send() {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; connect-src 'self'; img-src 'self' data:; font-src 'self'")
		next.ServeHTTP(w, r)
	})
}
