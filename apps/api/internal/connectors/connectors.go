package connectors

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ConnectorResult struct {
	ExternalRef string
	Metadata    map[string]any
}

// --- Collection ---

type CollectionRequest struct {
	RemittanceID   uuid.UUID
	AmountMinor    int64
	Currency       string
	CustomerRef    string
	IdempotencyKey string
}

type RefundRequest struct {
	AmountMinor int64
	Currency    string
	Reason      string
}

type CollectionConnector interface {
	Collect(ctx context.Context, req CollectionRequest) (ConnectorResult, error)
	Refund(ctx context.Context, externalRef string, req RefundRequest) error
}

// --- Payout ---

type PayoutRequest struct {
	RemittanceID    uuid.UUID
	BeneficiaryName string
	LookupKeyType   string
	LookupKey       string
	SponsorAccountID string
	AmountMinor     int64
	Currency        string
	IdempotencyKey  string
}

type PayoutStatus struct {
	ExternalRef string
	Status      string
	UpdatedAt   time.Time
}

type PayoutConnector interface {
	Pay(ctx context.Context, req PayoutRequest) (ConnectorResult, error)
	Status(ctx context.Context, externalRef string) (PayoutStatus, error)
	Reverse(ctx context.Context, externalRef string) error
}

// --- FX ---

type QuoteRequest struct {
	FromCurrency   string
	ToCurrency     string
	AmountMinor    int64
}

type Quote struct {
	ID             uuid.UUID
	FromCurrency   string
	ToCurrency     string
	Rate           string // NUMERIC como string para preservar precisão
	FeeMinor       int64
	FeeCurrency    string
	AmountInMinor  int64
	AmountOutMinor int64
	ExpiresAt      time.Time
}

type FxConnector interface {
	GetQuote(ctx context.Context, req QuoteRequest) (Quote, error)
}

// --- KYC ---

type KYCRequest struct {
	CustomerID     uuid.UUID
	FullName       string
	DateOfBirth    string // YYYY-MM-DD
	Nationality    string // ISO 3166-1 alpha-2
	DocumentType   string
	DocumentNumber string
	DocumentExpiry string // YYYY-MM-DD
	AddressLine    string
	PostalCode     string
	City           string
	Country        string // ISO 3166-1 alpha-2
	SelfieRef      string
}

type KYCDecision struct {
	Status  string // "approved", "rejected", "review"
	Reason  string
	Ref     string
}

type KYCConnector interface {
	Verify(ctx context.Context, req KYCRequest) (KYCDecision, error)
}

// --- AML ---

type AMLRequest struct {
	RemittanceID    uuid.UUID
	SenderName      string
	SenderCountry   string
	ReceiverName    string
	ReceiverCountry string
	AmountMinor     int64
	Currency        string
	Purpose         string
}

type AMLDecision struct {
	Status string // "approved", "rejected", "review"
	Reason string
	Ref    string
}

type AMLConnector interface {
	Screen(ctx context.Context, req AMLRequest) (AMLDecision, error)
}
