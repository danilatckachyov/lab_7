package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestServer_Routes(t *testing.T) {
	server := NewServer(":0")

	// Test root endpoint
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Hello!") {
		t.Errorf("Expected 'Hello!' in response, got %s", w.Body.String())
	}

	// Test health endpoint
	req = httptest.NewRequest("GET", "/health", nil)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "OK" {
		t.Errorf("Expected 'OK', got %s", w.Body.String())
	}

	// Test stats endpoint
	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Total requests:") {
		t.Errorf("Expected 'Total requests:' in response, got %s", w.Body.String())
	}
}

func TestServer_ConcurrentRequests(t *testing.T) {
	server := NewServer(":0")

	// Simulate concurrent requests
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest("GET", "/", nil)
			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)
			done <- true
		}()
	}

	// Wait for all requests
	for i := 0; i < 10; i++ {
		<-done
	}

	if server.GetRequestCount() != 10 {
		t.Errorf("Expected 10 requests, got %d", server.GetRequestCount())
	}
}

func TestServer_GracefulShutdown(t *testing.T) {
	server := NewServer(":0")

	// Start server in goroutine
	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			t.Errorf("Server error: %v", err)
		}
	}()

	// Wait a bit for server to start
	time.Sleep(100 * time.Millisecond)

	// Create shutdown context
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Shutdown server
	if err := server.Stop(ctx); err != nil {
		t.Errorf("Shutdown error: %v", err)
	}
}