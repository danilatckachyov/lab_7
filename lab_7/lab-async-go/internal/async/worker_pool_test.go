package async

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestWorkerPool_BasicFunctionality(t *testing.T) {
	pool := NewWorkerPool(3)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tasks := []Task{
		{ID: 1, Data: "task1"},
		{ID: 2, Data: "task2"},
		{ID: 3, Data: "task3"},
	}

	processor := func(task Task) Result {
		time.Sleep(10 * time.Millisecond)
		return Result{
			TaskID: task.ID,
			Output: task.Data.(string) + "_processed",
		}
	}

	results := pool.ProcessTasks(ctx, tasks, processor)

	if len(results) != len(tasks) {
		t.Errorf("Expected %d results, got %d", len(tasks), len(results))
	}

	for _, result := range results {
		if result.Error != nil {
			t.Errorf("Unexpected error: %v", result.Error)
		}
	}
}

func TestWorkerPool_ConcurrentSubmission(t *testing.T) {
	pool := NewWorkerPool(5)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	totalTasks := 100

	processor := func(task Task) Result {
		return Result{
			TaskID: task.ID,
			Output: task.ID * 2,
		}
	}

	// Concurrent submission
	for i := 0; i < totalTasks; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			pool.Submit(Task{ID: id, Data: id})
		}(i)
	}

	wg.Wait()
	pool.Stop()

	results := make([]Result, 0, totalTasks)
	for result := range pool.GetResults() {
		results = append(results, result)
	}

	if len(results) != totalTasks {
		t.Errorf("Expected %d results, got %d", totalTasks, len(results))
	}
}

func TestWorkerPool_ErrorHandling(t *testing.T) {
	pool := NewWorkerPool(2)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	tasks := []Task{
		{ID: 1, Data: "success"},
		{ID: 2, Data: "error"},
	}

	processor := func(task Task) Result {
		if task.Data.(string) == "error" {
			return Result{
				TaskID: task.ID,
				Error:  errors.New("processing error"),
			}
		}
		return Result{
			TaskID: task.ID,
			Output: "success",
		}
	}

	results := pool.ProcessTasks(ctx, tasks, processor)

	if len(results) != len(tasks) {
		t.Errorf("Expected %d results, got %d", len(tasks), len(results))
	}

	hasError := false
	hasSuccess := false
	for _, result := range results {
		if result.Error != nil {
			hasError = true
		} else {
			hasSuccess = true
		}
	}

	if !hasError || !hasSuccess {
		t.Error("Expected both error and success results")
	}
}

func TestWorkerPool_ContextCancellation(t *testing.T) {
	pool := NewWorkerPool(3)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	tasks := make([]Task, 10)
	for i := 0; i < 10; i++ {
		tasks[i] = Task{ID: i, Data: "task"}
	}

	processor := func(task Task) Result {
		time.Sleep(100 * time.Millisecond) // Longer than context timeout
		return Result{TaskID: task.ID, Output: "processed"}
	}

	results := pool.ProcessTasks(ctx, tasks, processor)

	// Should get some results before cancellation
	if len(results) == 0 {
		t.Error("Expected some results before cancellation")
	}
}