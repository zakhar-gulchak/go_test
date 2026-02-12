package repo

import (
	"encoding/json"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"
	"go_test_task/internal/app/product/domain"
	"go_test_task/internal/models/m_outbox"
)

type OutboxRepo struct{}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

func (r *OutboxRepo) InsertMut(event domain.DomainEvent) *spanner.Mutation {
	payload, _ := json.Marshal(map[string]interface{}{
		"event_type":   event.EventType(),
		"aggregate_id": event.AggregateID(),
		"occurred_at":  event.OccurredAt().Format(time.RFC3339Nano),
	})

	data := &m_outbox.Data{
		EventID:     uuid.NewString(),
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     string(payload),
		Status:      "pending",
		CreatedAt:   event.OccurredAt(),
	}
	return m_outbox.InsertMut(data)
}
