package queues

import (
	"context"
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
				log.Println("consume error:", err)
				continue
			}

			w.handle(job)
		}
	}()
}

func (w *Worker) handle(job *Job) {
	switch job.Type {
	case "welcome_email":
		email := job.Payload["email"]

		log.Printf("Sending welcome email to %v", email)
	default:
		log.Printf("Unknown job type: %s", job.Type)
	}
}
