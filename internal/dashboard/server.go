// Package dashboard provides an embedded HTTP server for monitoring Djinn.
package dashboard

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Server is an embedded HTTP dashboard server.
type Server struct {
	httpServer *http.Server
	handler    *Handler
	port       int
}

// NewServer creates a new dashboard server on localhost only.
func NewServer(port int, handler *Handler) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.handleIndex)
	mux.HandleFunc("/api/status", handler.handleStatus)
	mux.HandleFunc("/api/health", handler.handleHealth)

	return &Server{
		httpServer: &http.Server{
			Addr:         fmt.Sprintf("127.0.0.1:%d", port),
			Handler:      mux,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		handler: handler,
		port:    port,
	}
}

// Start begins serving the dashboard in the background.
func (s *Server) Start() {
	go func() {
		log.Printf("[dashboard] Listening on http://127.0.0.1:%d", s.port)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[dashboard] Error: %v", err)
		}
	}()
}

// Stop gracefully shuts down the dashboard.
func (s *Server) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.httpServer.Shutdown(ctx)
}
