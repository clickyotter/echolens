package worker

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"github.com/redis/go-redis/v9"
	"log"
)

type Handler func(context.Context, tasks.Progress) error
type RedisWorker struct {
	Queue   *RedisQueue
	Handler Handler
	Logger  *log.Logger
}

func (w *RedisWorker) Run(ctx context.Context) error {
	if w.Queue == nil || w.Handler == nil {
		return nil
	}
	for {
		task, err := w.Queue.Dequeue(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if w.Logger != nil {
				w.Logger.Printf("redis dequeue: %v", err)
			}
			continue
		}
		if err = w.Handler(ctx, task); err != nil && w.Logger != nil {
			w.Logger.Printf("task %s failed: %v", task.ID, err)
		}
	}
}
func NewRedisClient(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opts), nil
}
