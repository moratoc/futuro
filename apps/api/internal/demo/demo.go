// Package demo fornece reset e seed do ambiente de demonstração.
// SÓ é registado na API quando DEMO_MODE=true — nunca em produção.
package demo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/futuro-remit/futuro/internal/customer"
	"github.com/futuro-remit/futuro/internal/remittance"
)

type Service struct {
	db   *pgxpool.Pool
	kyc  *customer.KYCService
	saga *remittance.Saga
}

func NewService(db *pgxpool.Pool, kyc *customer.KYCService, saga *remittance.Saga) *Service {
	return &Service{db: db, kyc: kyc, saga: saga}
}

// Reset apaga todos os dados de domínio e recria o cenário de demonstração.
// O ledger de demo é descartável por definição — isto NUNCA existe em produção.
func (s *Service) Reset(ctx context.Context) error {
	if err := s.truncate(ctx); err != nil {
		return err
	}
	return s.seed(ctx)
}

func (s *Service) truncate(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
		TRUNCATE entry, ledger_transaction, connector_operation,
		         remittance_event, remittance, quote,
		         beneficiary, kyc_document, customer,
		         idempotency_record, outbox_event CASCADE;
		DELETE FROM account WHERE code LIKE 'liability:wallet:customer:%';
	`)
	if err != nil {
		return fmt.Errorf("demo reset: truncate falhou: %w", err)
	}
	return nil
}

func (s *Service) seed(ctx context.Context) error {
	// Cliente 1: remessa completa até paid
	c1, err := s.kyc.Onboard(ctx, customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName: "Amélia dos Santos", Email: "amelia@sandbox.futuro.ao",
			Phone: "+351911000001", DateOfBirth: "1985-06-20", Nationality: "PT",
			DocumentType: "passport", DocumentNumber: "SB000001", DocumentExpiry: "2032-12-31",
			AddressLine: "Av. de Sandbox 1", PostalCode: "1000-100", City: "Lisboa", Country: "PT",
			SelfieRef: "s3://sandbox",
		},
	})
	if err != nil {
		return err
	}
	b1, err := s.kyc.Customers().CreateBeneficiary(ctx, customer.CreateBeneficiaryRequest{
		CustomerID: c1.Customer.ID, Name: "Kiala dos Santos",
		LookupKeyType: "phone", LookupKey: "+244923000001",
	})
	if err != nil {
		return err
	}

	r1, err := s.saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: "demo-r1", CustomerID: c1.Customer.ID,
		BeneficiaryID: b1.ID, AmountMinor: 50000, Currency: "EUR",
	})
	if err != nil {
		return err
	}
	if err := s.saga.Collect(ctx, remittance.CollectRequest{RemittanceID: r1.Remittance.ID, CustomerRef: "DEMO-C1"}); err != nil {
		return err
	}
	if err := s.saga.CheckCompliance(ctx, remittance.ComplianceRequest{
		RemittanceID: r1.Remittance.ID,
		SenderName:   "Amélia dos Santos", SenderCountry: "PT",
		ReceiverName: "Kiala dos Santos", ReceiverCountry: "AO",
		Purpose: "family_support",
	}); err != nil {
		return err
	}
	if err := s.saga.Pay(ctx, remittance.PayRequest{
		RemittanceID:    r1.Remittance.ID,
		BeneficiaryName: "Kiala dos Santos", LookupKeyType: "phone", LookupKey: "+244923000001",
	}); err != nil {
		return err
	}

	// Cliente 2: remessa cotada + remessa compensada (falha AML)
	c2, err := s.kyc.Onboard(ctx, customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName: "Baptista Ferreira", Email: "baptista@sandbox.futuro.ao",
			Phone: "+351911000002", DateOfBirth: "1990-02-11", Nationality: "PT",
			DocumentType: "national_id", DocumentNumber: "SB000002", DocumentExpiry: "2030-06-30",
			AddressLine: "Rua da Demo 2", PostalCode: "4000-001", City: "Porto", Country: "PT",
		},
	})
	if err != nil {
		return err
	}
	b2, err := s.kyc.Customers().CreateBeneficiary(ctx, customer.CreateBeneficiaryRequest{
		CustomerID: c2.Customer.ID, Name: "Nzinga Ferreira",
		LookupKeyType: "iban", LookupKey: "AO06004400006729503010102",
	})
	if err != nil {
		return err
	}

	if _, err := s.saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: "demo-r2", CustomerID: c2.Customer.ID,
		BeneficiaryID: b2.ID, AmountMinor: 120000, Currency: "EUR",
	}); err != nil {
		return err
	}

	r3, err := s.saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: "demo-r3", CustomerID: c2.Customer.ID,
		BeneficiaryID: b2.ID, AmountMinor: 30000, Currency: "EUR",
	})
	if err != nil {
		return err
	}
	if err := s.saga.Collect(ctx, remittance.CollectRequest{RemittanceID: r3.Remittance.ID, CustomerRef: "DEMO-C2"}); err != nil {
		return err
	}
	// Screening com nome bloqueado → failed (esperado)
	_ = s.saga.CheckCompliance(ctx, remittance.ComplianceRequest{
		RemittanceID: r3.Remittance.ID,
		SenderName:   "TERROR FINANCING CORP", SenderCountry: "XX",
		ReceiverName: "Nzinga Ferreira", ReceiverCountry: "AO",
	})
	return s.saga.Compensate(ctx, r3.Remittance.ID)
}
