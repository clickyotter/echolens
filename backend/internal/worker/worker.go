package worker

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"sync"
)

type Job struct {
	Task tasks.Progress
	Run  func(context.Context, tasks.Progress) error
}
type Queue struct {
	jobs chan Job
	wg   sync.WaitGroup
}

func NewQueue(size int) *Queue { return &Queue{jobs: make(chan Job, size)} }
func (q *Queue) Enqueue(job Job) bool {
	select {
	case q.jobs <- job:
		return true
	default:
		return false
	}
}
func (q *Queue) Start(ctx context.Context, concurrency int) {
	for i := 0; i < concurrency; i++ {
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job := <-q.jobs:
					if job.Run != nil {
						_ = job.Run(ctx, job.Task)
					}
				}
			}
		}()
	}
}
func (q *Queue) Wait() { q.wg.Wait() }
