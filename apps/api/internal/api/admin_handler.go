package api

import (
	"net/http"
	"strconv"

	"github.com/futuro-remit/futuro/internal/reconciliation"
	"github.com/futuro-remit/futuro/internal/remittance"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type AdminHandler struct {
	repo  remittance.Repository
	recon *reconciliation.Service
}

func NewAdminHandler(repo remittance.Repository, recon *reconciliation.Service) *AdminHandler {
	return &AdminHandler{repo: repo, recon: recon}
}

func (h *AdminHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/reconciliation", h.reconciliation)
	r.Get("/remittances/{id}/events", h.remittanceEvents)
	return r
}

// reconciliation devolve o relatório de posição por conta + violações de invariante.
func (h *AdminHandler) reconciliation(w http.ResponseWriter, r *http.Request) {
	report, err := h.recon.Run(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, report)
}

// remittanceEvents devolve o histórico de transições (auditoria).
func (h *AdminHandler) remittanceEvents(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	events, err := h.repo.ListEvents(r.Context(), id)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"data": events})
}

// parsePagination lê limit/offset da query string com defaults sensatos.
func parsePagination(r *http.Request) (limit, offset int) {
	limit = 20
	offset = 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 100 {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return limit, offset
}
