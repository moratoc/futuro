package customer

import (
	"context"
	"fmt"

	"github.com/futuro-remit/futuro/internal/connectors"
	"github.com/futuro-remit/futuro/internal/ledger"
)

// KYCService orquestra criação de cliente + verificação KYC + abertura de carteira.
type KYCService struct {
	customers Service
	ledger    ledger.Service
	kyc       connectors.KYCConnector
}

func NewKYCService(customers Service, ledgerSvc ledger.Service, kyc connectors.KYCConnector) *KYCService {
	return &KYCService{customers: customers, ledger: ledgerSvc, kyc: kyc}
}

type OnboardRequest struct {
	CreateCustomerRequest
}

type OnboardResult struct {
	Customer    *Customer
	WalletCode  string
	KYCDecision connectors.KYCDecision
}

// Customers expõe o serviço de clientes para uso nos handlers e testes.
func (s *KYCService) Customers() Service { return s.customers }

// Onboard cria o cliente, verifica o KYC e abre a carteira no ledger se aprovado.
func (s *KYCService) Onboard(ctx context.Context, req OnboardRequest) (*OnboardResult, error) {
	c, err := s.customers.Create(ctx, req.CreateCustomerRequest)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar cliente: %w", err)
	}

	decision, err := s.kyc.Verify(ctx, connectors.KYCRequest{
		CustomerID:     c.ID,
		FullName:       req.FullName,
		DateOfBirth:    req.DateOfBirth,
		Nationality:    req.Nationality,
		DocumentType:   req.DocumentType,
		DocumentNumber: req.DocumentNumber,
		DocumentExpiry: req.DocumentExpiry,
		AddressLine:    req.AddressLine,
		PostalCode:     req.PostalCode,
		City:           req.City,
		Country:        req.Country,
		SelfieRef:      req.SelfieRef,
	})
	if err != nil {
		return nil, fmt.Errorf("falha no conector KYC: %w", err)
	}

	status := KYCStatus(decision.Status)
	if err := s.customers.UpdateKYCStatus(ctx, c.ID, status, decision.Ref); err != nil {
		return nil, fmt.Errorf("falha ao actualizar estado KYC: %w", err)
	}
	c.KYCStatus = status

	walletCode := fmt.Sprintf("liability:wallet:customer:%s", c.ID)

	if status == KYCApproved {
		// Abre carteira EUR como conta de passivo no ledger
		_, err = s.ledger.CreateAccount(ctx,
			walletCode,
			ledger.AccountTypeLiability,
			"EUR",
			fmt.Sprintf("Carteira %s", c.FullName),
		)
		if err != nil {
			return nil, fmt.Errorf("falha ao criar carteira no ledger: %w", err)
		}
	}

	return &OnboardResult{
		Customer:    c,
		WalletCode:  walletCode,
		KYCDecision: decision,
	}, nil
}
