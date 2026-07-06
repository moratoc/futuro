package remittance

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/futuro-remit/futuro/internal/connectors"
	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/futuro-remit/futuro/internal/platform/limits"
	"github.com/futuro-remit/futuro/internal/platform/outbox"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Saga orquestra o ciclo de vida de uma remessa.
// Cada método é idempotente: dado o mesmo estado inicial, produz o mesmo resultado.
type Saga struct {
	repo       Repository
	db         *pgxpool.Pool
	ledger     ledger.Service
	limits     *limits.Checker
	outbox     *outbox.Store
	collection connectors.CollectionConnector
	payout     connectors.PayoutConnector
	fx         connectors.FxConnector
	aml        connectors.AMLConnector
}

func NewSaga(
	repo Repository,
	db *pgxpool.Pool,
	ledgerSvc ledger.Service,
	limitsChecker *limits.Checker,
	outboxStore *outbox.Store,
	collection connectors.CollectionConnector,
	payout connectors.PayoutConnector,
	fx connectors.FxConnector,
	aml connectors.AMLConnector,
) *Saga {
	return &Saga{
		repo:       repo,
		db:         db,
		ledger:     ledgerSvc,
		limits:     limitsChecker,
		outbox:     outboxStore,
		collection: collection,
		payout:     payout,
		fx:         fx,
		aml:        aml,
	}
}

type CreateRequest struct {
	IdempotencyKey string
	CustomerID     uuid.UUID
	BeneficiaryID  uuid.UUID
	AmountMinor    int64
	Currency       string
}

type CreateResult struct {
	Remittance *Remittance
	Quote      *connectors.Quote
}

// Create inicia uma remessa e obtém cotação. Idempotente por IdempotencyKey.
func (s *Saga) Create(ctx context.Context, req CreateRequest) (*CreateResult, error) {
	// Verifica idempotência
	existing, err := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		return &CreateResult{Remittance: existing}, nil
	}

	// Verifica limites antes de criar
	if err := s.limits.Check(ctx, req.CustomerID, req.AmountMinor, req.Currency); err != nil {
		return nil, err
	}

	r := &Remittance{
		ID:             uuid.New(),
		IdempotencyKey: req.IdempotencyKey,
		CustomerID:     req.CustomerID,
		BeneficiaryID:  req.BeneficiaryID,
		State:          StateInitiated,
		StateUpdatedAt: time.Now().UTC(),
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, r); err != nil {
		return nil, fmt.Errorf("falha ao criar remessa: %w", err)
	}

	// Obtem cotação
	quote, err := s.fx.GetQuote(ctx, connectors.QuoteRequest{
		FromCurrency: req.Currency,
		ToCurrency:   "AOA",
		AmountMinor:  req.AmountMinor,
	})
	if err != nil {
		_ = s.repo.SetError(ctx, r.ID, "fx_quote_failed")
		_ = s.repo.UpdateState(ctx, r.ID, StateInitiated, StateFailed, "saga", map[string]any{"error": err.Error()})
		return nil, fmt.Errorf("falha ao obter cotação: %w", err)
	}

	if err := SaveQuote(ctx, s.db, quote); err != nil {
		return nil, fmt.Errorf("falha ao persistir cotação: %w", err)
	}

	if err := s.repo.SetQuote(ctx, r.ID, quote.ID); err != nil {
		return nil, fmt.Errorf("falha ao associar cotação: %w", err)
	}

	if err := s.repo.UpdateState(ctx, r.ID, StateInitiated, StateQuoted, "saga", nil); err != nil {
		return nil, err
	}
	r.State = StateQuoted
	r.QuoteID = &quote.ID

	_ = s.outbox.PublishDirect(ctx, r.ID, "remittance.quoted", map[string]any{
		"remittance_id":    r.ID,
		"customer_id":      r.CustomerID,
		"amount_in_minor":  quote.AmountInMinor,
		"amount_out_minor": quote.AmountOutMinor,
		"rate":             quote.Rate,
	})

	return &CreateResult{Remittance: r, Quote: &quote}, nil
}

type CollectRequest struct {
	RemittanceID uuid.UUID
	CustomerRef  string
}

// Collect confirma a recolha de fundos junto do principal BaaS.
func (s *Saga) Collect(ctx context.Context, req CollectRequest) error {
	r, err := s.repo.GetByID(ctx, req.RemittanceID)
	if err != nil {
		return err
	}

	if r.State == StateCollected {
		return nil // já recolhido — idempotente
	}

	if !r.State.CanTransitionTo(StateCollected) {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, r.State, StateCollected)
	}

	quote, err := s.getQuoteForRemittance(ctx, r)
	if err != nil {
		return err
	}

	result, err := s.collection.Collect(ctx, connectors.CollectionRequest{
		RemittanceID:   r.ID,
		AmountMinor:    quote.AmountInMinor,
		Currency:       quote.FromCurrency,
		CustomerRef:    req.CustomerRef,
		IdempotencyKey: fmt.Sprintf("collect:%s", r.ID),
	})

	_ = s.repo.RecordConnectorOperation(ctx, &ConnectorOperation{
		ID:            uuid.New(),
		RemittanceID:  r.ID,
		ConnectorType: "collection",
		ExternalRef:   result.ExternalRef,
		Status:        boolToStatus(err == nil),
		RequestPayload: map[string]any{
			"remittance_id": r.ID,
			"amount_minor":  quote.AmountInMinor,
			"currency":      quote.FromCurrency,
		},
		ResponsePayload: toMap(result),
	})

	if err != nil {
		_ = s.repo.SetError(ctx, r.ID, "collection_failed")
		_ = s.repo.UpdateState(ctx, r.ID, r.State, StateFailed, "saga", map[string]any{"error": err.Error()})
		return fmt.Errorf("recolha falhou: %w", err)
	}

	// Lançamentos de dupla entrada: débito na carteira do cliente, crédito em trânsito
	walletCode := fmt.Sprintf("liability:wallet:customer:%s", r.CustomerID)
	_, err = s.ledger.Post(ctx,
		fmt.Sprintf("collect:%s", r.ID),
		fmt.Sprintf("Recolha remessa %s", r.ID),
		&r.ID,
		[]ledger.EntryInput{
			{AccountCode: walletCode, Direction: ledger.DirectionDebit, AmountMinor: quote.AmountInMinor, Currency: quote.FromCurrency},
			{AccountCode: "asset:transit:eur", Direction: ledger.DirectionCredit, AmountMinor: quote.AmountInMinor, Currency: quote.FromCurrency},
		},
	)
	if err != nil {
		return fmt.Errorf("falha nos lançamentos de recolha: %w", err)
	}

	return s.repo.UpdateState(ctx, r.ID, StateQuoted, StateCollected, "saga", nil)
}

type ComplianceRequest struct {
	RemittanceID    uuid.UUID
	SenderName      string
	SenderCountry   string
	ReceiverName    string
	ReceiverCountry string
	Purpose         string
}

// CheckCompliance executa screening AML e Travel Rule.
func (s *Saga) CheckCompliance(ctx context.Context, req ComplianceRequest) error {
	r, err := s.repo.GetByID(ctx, req.RemittanceID)
	if err != nil {
		return err
	}

	if r.State == StateComplianceCheck {
		return nil
	}

	if !r.State.CanTransitionTo(StateComplianceCheck) {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, r.State, StateComplianceCheck)
	}

	if err := s.repo.UpdateState(ctx, r.ID, StateCollected, StateComplianceCheck, "saga", nil); err != nil {
		return err
	}

	quote, err := s.getQuoteForRemittance(ctx, r)
	if err != nil {
		return err
	}

	decision, amlErr := s.aml.Screen(ctx, connectors.AMLRequest{
		RemittanceID:    r.ID,
		SenderName:      req.SenderName,
		SenderCountry:   req.SenderCountry,
		ReceiverName:    req.ReceiverName,
		ReceiverCountry: req.ReceiverCountry,
		AmountMinor:     quote.AmountInMinor,
		Currency:        quote.FromCurrency,
		Purpose:         req.Purpose,
	})

	_ = s.repo.RecordConnectorOperation(ctx, &ConnectorOperation{
		ID:            uuid.New(),
		RemittanceID:  r.ID,
		ConnectorType: "aml",
		ExternalRef:   decision.Ref,
		Status:        boolToStatus(amlErr == nil && decision.Status == "approved"),
		RequestPayload: map[string]any{
			"sender_name":      req.SenderName,
			"receiver_name":    req.ReceiverName,
			"amount_minor":     quote.AmountInMinor,
			"currency":         quote.FromCurrency,
		},
		ResponsePayload: map[string]any{
			"status": decision.Status,
			"reason": decision.Reason,
			"ref":    decision.Ref,
		},
	})

	if amlErr != nil || decision.Status != "approved" {
		reason := decision.Reason
		if amlErr != nil {
			reason = amlErr.Error()
		}
		_ = s.repo.SetError(ctx, r.ID, "aml_rejected")
		_ = s.repo.UpdateState(ctx, r.ID, StateComplianceCheck, StateFailed, "saga", map[string]any{"reason": reason})
		return fmt.Errorf("conformidade rejeitada: %s", reason)
	}

	return nil
}

type PayRequest struct {
	RemittanceID     uuid.UUID
	BeneficiaryName  string
	LookupKeyType    string
	LookupKey        string
	SponsorAccountID string
}

// Pay executa o pagamento ao beneficiário e regista os lançamentos finais.
func (s *Saga) Pay(ctx context.Context, req PayRequest) error {
	r, err := s.repo.GetByID(ctx, req.RemittanceID)
	if err != nil {
		return err
	}

	if r.State == StatePaid {
		return nil
	}

	if r.State != StateComplianceCheck {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, r.State, StatePaid)
	}

	quote, err := s.getQuoteForRemittance(ctx, r)
	if err != nil {
		return err
	}

	result, payErr := s.payout.Pay(ctx, connectors.PayoutRequest{
		RemittanceID:     r.ID,
		BeneficiaryName:  req.BeneficiaryName,
		LookupKeyType:    req.LookupKeyType,
		LookupKey:        req.LookupKey,
		SponsorAccountID: req.SponsorAccountID,
		AmountMinor:      quote.AmountOutMinor,
		Currency:         quote.ToCurrency,
		IdempotencyKey:   fmt.Sprintf("pay:%s", r.ID),
	})

	_ = s.repo.RecordConnectorOperation(ctx, &ConnectorOperation{
		ID:            uuid.New(),
		RemittanceID:  r.ID,
		ConnectorType: "payout",
		ExternalRef:   result.ExternalRef,
		Status:        boolToStatus(payErr == nil),
		RequestPayload: map[string]any{
			"beneficiary": req.BeneficiaryName,
			"amount_out":  quote.AmountOutMinor,
			"currency":    quote.ToCurrency,
		},
		ResponsePayload: toMap(result),
	})

	if payErr != nil {
		_ = s.repo.SetError(ctx, r.ID, "payout_failed")
		_ = s.repo.UpdateState(ctx, r.ID, StateComplianceCheck, StateFailed, "saga", map[string]any{"error": payErr.Error()})
		return fmt.Errorf("pagamento falhou — a compensar: %w", payErr)
	}

	// Lançamentos finais: débito em trânsito, crédito em despesa de payout (AOA)
	// + crédito na receita de taxa (EUR)
	walletCode := fmt.Sprintf("liability:wallet:customer:%s", r.CustomerID)
	_ = walletCode // já debitada na fase Collect
	_, err = s.ledger.Post(ctx,
		fmt.Sprintf("pay:%s", r.ID),
		fmt.Sprintf("Pagamento remessa %s", r.ID),
		&r.ID,
		[]ledger.EntryInput{
			// Saída do trânsito EUR (valor líquido = in - fee)
			{AccountCode: "asset:transit:eur", Direction: ledger.DirectionDebit, AmountMinor: quote.AmountInMinor - quote.FeeMinor, Currency: "EUR"},
			{AccountCode: "expense:payout:aoa", Direction: ledger.DirectionCredit, AmountMinor: quote.AmountInMinor - quote.FeeMinor, Currency: "EUR"},
			// Taxa FUTURO
			{AccountCode: "asset:transit:eur", Direction: ledger.DirectionDebit, AmountMinor: quote.FeeMinor, Currency: "EUR"},
			{AccountCode: "revenue:fee:eur", Direction: ledger.DirectionCredit, AmountMinor: quote.FeeMinor, Currency: "EUR"},
			// Posição AOA com patrocinador
			{AccountCode: "expense:payout:aoa", Direction: ledger.DirectionDebit, AmountMinor: quote.AmountOutMinor, Currency: "AOA"},
			{AccountCode: "liability:float:sponsor:aoa", Direction: ledger.DirectionCredit, AmountMinor: quote.AmountOutMinor, Currency: "AOA"},
		},
	)
	if err != nil {
		return fmt.Errorf("falha nos lançamentos de pagamento: %w", err)
	}

	if err := s.repo.UpdateState(ctx, r.ID, StateComplianceCheck, StatePaid, "saga", map[string]any{
		"external_ref":       result.ExternalRef,
		"sponsor_account_id": result.Metadata["sponsor_account_id"],
	}); err != nil {
		return err
	}

	_ = s.outbox.PublishDirect(ctx, r.ID, "remittance.paid", map[string]any{
		"remittance_id":      r.ID,
		"customer_id":        r.CustomerID,
		"beneficiary_id":     r.BeneficiaryID,
		"external_ref":       result.ExternalRef,
		"sponsor_account_id": result.Metadata["sponsor_account_id"],
		"amount_out_minor":   quote.AmountOutMinor,
		"currency":           quote.ToCurrency,
	})
	return nil
}

// Compensate reverte lançamentos e marca a remessa como compensada.
func (s *Saga) Compensate(ctx context.Context, remittanceID uuid.UUID) error {
	r, err := s.repo.GetByID(ctx, remittanceID)
	if err != nil {
		return err
	}

	if r.State != StateFailed {
		return fmt.Errorf("%w: só se compensa uma remessa falhada (estado actual: %s)", ErrInvalidTransition, r.State)
	}

	// Verificar se houve recolha — se sim, reverter lançamentos
	// (em produção consultaríamos connector_operation; no MVP verificamos o ledger)
	balance, err := s.ledger.Balance(ctx, "asset:transit:eur")
	if err != nil {
		return err
	}

	if balance > 0 {
		// Há fundos em trânsito: reverter para a carteira do cliente
		quote, err := s.getQuoteForRemittance(ctx, r)
		if err != nil {
			return err
		}
		walletCode := fmt.Sprintf("liability:wallet:customer:%s", r.CustomerID)
		_, err = s.ledger.Post(ctx,
			fmt.Sprintf("compensate:%s", r.ID),
			fmt.Sprintf("Compensação remessa %s", r.ID),
			&r.ID,
			[]ledger.EntryInput{
				{AccountCode: "asset:transit:eur", Direction: ledger.DirectionDebit, AmountMinor: quote.AmountInMinor, Currency: "EUR"},
				{AccountCode: walletCode, Direction: ledger.DirectionCredit, AmountMinor: quote.AmountInMinor, Currency: "EUR"},
			},
		)
		if err != nil {
			return fmt.Errorf("falha nos lançamentos de compensação: %w", err)
		}
	}

	if err := s.repo.UpdateState(ctx, r.ID, StateFailed, StateCompensated, "saga", nil); err != nil {
		return err
	}

	_ = s.outbox.PublishDirect(ctx, r.ID, "remittance.compensated", map[string]any{
		"remittance_id": r.ID,
		"customer_id":   r.CustomerID,
	})
	return nil
}

// --- helpers ---

func (s *Saga) getQuoteForRemittance(ctx context.Context, r *Remittance) (*connectors.Quote, error) {
	if r.QuoteID == nil {
		return nil, fmt.Errorf("remessa %s não tem cotação associada", r.ID)
	}
	return GetQuoteByID(ctx, s.db, *r.QuoteID)
}

func boolToStatus(ok bool) string {
	if ok {
		return "success"
	}
	return "failed"
}

func toMap(v any) map[string]any {
	b, _ := json.Marshal(v)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}
