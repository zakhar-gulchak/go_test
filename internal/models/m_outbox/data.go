package m_outbox

import (
	"encoding/json"
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string // JSON string
	Status      string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

func InsertMut(d *Data) *spanner.Mutation {
	return spanner.InsertMap(TableName, map[string]interface{}{
		EventID:     d.EventID,
		EventType:   d.EventType,
		AggregateID: d.AggregateID,
		Payload:     spanner.NullJSON{Value: json.RawMessage(d.Payload), Valid: true},
		Status:      d.Status,
		CreatedAt:   d.CreatedAt,
		ProcessedAt: d.ProcessedAt,
	})
}
