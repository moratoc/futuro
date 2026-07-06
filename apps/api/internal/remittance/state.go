package remittance

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidTransition = errors.New("transição de estado inválida")

type State string

const (
	StateInitiated        State = "initiated"
	StateQuoted           State = "quoted"
	StateCollected        State = "collected"
	StateComplianceCheck  State = "compliance_check"
	StatePaid             State = "paid"
	StateReconciled       State = "reconciled"
	StateFailed           State = "failed"
	StateCompensated      State = "compensated"
)

// validTransitions define as transições permitidas.
var validTransitions = map[State][]State{
	StateInitiated:       {StateQuoted, StateFailed},
	StateQuoted:          {StateCollected, StateFailed},
	StateCollected:       {StateComplianceCheck, StateFailed},
	StateComplianceCheck: {StatePaid, StateFailed},
	StatePaid:            {StateReconciled},
	StateFailed:          {StateCompensated},
}

func (s State) CanTransitionTo(next State) bool {
	allowed, ok := validTransitions[s]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == next {
			return true
		}
	}
	return false
}

type Remittance struct {
	ID             uuid.UUID  `json:"id"`
	IdempotencyKey string     `json:"-"`
	CustomerID     uuid.UUID  `json:"customer_id"`
	BeneficiaryID  uuid.UUID  `json:"beneficiary_id"`
	QuoteID        *uuid.UUID `json:"quote_id,omitempty"`
	State          State      `json:"state"`
	StateUpdatedAt time.Time  `json:"state_updated_at"`
	ErrorCode      string     `json:"error_code,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Event struct {
	ID           uuid.UUID      `json:"id"`
	RemittanceID uuid.UUID      `json:"remittance_id"`
	FromState    State          `json:"from_state"`
	ToState      State          `json:"to_state"`
	Actor        string         `json:"actor"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}
