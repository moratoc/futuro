package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID          uuid.UUID
	AggregateID uuid.UUID
	EventType   string
	Payload     map[string]any
	PublishedAt *time.Time
	CreatedAt   time.Time
}

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// Publish insere um evento no outbox dentro de uma transacção existente.
// O caller passa a transacção; o outbox não abre transacção própria.
func (s *Store) Publish(ctx context.Context, tx interface {
	Exec(ctx context.Context, sql string, args ...any) (interface{ RowsAffected() int64 }, error)
}, aggregateID uuid.UUID, eventType string, payload map[string]any) error {
	p, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("outbox: falha ao serializar payload: %w", err)
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO outbox_event (id, aggregate_id, event_type, payload)
		 VALUES ($1, $2, $3, $4)`,
		uuid.New(), aggregateID, eventType, p,
	)
	return err
}

// PublishDirect insere um evento sem transacção (para uso fora de saga).
func (s *Store) PublishDirect(ctx context.Context, aggregateID uuid.UUID, eventType string, payload map[string]any) error {
	p, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("outbox: falha ao serializar payload: %w", err)
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO outbox_event (id, aggregate_id, event_type, payload)
		 VALUES ($1, $2, $3, $4)`,
		uuid.New(), aggregateID, eventType, p,
	)
	return err
}

// PendingBatch devolve até `limit` eventos por publicar, ordenados por criação.
func (s *Store) PendingBatch(ctx context.Context, limit int) ([]*Event, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, aggregate_id, event_type, payload, created_at
		 FROM outbox_event
		 WHERE published_at IS NULL
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		e := &Event{}
		var p []byte
		if err := rows.Scan(&e.ID, &e.AggregateID, &e.EventType, &p, &e.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(p, &e.Payload); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// MarkPublished marca um evento como publicado.
func (s *Store) MarkPublished(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(ctx,
		`UPDATE outbox_event SET published_at = $1 WHERE id = $2`,
		now, id,
	)
	return err
}
