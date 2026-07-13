package api

import (
	"errors"
	"net/http"

	"github.com/futuro-remit/futuro/internal/customer"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	kyc *customer.KYCService
	svc customer.Service
}

func NewCustomerHandler(kyc *customer.KYCService, svc customer.Service) *CustomerHandler {
	return &CustomerHandler{kyc: kyc, svc: svc}
}

func (h *CustomerHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.create)
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	r.Post("/{id}/beneficiaries", h.createBeneficiary)
	r.Get("/{id}/beneficiaries", h.listBeneficiaries)
	return r
}

func (h *CustomerHandler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FullName       string `json:"full_name"`
		Email          string `json:"email"`
		Phone          string `json:"phone"`
		DateOfBirth    string `json:"date_of_birth"`
		Nationality    string `json:"nationality"`
		DocumentType   string `json:"document_type"`
		DocumentNumber string `json:"document_number"`
		DocumentExpiry string `json:"document_expiry"`
		AddressLine    string `json:"address_line"`
		PostalCode     string `json:"postal_code"`
		City           string `json:"city"`
		Country        string `json:"country"`
		SelfieRef      string `json:"selfie_ref"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}

	result, err := h.kyc.Onboard(r.Context(), customer.OnboardRequest{
		CreateCustomerRequest: customer.CreateCustomerRequest{
			FullName:       req.FullName,
			Email:          req.Email,
			Phone:          req.Phone,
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
		},
	})
	if err != nil {
		if errors.Is(err, customer.ErrEmailDuplicate) {
			Error(w, http.StatusConflict, "email já registado")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusCreated, map[string]any{
		"id":           result.Customer.ID,
		"full_name":    result.Customer.FullName,
		"kyc_status":   result.Customer.KYCStatus,
		"kyc_decision": result.KYCDecision,
		"wallet_code":  result.WalletCode,
		"created_at":   result.Customer.CreatedAt,
	})
}

func (h *CustomerHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	list, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []*customer.Customer{}
	}
	JSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *CustomerHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, customer.ErrNotFound) {
			Error(w, http.StatusNotFound, "cliente não encontrado")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, c)
}

func (h *CustomerHandler) createBeneficiary(w http.ResponseWriter, r *http.Request) {
	customerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req struct {
		Name          string `json:"name"`
		LookupKeyType string `json:"lookup_key_type"`
		LookupKey     string `json:"lookup_key"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "corpo JSON inválido")
		return
	}

	b, err := h.svc.CreateBeneficiary(r.Context(), customer.CreateBeneficiaryRequest{
		CustomerID:    customerID,
		Name:          req.Name,
		LookupKeyType: req.LookupKeyType,
		LookupKey:     req.LookupKey,
	})
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, b)
}

func (h *CustomerHandler) listBeneficiaries(w http.ResponseWriter, r *http.Request) {
	customerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	list, err := h.svc.ListBeneficiaries(r.Context(), customerID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"data": list})
}
