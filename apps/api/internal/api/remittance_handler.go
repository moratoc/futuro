package api

import (
	"errors"
	"net/http"

	"github.com/futuro-remit/futuro/internal/customer"
	"github.com/futuro-remit/futuro/internal/platform/limits"
	"github.com/futuro-remit/futuro/internal/remittance"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RemittanceHandler struct {
	saga    *remittance.Saga
	repo    remittance.Repository
	custSvc customer.Service
	db      *pgxpool.Pool
}

func NewRemittanceHandler(saga *remittance.Saga, repo remittance.Repository, custSvc customer.Service, db *pgxpool.Pool) *RemittanceHandler {
	return &RemittanceHandler{saga: saga, repo: repo, custSvc: custSvc, db: db}
}

func (h *RemittanceHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.create)
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	r.Post("/{id}/collect", h.collect)
	r.Post("/{id}/compliance", h.compliance)
	r.Post("/{id}/pay", h.pay)
	r.Post("/{id}/compensate", h.compensate)
	return r
}

func (h *RemittanceHandler) create(w http.ResponseWriter, r *http.Request) {
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		Error(w, http.StatusBadRequest, "header Idempotency-Key obrigatório")
		return
	}

	var req struct {
		CustomerID    string `json:"customer_id"`
		BeneficiaryID string `json:"beneficiary_id"`
		AmountMinor   int64  `json:"amount_minor"`
		Currency      string `json:"currency"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}

	if req.AmountMinor <= 0 {
		Error(w, http.StatusBadRequest, "amount_minor tem de ser positivo")
		return
	}
	if req.Currency != "EUR" {
		Error(w, http.StatusBadRequest, "moeda não suportada no corredor actual (só EUR)")
		return
	}

	customerID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		Error(w, http.StatusBadRequest, "customer_id inválido")
		return
	}
	beneficiaryID, err := uuid.Parse(req.BeneficiaryID)
	if err != nil {
		Error(w, http.StatusBadRequest, "beneficiary_id inválido")
		return
	}

	// Verifica KYC aprovado antes de criar remessa
	c, err := h.custSvc.GetByID(r.Context(), customerID)
	if err != nil {
		if errors.Is(err, customer.ErrNotFound) {
			Error(w, http.StatusNotFound, "cliente não encontrado")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if c.KYCStatus != customer.KYCApproved {
		Error(w, http.StatusForbidden, "KYC não aprovado")
		return
	}

	result, err := h.saga.Create(r.Context(), remittance.CreateRequest{
		IdempotencyKey: idempotencyKey,
		CustomerID:     customerID,
		BeneficiaryID:  beneficiaryID,
		AmountMinor:    req.AmountMinor,
		Currency:       req.Currency,
	})
	if err != nil {
		if errors.Is(err, limits.ErrLimitExceeded) {
			Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	status := http.StatusCreated
	// Idempotência: se já existia, devolve 200
	if result.Quote == nil {
		status = http.StatusOK
	}

	JSON(w, status, map[string]any{
		"id":         result.Remittance.ID,
		"state":      result.Remittance.State,
		"quote":      result.Quote,
		"created_at": result.Remittance.CreatedAt,
	})
}

// list devolve remessas paginadas, com filtro opcional ?state=paid.
func (h *RemittanceHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	stateFilter := r.URL.Query().Get("state")

	items, total, err := h.repo.List(r.Context(), stateFilter, limit, offset)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []*remittance.Remittance{}
	}
	JSON(w, http.StatusOK, map[string]any{
		"data":   items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *RemittanceHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	rem, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		Error(w, http.StatusNotFound, "remessa não encontrada")
		return
	}

	resp := map[string]any{
		"id":               rem.ID,
		"customer_id":      rem.CustomerID,
		"beneficiary_id":   rem.BeneficiaryID,
		"state":            rem.State,
		"state_updated_at": rem.StateUpdatedAt,
		"created_at":       rem.CreatedAt,
	}
	if rem.ErrorCode != "" {
		resp["error_code"] = rem.ErrorCode
	}
	if rem.QuoteID != nil {
		if quote, qErr := remittance.GetQuoteByID(r.Context(), h.db, *rem.QuoteID); qErr == nil {
			resp["quote"] = quote
		}
	}
	JSON(w, http.StatusOK, resp)
}

func (h *RemittanceHandler) collect(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req struct {
		CustomerRef string `json:"customer_ref"`
	}
	_ = DecodeJSON(r, &req)

	if err := h.saga.Collect(r.Context(), remittance.CollectRequest{
		RemittanceID: id,
		CustomerRef:  req.CustomerRef,
	}); err != nil {
		if errors.Is(err, remittance.ErrInvalidTransition) {
			Error(w, http.StatusConflict, err.Error())
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	rem, _ := h.repo.GetByID(r.Context(), id)
	JSON(w, http.StatusOK, rem)
}

func (h *RemittanceHandler) compliance(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req struct {
		SenderName      string `json:"sender_name"`
		SenderCountry   string `json:"sender_country"`
		ReceiverName    string `json:"receiver_name"`
		ReceiverCountry string `json:"receiver_country"`
		Purpose         string `json:"purpose"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}

	if err := h.saga.CheckCompliance(r.Context(), remittance.ComplianceRequest{
		RemittanceID:    id,
		SenderName:      req.SenderName,
		SenderCountry:   req.SenderCountry,
		ReceiverName:    req.ReceiverName,
		ReceiverCountry: req.ReceiverCountry,
		Purpose:         req.Purpose,
	}); err != nil {
		if errors.Is(err, remittance.ErrInvalidTransition) {
			Error(w, http.StatusConflict, err.Error())
			return
		}
		Error(w, http.StatusForbidden, err.Error())
		return
	}

	rem, _ := h.repo.GetByID(r.Context(), id)
	JSON(w, http.StatusOK, rem)
}

func (h *RemittanceHandler) pay(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req struct {
		BeneficiaryName  string `json:"beneficiary_name"`
		LookupKeyType    string `json:"lookup_key_type"`
		LookupKey        string `json:"lookup_key"`
		SponsorAccountID string `json:"sponsor_account_id"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}

	if err := h.saga.Pay(r.Context(), remittance.PayRequest{
		RemittanceID:     id,
		BeneficiaryName:  req.BeneficiaryName,
		LookupKeyType:    req.LookupKeyType,
		LookupKey:        req.LookupKey,
		SponsorAccountID: req.SponsorAccountID,
	}); err != nil {
		if errors.Is(err, remittance.ErrInvalidTransition) {
			Error(w, http.StatusConflict, err.Error())
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	rem, _ := h.repo.GetByID(r.Context(), id)
	JSON(w, http.StatusOK, rem)
}

func (h *RemittanceHandler) compensate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.saga.Compensate(r.Context(), id); err != nil {
		if errors.Is(err, remittance.ErrInvalidTransition) {
			Error(w, http.StatusConflict, err.Error())
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	rem, _ := h.repo.GetByID(r.Context(), id)
	JSON(w, http.StatusOK, rem)
}
