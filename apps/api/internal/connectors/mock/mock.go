package mock

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/futuro-remit/futuro/internal/connectors"
	"github.com/google/uuid"
)

// --- CollectionConnector Mock ---

type CollectionMock struct {
	SimulateFailure bool
	Calls           []connectors.CollectionRequest
}

func (m *CollectionMock) Collect(ctx context.Context, req connectors.CollectionRequest) (connectors.ConnectorResult, error) {
	m.Calls = append(m.Calls, req)
	if m.SimulateFailure {
		return connectors.ConnectorResult{}, fmt.Errorf("mock: falha simulada na recolha")
	}
	return connectors.ConnectorResult{
		ExternalRef: fmt.Sprintf("COLLECT-MOCK-%s", req.RemittanceID),
		Metadata:    map[string]any{"mock": true},
	}, nil
}

func (m *CollectionMock) Refund(_ context.Context, externalRef string, _ connectors.RefundRequest) error {
	if m.SimulateFailure {
		return fmt.Errorf("mock: falha simulada no reembolso")
	}
	return nil
}

// --- PayoutConnector Mock ---

type PayoutMock struct {
	SimulateFailure bool
	Calls           []connectors.PayoutRequest
}

func (m *PayoutMock) Pay(ctx context.Context, req connectors.PayoutRequest) (connectors.ConnectorResult, error) {
	m.Calls = append(m.Calls, req)
	if m.SimulateFailure {
		return connectors.ConnectorResult{}, fmt.Errorf("mock: falha simulada no pagamento")
	}
	// Simula criação de conta Tipo I KWiK para beneficiários sem conta
	sponsorAccountID := req.SponsorAccountID
	if sponsorAccountID == "" {
		sponsorAccountID = fmt.Sprintf("KWIK-TYPE1-%s", uuid.New().String()[:8])
	}
	return connectors.ConnectorResult{
		ExternalRef: fmt.Sprintf("PAYOUT-MOCK-%s", req.RemittanceID),
		Metadata: map[string]any{
			"mock":               true,
			"sponsor_account_id": sponsorAccountID,
		},
	}, nil
}

func (m *PayoutMock) Status(_ context.Context, externalRef string) (connectors.PayoutStatus, error) {
	return connectors.PayoutStatus{
		ExternalRef: externalRef,
		Status:      "success",
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

func (m *PayoutMock) Reverse(_ context.Context, _ string) error {
	if m.SimulateFailure {
		return fmt.Errorf("mock: falha simulada na reversão")
	}
	return nil
}

// --- FxConnector Mock ---

// Taxa fixa mock: 1 EUR = 920.00 AOA, fee = 0.8% do valor enviado
type FxMock struct{}

func (m *FxMock) GetQuote(_ context.Context, req connectors.QuoteRequest) (connectors.Quote, error) {
	if req.FromCurrency != "EUR" || req.ToCurrency != "AOA" {
		return connectors.Quote{}, fmt.Errorf("mock: par de moedas não suportado: %s/%s", req.FromCurrency, req.ToCurrency)
	}

	// Taxa: 920.00 AOA por 1 EUR (valores em unidades menores: cêntimos e kwanza menor)
	// 1 EUR = 100 cêntimos; 1 AOA = 100 kwanza menor (convenção adoptada)
	const rateScaled = 92000               // 920.00 com 2 casas decimais de precisão
	feeMinor := req.AmountMinor * 8 / 1000 // 0.8%
	amountAfterFee := req.AmountMinor - feeMinor
	amountOut := amountAfterFee * rateScaled / 100

	return connectors.Quote{
		ID:             uuid.New(),
		FromCurrency:   req.FromCurrency,
		ToCurrency:     req.ToCurrency,
		Rate:           "920.00000000",
		FeeMinor:       feeMinor,
		FeeCurrency:    "EUR",
		AmountInMinor:  req.AmountMinor,
		AmountOutMinor: amountOut,
		ExpiresAt:      time.Now().UTC().Add(10 * time.Minute),
	}, nil
}

// --- KYCConnector Mock ---

type KYCMock struct{}

func (m *KYCMock) Verify(_ context.Context, req connectors.KYCRequest) (connectors.KYCDecision, error) {
	// Valida presença de campos obrigatórios
	required := map[string]string{
		"FullName":       req.FullName,
		"DateOfBirth":    req.DateOfBirth,
		"Nationality":    req.Nationality,
		"DocumentType":   req.DocumentType,
		"DocumentNumber": req.DocumentNumber,
		"DocumentExpiry": req.DocumentExpiry,
		"AddressLine":    req.AddressLine,
		"PostalCode":     req.PostalCode,
		"City":           req.City,
		"Country":        req.Country,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return connectors.KYCDecision{
				Status: "rejected",
				Reason: fmt.Sprintf("campo obrigatório em falta: %s", field),
			}, nil
		}
	}
	return connectors.KYCDecision{
		Status: "approved",
		Ref:    fmt.Sprintf("KYC-MOCK-%s", req.CustomerID),
	}, nil
}

// --- AMLConnector Mock ---

type AMLMock struct {
	BlockedNames []string
}

func (m *AMLMock) Screen(_ context.Context, req connectors.AMLRequest) (connectors.AMLDecision, error) {
	// Travel Rule: regista sempre o payload (stub — em produção enviaria ao parceiro)
	_ = req // payload registado na connector_operation pela saga

	upperSender := strings.ToUpper(req.SenderName)
	upperReceiver := strings.ToUpper(req.ReceiverName)
	for _, blocked := range m.BlockedNames {
		if strings.Contains(upperSender, strings.ToUpper(blocked)) ||
			strings.Contains(upperReceiver, strings.ToUpper(blocked)) {
			return connectors.AMLDecision{
				Status: "rejected",
				Reason: "nome em lista de sanções",
				Ref:    fmt.Sprintf("AML-MOCK-BLOCKED-%s", req.RemittanceID),
			}, nil
		}
	}
	return connectors.AMLDecision{
		Status: "approved",
		Ref:    fmt.Sprintf("AML-MOCK-%s", req.RemittanceID),
	}, nil
}
