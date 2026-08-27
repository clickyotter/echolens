package worker

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"testing"
	"time"
)

func TestQueueRunsJobs(t *testing.T) {
	q := NewQueue(1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q.Start(ctx, 1)
	done := make(chan bool, 1)
	if !q.Enqueue(Job{Task: tasks.Progress{ID: "t"}, Run: func(context.Context, tasks.Progress) error { done <- true; return nil }}) {
		t.Fatal("enqueue failed")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("job did not run")
	}
}
