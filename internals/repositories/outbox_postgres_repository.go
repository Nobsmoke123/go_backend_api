package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
)

type OutboxPostgresRepository struct {
	db *sql.DB
}

func NewOutboxPostgresRepository(db *sql.DB) *OutboxPostgresRepository {
	return &OutboxPostgresRepository{
		db: db,
	}
}

func (o *OutboxPostgresRepository) MarkProcessed(ctx context.Context, id string) error {
	query := `UPDATE outbox_events SET processed_at = NOW() WHERE id=$1`

	_, err := o.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	// Store processed event ids in a redis set.

	return nil
}

func (o *OutboxPostgresRepository) GetPendingEvents(ctx context.Context) ([]models.OutboxEvent, error) {
	query := `SELECT id, event_type, payload, created_at, processed_at FROM outbox_events WHERE processed_at IS NULL ORDER BY created_at ASC`

	rows, err := o.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var outboxEvents []models.OutboxEvent

	for rows.Next() {
		var outboxEvent models.OutboxEvent

		var rawPayload []byte

		err := rows.Scan(
			&outboxEvent.ID,
			&outboxEvent.EventType,
			&rawPayload,
			&outboxEvent.CreatedAt,
			&outboxEvent.ProcessedAt,
		)

		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(rawPayload, &outboxEvent.Payload)

		if err != nil {
			return nil, err
		}

		outboxEvents = append(outboxEvents, outboxEvent)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return outboxEvents, nil
}
