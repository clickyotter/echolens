package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
	key    string
}

func NewRedisQueue(client *redis.Client, key string) *RedisQueue {
	return &RedisQueue{client: client, key: key}
}
func (r *RedisQueue) Enqueue(ctx context.Context, p tasks.Progress) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return r.client.RPush(ctx, r.key, data).Err()
}
func (r *RedisQueue) Dequeue(ctx context.Context) (tasks.Progress, error) {
	values, err := r.client.BLPop(ctx, 0, r.key).Result()
	if err != nil {
		return tasks.Progress{}, err
	}
	var p tasks.Progress
	if err = json.Unmarshal([]byte(values[1]), &p); err != nil {
		return p, fmt.Errorf("decode task: %w", err)
	}
	return p, nil
}
