package benchmarks

import (
	"context"
	"sync"
	"testing"
	"time"

	"lab-async-go/internal/async"
)

func BenchmarkCounter_Increment(b *testing.B) {
	counter := &async.Counter{}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			counter.Increment()
		}
	})
}

func BenchmarkWorkerPool_ProcessTasks(b *testing.B) {
	pool := async.NewWorkerPool(10)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tasks := []async.Task{{ID: i, Data: i}}
		pool.ProcessTasks(ctx, tasks, func(task async.Task) async.Result {
			return async.Result{TaskID: task.ID, Output: task.Data.(int) * 2}
		})
	}
}

func BenchmarkGoroutineCreation(b *testing.B) {
	var wg sync.WaitGroup
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = i
		}()
	}
	wg.Wait()
}

func BenchmarkChannelCommunication(b *testing.B) {
	ch := make(chan int, b.N)
	go func() {
		for i := 0; i < b.N; i++ {
			ch <- i
		}
		close(ch)
	}()

	b.ResetTimer()
	for range ch {
	}
}