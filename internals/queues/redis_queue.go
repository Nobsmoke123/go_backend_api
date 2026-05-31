package queues

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type RedisQueueInterface interface {
	Publish(ctx context.Context, job Job) error
	Consume(ctx context.Context) (*Job, error)
	PublishToDeadLetterQueue(ctx context.Context, job Job) error
}

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(
	client *redis.Client,
) *RedisQueue {
	return &RedisQueue{
		client: client,
	}
}

func (rq *RedisQueue) Publish(ctx context.Context, job Job) error {
	payload, err := json.Marshal(job)

	if err != nil {
		return err
	}

	return rq.client.LPush(ctx, "jobs", payload).Err()
}

func (rq *RedisQueue) Consume(ctx context.Context) (*Job, error) {
	result, err := rq.client.BRPop(ctx, 0, "jobs").Result()

	if err != nil {
		return nil, err
	}

	var job Job

	err = json.Unmarshal([]byte(result[1]), &job)

	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (rq *RedisQueue) PublishToDeadLetterQueue(ctx context.Context, job Job) error {
	payload, err := json.Marshal(job)

	if err != nil {
		return err
	}

	return rq.client.LPush(
		ctx,
		"dead_letter_queue",
		payload,
	).Err()
}
