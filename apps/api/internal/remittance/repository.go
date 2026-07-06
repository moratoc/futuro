package remittance

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, r *Remittance) error
	GetByID(ctx context.Context, id uuid.UUID) (*Remittance, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Remittance, error)
	UpdateState(ctx context.Context, id uuid.UUID, from, to State, actor string, metadata map[string]any) error
	SetQuote(ctx context.Context, id uuid.UUID, quoteID uuid.UUID) error
	SetError(ctx context.Context, id uuid.UUID, errorCode string) error
	RecordConnectorOperation(ctx context.Context, op *ConnectorOperation) error
	ListByCustomer(ctx context.Context, customerID uuid.UUID, limit, offset int) ([]*Remittance, error)
	List(ctx context.Context, stateFilter string, limit, offset int) ([]*Remittance, int, error)
	ListEvents(ctx context.Context, remittanceID uuid.UUID) ([]*Event, error)
}

type ConnectorOperation struct {
	ID              uuid.UUID
	RemittanceID    uuid.UUID
	ConnectorType   string
	ExternalRef     string
	Status          string
	RequestPayload  map[string]any
	ResponsePayload map[string]any
}
