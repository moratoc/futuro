package integration_test

import (
	"context"
	"testing"

	"github.com/futuro-remit/futuro/internal/connectors/mock"
	"github.com/futuro-remit/futuro/internal/customer"
	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/futuro-remit/futuro/internal/platform/limits"
	"github.com/futuro-remit/futuro/internal/platform/outbox"
	"github.com/futuro-remit/futuro/internal/remittance"
	"github.com/google/uuid"
)

func newTestDeps(t *testing.T) (
	ledger.Service,
	*customer.KYCService,
	*remittance.Saga,
	remittance.Repository,
) {
	t.Helper()
	pool := testPool(t)

	ledgerSvc := ledger.NewPostgresService(pool)
	customerSvc := customer.NewPostgresService(pool)
	kycMock := &mock.KYCMock{}
	kycService := customer.NewKYCService(customerSvc, ledgerSvc, kycMock)

	limitsChecker := limits.NewChecker(pool)
	outboxStore := outbox.NewStore(pool)

	repo := remittance.NewPostgresRepository(pool)
	saga := remittance.NewSaga(
		repo, pool, ledgerSvc, limitsChecker, outboxStore,
		&mock.CollectionMock{},
		&mock.PayoutMock{},
		&mock.FxMock{},
		&mock.AMLMock{BlockedNames: []string{"TERROR FINANCING CORP"}},
	)
	return ledgerSvc, kycService, saga, repo
}

// newTestPool lê DATABASE_URL e devolve um pool de teste.
// TestSaga_FullFlow verifica o caminho feliz: initiated→quoted→collected→compliance_check→paid.
func TestSaga_FullFlow(t *testing.T) {
	ledgerSvc, kycService, saga, repo := newTestDeps(t)
	ctx := context.Background()

	// 1. Criar cliente com KYC aprovado
	onboard, err := kycService.Onboard(ctx, customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName:       "Maria Teixeira",
			Email:          "maria+" + uuid.NewString()[:8] + "@teste.ao",
			Phone:          "+351912345678",
			DateOfBirth:    "1990-05-15",
			Nationality:    "PT",
			DocumentType:   "passport",
			DocumentNumber: "AA123456",
			DocumentExpiry: "2030-01-01",
			AddressLine:    "Rua dos Anjos 10",
			PostalCode:     "1150-020",
			City:           "Lisboa",
			Country:        "PT",
			SelfieRef:      "selfie-mock-ref",
		},
	})
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if onboard.Customer.KYCStatus != customer.KYCApproved {
		t.Fatalf("KYC não aprovado: %s", onboard.Customer.KYCStatus)
	}

	// 2. Criar beneficiário
	ben, err := kycService.Customers().CreateBeneficiary(ctx, customer.CreateBeneficiaryRequest{
		CustomerID:    onboard.Customer.ID,
		Name:          "João Teixeira",
		LookupKeyType: "phone",
		LookupKey:     "+244912000001",
	})
	if err != nil {
		t.Fatalf("CreateBeneficiary: %v", err)
	}
	bID := ben.ID

	// 3. Criar remessa (initiated → quoted)
	iKey := "saga-test-" + uuid.NewString()
	result, err := saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: iKey,
		CustomerID:     onboard.Customer.ID,
		BeneficiaryID:  bID,
		AmountMinor:    100000, // 1000,00 EUR
		Currency:       "EUR",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if result.Remittance.State != remittance.StateQuoted {
		t.Fatalf("estado esperado quoted, obtido %s", result.Remittance.State)
	}
	if result.Quote == nil {
		t.Fatal("cotação deveria estar presente")
	}

	rID := result.Remittance.ID

	// 4. Idempotência: reenvio não cria nova remessa
	result2, err := saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: iKey,
		CustomerID:     onboard.Customer.ID,
		BeneficiaryID:  bID,
		AmountMinor:    100000,
		Currency:       "EUR",
	})
	if err != nil {
		t.Fatalf("Create (reenvio): %v", err)
	}
	if result2.Remittance.ID != rID {
		t.Error("idempotência violada: criada remessa duplicada")
	}

	// 5. Recolha (quoted → collected)
	if err := saga.Collect(ctx, remittance.CollectRequest{
		RemittanceID: rID,
		CustomerRef:  "CUST-REF-001",
	}); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	rem, _ := repo.GetByID(ctx, rID)
	if rem.State != remittance.StateCollected {
		t.Fatalf("estado esperado collected, obtido %s", rem.State)
	}

	// Verificar invariante do ledger após recolha
	if err := ledgerSvc.VerifyInvariants(ctx); err != nil {
		t.Errorf("invariante violada após Collect: %v", err)
	}

	// 6. Conformidade (collected → compliance_check)
	if err := saga.CheckCompliance(ctx, remittance.ComplianceRequest{
		RemittanceID:    rID,
		SenderName:      "Maria Teixeira",
		SenderCountry:   "PT",
		ReceiverName:    "João Teixeira",
		ReceiverCountry: "AO",
		Purpose:         "family_support",
	}); err != nil {
		t.Fatalf("CheckCompliance: %v", err)
	}

	// 7. Pagamento (compliance_check → paid)
	if err := saga.Pay(ctx, remittance.PayRequest{
		RemittanceID:    rID,
		BeneficiaryName: "João Teixeira",
		LookupKeyType:   "phone",
		LookupKey:       "+244912000001",
	}); err != nil {
		t.Fatalf("Pay: %v", err)
	}

	rem, _ = repo.GetByID(ctx, rID)
	if rem.State != remittance.StatePaid {
		t.Fatalf("estado esperado paid, obtido %s", rem.State)
	}

	// Verificar invariante final
	if err := ledgerSvc.VerifyInvariants(ctx); err != nil {
		t.Errorf("invariante violada após Pay: %v", err)
	}
}

// TestSaga_AMLRejection verifica que um nome bloqueado falha na conformidade e compensa.
func TestSaga_AMLRejection(t *testing.T) {
	_, kycService, saga, repo := newTestDeps(t)
	ctx := context.Background()

	onboard, err := kycService.Onboard(ctx, customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName:       "Carlos Mendes " + uuid.NewString()[:4],
			Email:          "carlos+" + uuid.NewString()[:8] + "@teste.ao",
			DateOfBirth:    "1985-03-20",
			Nationality:    "PT",
			DocumentType:   "national_id",
			DocumentNumber: "BI9876543",
			DocumentExpiry: "2028-06-30",
			AddressLine:    "Av. da Liberdade 5",
			PostalCode:     "1250-141",
			City:           "Lisboa",
			Country:        "PT",
		},
	})
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}

	b, _ := kycService.Customers().CreateBeneficiary(ctx, customer.CreateBeneficiaryRequest{
		CustomerID: onboard.Customer.ID, Name: "Bloqueado", LookupKeyType: "phone", LookupKey: "+244900000001",
	})

	result, err := saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: "aml-test-" + uuid.NewString(),
		CustomerID:     onboard.Customer.ID,
		BeneficiaryID:  b.ID,
		AmountMinor:    50000,
		Currency:       "EUR",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_ = saga.Collect(ctx, remittance.CollectRequest{RemittanceID: result.Remittance.ID})

	// Screening com nome bloqueado
	err = saga.CheckCompliance(ctx, remittance.ComplianceRequest{
		RemittanceID:    result.Remittance.ID,
		SenderName:      "TERROR FINANCING CORP",
		SenderCountry:   "XX",
		ReceiverName:    "Bloqueado",
		ReceiverCountry: "AO",
	})
	if err == nil {
		t.Fatal("esperava erro AML para nome bloqueado")
	}

	rem, _ := repo.GetByID(ctx, result.Remittance.ID)
	if rem.State != remittance.StateFailed {
		t.Fatalf("estado esperado failed, obtido %s", rem.State)
	}

	// Compensação
	if err := saga.Compensate(ctx, result.Remittance.ID); err != nil {
		t.Fatalf("Compensate: %v", err)
	}
	rem, _ = repo.GetByID(ctx, result.Remittance.ID)
	if rem.State != remittance.StateCompensated {
		t.Fatalf("estado esperado compensated, obtido %s", rem.State)
	}
}

// TestSaga_IdempotentCollect verifica que chamar Collect duas vezes não duplica lançamentos.
func TestSaga_IdempotentCollect(t *testing.T) {
	ledgerSvc, kycService, saga, _ := newTestDeps(t)
	ctx := context.Background()

	onboard, _ := kycService.Onboard(ctx, customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName:    "Ana Ferreira " + uuid.NewString()[:4],
			Email:       "ana+" + uuid.NewString()[:8] + "@teste.ao",
			DateOfBirth: "1992-07-10", Nationality: "PT",
			DocumentType: "passport", DocumentNumber: "PA000001", DocumentExpiry: "2032-01-01",
			AddressLine: "Rua A", PostalCode: "1000-001", City: "Porto", Country: "PT",
		},
	})
	b, _ := kycService.Customers().CreateBeneficiary(ctx, customer.CreateBeneficiaryRequest{
		CustomerID: onboard.Customer.ID, Name: "Destino", LookupKeyType: "phone", LookupKey: "+244911000002",
	})

	result, _ := saga.Create(ctx, remittance.CreateRequest{
		IdempotencyKey: "idem-collect-" + uuid.NewString(),
		CustomerID:     onboard.Customer.ID,
		BeneficiaryID:  b.ID,
		AmountMinor:    20000,
		Currency:       "EUR",
	})
	rID := result.Remittance.ID

	balanceBefore, _ := ledgerSvc.Balance(ctx, "asset:transit:eur")

	_ = saga.Collect(ctx, remittance.CollectRequest{RemittanceID: rID})
	_ = saga.Collect(ctx, remittance.CollectRequest{RemittanceID: rID}) // reenvio

	balanceAfter, _ := ledgerSvc.Balance(ctx, "asset:transit:eur")

	// A recolha credita transit uma única vez (convenção débito-positivo → -20000).
	// Se o reenvio duplicasse, a diferença seria -40000.
	if diff := balanceAfter - balanceBefore; diff != -20000 {
		t.Errorf("dupla recolha detectada: diferença de saldo %d (esperava -20000)", diff)
	}
}
