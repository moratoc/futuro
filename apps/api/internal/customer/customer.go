package customer

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound        = errors.New("cliente não encontrado")
	ErrEmailDuplicate  = errors.New("email já registado")
	ErrKYCNotApproved  = errors.New("KYC não aprovado")
)

type KYCStatus string

const (
	KYCPending  KYCStatus = "pending"
	KYCApproved KYCStatus = "approved"
	KYCRejected KYCStatus = "rejected"
	KYCReview   KYCStatus = "review"
)

type Customer struct {
	ID            uuid.UUID
	FullName      string
	Email         string
	Phone         string
	DateOfBirth   string // YYYY-MM-DD
	Nationality   string // ISO 3166-1 alpha-2
	KYCStatus     KYCStatus
	KYCVerifiedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type KYCDocument struct {
	ID             uuid.UUID
	CustomerID     uuid.UUID
	DocumentType   string
	DocumentNumber string
	DocumentExpiry string // YYYY-MM-DD
	AddressLine    string
	PostalCode     string
	City           string
	Country        string
	SelfieRef      string
	SubmittedAt    time.Time
}

type Beneficiary struct {
	ID               uuid.UUID
	CustomerID       uuid.UUID
	Name             string
	LookupKeyType    string // phone, iban, account_number
	LookupKey        string
	SponsorAccountID string
	CreatedAt        time.Time
}

type CreateCustomerRequest struct {
	FullName       string
	Email          string
	Phone          string
	DateOfBirth    string
	Nationality    string
	DocumentType   string
	DocumentNumber string
	DocumentExpiry string
	AddressLine    string
	PostalCode     string
	City           string
	Country        string
	SelfieRef      string
}

type CreateBeneficiaryRequest struct {
	CustomerID    uuid.UUID
	Name          string
	LookupKeyType string
	LookupKey     string
}

type Service interface {
	Create(ctx context.Context, req CreateCustomerRequest) (*Customer, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Customer, error)
	UpdateKYCStatus(ctx context.Context, id uuid.UUID, status KYCStatus, kycRef string) error
	CreateBeneficiary(ctx context.Context, req CreateBeneficiaryRequest) (*Beneficiary, error)
	GetBeneficiary(ctx context.Context, id uuid.UUID) (*Beneficiary, error)
	UpdateBeneficiarySponsorAccount(ctx context.Context, id uuid.UUID, sponsorAccountID string) error
	ListBeneficiaries(ctx context.Context, customerID uuid.UUID) ([]*Beneficiary, error)
}
