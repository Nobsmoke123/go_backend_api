package queues

import (
	"context"
	"fmt"
	"log"
)

type Worker struct {
	queue *RedisQueue
}

func NewWorker(
	queue *RedisQueue,
) *Worker {
	return &Worker{
		queue: queue,
	}
}

func (w *Worker) Start(ctx context.Context) {
	go func() {
		for {
			job, err := w.queue.Consume(ctx)

			if err != nil {
				log.Println("JOB_QUEUE: consume error:", err)
				continue
			}

			err = w.handle(job)

			if err != nil {
				w.handleFailure(ctx, job, err)
			}
		}
	}()
}

func (w *Worker) handleFailure(ctx context.Context, job *Job, err error) {
	log.Printf("JOB_QUEUE: Job failed: %v", err)

	// Increment the retry count
	job.RetryCount++

	if job.RetryCount > MaxRetries {
		log.Printf("JOB_QUEUE: Sending job to DLQ.")

		_ = w.queue.PublishToDeadLetterQueue(ctx, *job)
		return
	}

	// Queue the job again for retry.
	_ = w.queue.Publish(
		ctx,
		*job,
	)
}

func (w *Worker) handle(job *Job) error {
	switch job.Type {
	case "welcome_email":
		email := job.Payload["email"]

		log.Printf("JOB_QUEUE: Sending welcome email to %v", email)
		return nil
	default:
		log.Printf("JOB_QUEUE: Unknown job type: %s", job.Type)
		return fmt.Errorf("JOB_QUEUE: unknown job type: %s", job.Type)
	}
}
