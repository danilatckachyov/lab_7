package integration

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"lab-async-go/internal/async"
	"lab-async-go/internal/server"
)

func TestIntegration_WorkerPoolWithHTTPServer(t *testing.T) {
	// Запускаем сервер
	srv := server.NewServer(":0")
	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			t.Errorf("Server error: %v", err)
		}
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		srv.Stop(ctx)
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Create worker pool to make requests
	pool := async.NewWorkerPool(5)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tasks := make([]async.Task, 10)
	for i := 0; i < 10; i++ {
		tasks[i] = async.Task{ID: i, Data: fmt.Sprintf("http://localhost%s/", srv.server.Addr)}
	}

	processor := func(task async.Task) async.Result {
		url := task.Data.(string)
		resp, err := http.Get(url)
		if err != nil {
			return async.Result{TaskID: task.ID, Error: err}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return async.Result{TaskID: task.ID, Error: err}
		}

		return async.Result{TaskID: task.ID, Output: string(body)}
	}

	results := pool.ProcessTasks(ctx, tasks, processor)

	if len(results) != len(tasks) {
		t.Errorf("Expected %d results, got %d", len(tasks), len(results))
	}

	for _, result := range results {
		if result.Error != nil {
			t.Errorf("Request error: %v", result.Error)
		}
		if result.Output == nil {
			t.Error("Expected response body")
		}
	}
}

func TestIntegration_LoadTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping load test in short mode")
	}

	srv := server.NewServer(":0")
	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			t.Errorf("Server error: %v", err)
		}
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		srv.Stop(ctx)
	}()

	time.Sleep(100 * time.Millisecond)

	pool := async.NewWorkerPool(20)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	numRequests := 100
	tasks := make([]async.Task, numRequests)
	for i := 0; i < numRequests; i++ {
		tasks[i] = async.Task{ID: i, Data: fmt.Sprintf("http://localhost%s/", srv.server.Addr)}
	}

	start := time.Now()
	results := pool.ProcessTasks(ctx, tasks, func(task async.Task) async.Result {
		url := task.Data.(string)
		resp, err := http.Get(url)
		if err != nil {
			return async.Result{TaskID: task.ID, Error: err}
		}
		resp.Body.Close()
		return async.Result{TaskID: task.ID, Output: "ok"}
	})
	duration := time.Since(start)

	if len(results) != numRequests {
		t.Errorf("Expected %d results, got %d", numRequests, len(results))
	}

	t.Logf("Load test completed in %v, %d requests", duration, numRequests)
}