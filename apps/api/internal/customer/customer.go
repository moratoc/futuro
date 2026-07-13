package customer

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound       = errors.New("cliente não encontrado")
	ErrEmailDuplicate = errors.New("email já registado")
	ErrKYCNotApproved = errors.New("KYC não aprovado")
)

type KYCStatus string

const (
	KYCPending  KYCStatus = "pending"
	KYCApproved KYCStatus = "approved"
	KYCRejected KYCStatus = "rejected"
	KYCReview   KYCStatus = "review"
)

type Customer struct {
	ID            uuid.UUID  `json:"id"`
	FullName      string     `json:"full_name"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone,omitempty"`
	DateOfBirth   string     `json:"date_of_birth"` // YYYY-MM-DD
	Nationality   string     `json:"nationality"`   // ISO 3166-1 alpha-2
	KYCStatus     KYCStatus  `json:"kyc_status"`
	KYCVerifiedAt *time.Time `json:"kyc_verified_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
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
	ID               uuid.UUID `json:"id"`
	CustomerID       uuid.UUID `json:"customer_id"`
	Name             string    `json:"name"`
	LookupKeyType    string    `json:"lookup_key_type"` // phone, iban, account_number
	LookupKey        string    `json:"lookup_key"`
	SponsorAccountID string    `json:"sponsor_account_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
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
	List(ctx context.Context, limit, offset int) ([]*Customer, error)
	UpdateKYCStatus(ctx context.Context, id uuid.UUID, status KYCStatus, kycRef string) error
	CreateBeneficiary(ctx context.Context, req CreateBeneficiaryRequest) (*Beneficiary, error)
	GetBeneficiary(ctx context.Context, id uuid.UUID) (*Beneficiary, error)
	UpdateBeneficiarySponsorAccount(ctx context.Context, id uuid.UUID, sponsorAccountID string) error
	ListBeneficiaries(ctx context.Context, customerID uuid.UUID) ([]*Beneficiary, error)
}
