package api

import (
	"context"
	"net/http"
	"strconv"

	"github.com/futuro-remit/futuro/internal/reconciliation"
	"github.com/futuro-remit/futuro/internal/remittance"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DemoResetter é implementado pelo serviço de demo (só existe com DEMO_MODE=true).
type DemoResetter interface {
	Reset(ctx context.Context) error
}

type AdminHandler struct {
	repo  remittance.Repository
	recon *reconciliation.Service
	db    *pgxpool.Pool
	demo  DemoResetter // nil fora do modo demo
}

func NewAdminHandler(repo remittance.Repository, recon *reconciliation.Service, db *pgxpool.Pool, demo DemoResetter) *AdminHandler {
	return &AdminHandler{repo: repo, recon: recon, db: db, demo: demo}
}

func (h *AdminHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/reconciliation", h.reconciliation)
	r.Get("/remittances/{id}/events", h.remittanceEvents)
	r.Get("/metrics", h.metrics)
	r.Post("/demo/reset", h.demoReset)
	return r
}

// metrics devolve os indicadores do dashboard: remessas de hoje, volume EUR
// de hoje e taxa de sucesso global. Tudo derivado da BD, nada acumulado à parte.
func (h *AdminHandler) metrics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var todayCount int
	var todayVolume int64
	err := h.db.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(q.amount_in_minor), 0)
		FROM remittance rem
		LEFT JOIN quote q ON q.id = rem.quote_id
		WHERE rem.created_at >= date_trunc('day', now() AT TIME ZONE 'utc')`,
	).Scan(&todayCount, &todayVolume)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var succeeded, finished int
	err = h.db.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE state IN ('paid','reconciled')),
		       COUNT(*) FILTER (WHERE state IN ('paid','reconciled','failed','compensated'))
		FROM remittance`,
	).Scan(&succeeded, &finished)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	successRate := 0.0
	if finished > 0 {
		successRate = float64(succeeded) / float64(finished)
	}

	JSON(w, http.StatusOK, map[string]any{
		"remittances_today":  todayCount,
		"volume_today_minor": todayVolume,
		"volume_currency":    "EUR",
		"success_rate":       successRate,
	})
}

// demoReset limpa e re-seeda o ambiente. 404 fora do modo demo.
func (h *AdminHandler) demoReset(w http.ResponseWriter, r *http.Request) {
	if h.demo == nil {
		Error(w, http.StatusNotFound, "modo demo não activo")
		return
	}
	if err := h.demo.Reset(r.Context()); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"status": "reset completo"})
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
