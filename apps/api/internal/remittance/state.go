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
	ID             uuid.UUID
	IdempotencyKey string
	CustomerID     uuid.UUID
	BeneficiaryID  uuid.UUID
	QuoteID        *uuid.UUID
	State          State
	StateUpdatedAt time.Time
	ErrorCode      string
	CreatedAt      time.Time
}

type Event struct {
	ID           uuid.UUID
	RemittanceID uuid.UUID
	FromState    State
	ToState      State
	Actor        string
	Metadata     map[string]any
	CreatedAt    time.Time
}
