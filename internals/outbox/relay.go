package outbox

import (
	"context"
	"log"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/events"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
)

type OutboxWorker struct {
	eventBus         events.EventBusInterface
	outboxRepository repositories.OutboxPostgresRepository
}

func NewOutboxWorker(eventBus events.EventBusInterface, outboxRepository repositories.OutboxPostgresRepository) *OutboxWorker {
	return &OutboxWorker{
		eventBus:         eventBus,
		outboxRepository: outboxRepository,
	}
}

func (ow *OutboxWorker) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)

		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ow.processPendingEvents(ctx)
			}
		}
	}()
}

func (ow *OutboxWorker) processPendingEvents(ctx context.Context) {
	unprocessedEvents, err := ow.outboxRepository.GetPendingEvents(ctx)
	if err != nil {
		return
	}

	for _, event := range unprocessedEvents {
		userIdFloat, ok := event.Payload["user_id"].(float64)
		if !ok {
			continue
		}

		userId := int(userIdFloat)

		// Publish the event
		ow.eventBus.Publish(events.Event{
			Type: event.EventType,
			Payload: map[string]interface{}{
				"email":   event.Payload["email"],
				"user_id": userId,
			},
		})

		// Marked event as processed.
		err := ow.outboxRepository.MarkProcessed(ctx, event.ID)
		if err != nil {
			log.Printf("OUTBOX: processed failed event_id=%s type=%s err=%v", event.ID, event.EventType, err)
			continue
		}
	}
}
