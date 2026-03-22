package queue

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

const QueueName = "convert-mp3:jobs"

type Queue struct {
	client *redis.Client
}

func New(client *redis.Client) *Queue {
	return &Queue{client: client}
}

func (q *Queue) Enqueue(ctx context.Context, jobID string) error {
	return q.client.RPush(ctx, QueueName, jobID).Err()
}

func (q *Queue) Dequeue(ctx context.Context) (string, error) {
	result, err := q.client.BLPop(ctx, 0, QueueName).Result()
	if err != nil {
		return "", err
	}
	if len(result) < 2 {
		return "", redis.Nil
	}
	return result[1], nil
}

type JobPayload struct {
	JobID string `json:"job_id"`
}

func (q *Queue) EnqueuePayload(ctx context.Context, payload JobPayload) error {
	b, _ := json.Marshal(payload)
	return q.client.RPush(ctx, QueueName, string(b)).Err()
}
