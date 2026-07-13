package customer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresService struct {
	db *pgxpool.Pool
}

func NewPostgresService(db *pgxpool.Pool) Service {
	return &postgresService{db: db}
}

func (s *postgresService) Create(ctx context.Context, req CreateCustomerRequest) (*Customer, error) {
	c := &Customer{
		ID:          uuid.New(),
		FullName:    req.FullName,
		Email:       req.Email,
		Phone:       req.Phone,
		DateOfBirth: req.DateOfBirth,
		Nationality: req.Nationality,
		KYCStatus:   KYCPending,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO customer (id, full_name, email, phone, date_of_birth, nationality, kyc_status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		c.ID, c.FullName, c.Email, c.Phone, c.DateOfBirth, c.Nationality,
		string(c.KYCStatus), c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailDuplicate
		}
		return nil, fmt.Errorf("falha ao criar cliente: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO kyc_document (id, customer_id, document_type, document_number, document_expiry,
		  address_line, postal_code, city, country, selfie_ref)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		uuid.New(), c.ID,
		req.DocumentType, req.DocumentNumber, req.DocumentExpiry,
		req.AddressLine, req.PostalCode, req.City, req.Country, req.SelfieRef,
	)
	if err != nil {
		return nil, fmt.Errorf("falha ao guardar documento KYC: %w", err)
	}

	return c, tx.Commit(ctx)
}

func (s *postgresService) GetByID(ctx context.Context, id uuid.UUID) (*Customer, error) {
	var c Customer
	var status string
	err := s.db.QueryRow(ctx,
		`SELECT id, full_name, COALESCE(email,''), COALESCE(phone,''), date_of_birth::text,
		        nationality, kyc_status, kyc_verified_at, created_at, updated_at
		 FROM customer WHERE id = $1`, id,
	).Scan(&c.ID, &c.FullName, &c.Email, &c.Phone, &c.DateOfBirth,
		&c.Nationality, &status, &c.KYCVerifiedAt, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	c.KYCStatus = KYCStatus(status)
	return &c, nil
}

func (s *postgresService) List(ctx context.Context, limit, offset int) ([]*Customer, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, full_name, COALESCE(email,''), COALESCE(phone,''), date_of_birth::text,
		        nationality, kyc_status, kyc_verified_at, created_at, updated_at
		 FROM customer ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Customer
	for rows.Next() {
		var c Customer
		var status string
		if err := rows.Scan(&c.ID, &c.FullName, &c.Email, &c.Phone, &c.DateOfBirth,
			&c.Nationality, &status, &c.KYCVerifiedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.KYCStatus = KYCStatus(status)
		results = append(results, &c)
	}
	return results, nil
}

func (s *postgresService) UpdateKYCStatus(ctx context.Context, id uuid.UUID, status KYCStatus, _ string) error {
	var verifiedAt *time.Time
	if status == KYCApproved {
		now := time.Now().UTC()
		verifiedAt = &now
	}
	_, err := s.db.Exec(ctx,
		`UPDATE customer SET kyc_status = $1, kyc_verified_at = $2, updated_at = NOW()
		 WHERE id = $3`,
		string(status), verifiedAt, id,
	)
	return err
}

func (s *postgresService) CreateBeneficiary(ctx context.Context, req CreateBeneficiaryRequest) (*Beneficiary, error) {
	b := &Beneficiary{
		ID:            uuid.New(),
		CustomerID:    req.CustomerID,
		Name:          req.Name,
		LookupKeyType: req.LookupKeyType,
		LookupKey:     req.LookupKey,
		CreatedAt:     time.Now().UTC(),
	}
	_, err := s.db.Exec(ctx,
		`INSERT INTO beneficiary (id, customer_id, name, lookup_key_type, lookup_key)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (customer_id, lookup_key_type, lookup_key) DO NOTHING`,
		b.ID, b.CustomerID, b.Name, b.LookupKeyType, b.LookupKey,
	)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar beneficiário: %w", err)
	}
	// Devolve o registo existente se já havia conflito
	return s.getBeneficiaryByKey(ctx, req.CustomerID, req.LookupKeyType, req.LookupKey)
}

func (s *postgresService) GetBeneficiary(ctx context.Context, id uuid.UUID) (*Beneficiary, error) {
	var b Beneficiary
	err := s.db.QueryRow(ctx,
		`SELECT id, customer_id, name, lookup_key_type, lookup_key, COALESCE(sponsor_account_id,''), created_at
		 FROM beneficiary WHERE id = $1`, id,
	).Scan(&b.ID, &b.CustomerID, &b.Name, &b.LookupKeyType, &b.LookupKey, &b.SponsorAccountID, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (s *postgresService) UpdateBeneficiarySponsorAccount(ctx context.Context, id uuid.UUID, sponsorAccountID string) error {
	_, err := s.db.Exec(ctx,
		`UPDATE beneficiary SET sponsor_account_id = $1 WHERE id = $2`,
		sponsorAccountID, id,
	)
	return err
}

func (s *postgresService) ListBeneficiaries(ctx context.Context, customerID uuid.UUID) ([]*Beneficiary, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, customer_id, name, lookup_key_type, lookup_key, COALESCE(sponsor_account_id,''), created_at
		 FROM beneficiary WHERE customer_id = $1 ORDER BY created_at DESC`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Beneficiary
	for rows.Next() {
		var b Beneficiary
		if err := rows.Scan(&b.ID, &b.CustomerID, &b.Name, &b.LookupKeyType, &b.LookupKey, &b.SponsorAccountID, &b.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, &b)
	}
	return results, nil
}

func (s *postgresService) getBeneficiaryByKey(ctx context.Context, customerID uuid.UUID, keyType, key string) (*Beneficiary, error) {
	var b Beneficiary
	err := s.db.QueryRow(ctx,
		`SELECT id, customer_id, name, lookup_key_type, lookup_key, COALESCE(sponsor_account_id,''), created_at
		 FROM beneficiary WHERE customer_id = $1 AND lookup_key_type = $2 AND lookup_key = $3`,
		customerID, keyType, key,
	).Scan(&b.ID, &b.CustomerID, &b.Name, &b.LookupKeyType, &b.LookupKey, &b.SponsorAccountID, &b.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "unique"))
}
