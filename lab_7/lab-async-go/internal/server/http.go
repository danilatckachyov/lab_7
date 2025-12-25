package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type Server struct {
	router      *http.ServeMux
	requestCount int64
	server      *http.Server
}

func NewServer(addr string) *Server {
	s := &Server{
		router: http.NewServeMux(),
	}
	s.setupRoutes()
	s.server = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/", s.handleRoot)
	s.router.HandleFunc("/health", s.handleHealth)
	s.router.HandleFunc("/stats", s.handleStats)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&s.requestCount, 1)
	fmt.Fprintf(w, "Hello! Request count: %d\n", atomic.LoadInt64(&s.requestCount))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	count := atomic.LoadInt64(&s.requestCount)
	fmt.Fprintf(w, "Total requests: %d", count)
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *Server) GetRequestCount() int64 {
	return atomic.LoadInt64(&s.requestCount)
}