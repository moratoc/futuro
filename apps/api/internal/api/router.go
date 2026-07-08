package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	apimiddleware "github.com/futuro-remit/futuro/internal/api/middleware"
)

func NewRouter(
	apiKey string,
	customers *CustomerHandler,
	remittances *RemittanceHandler,
	admin *AdminHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	r.Route("/v1", func(r chi.Router) {
		r.Use(apimiddleware.RateLimit(300)) // 300 pedidos/min por IP
		r.Use(apimiddleware.APIKey(apiKey))

		r.Mount("/customers", customers.Routes())
		r.Mount("/remittances", remittances.Routes())
		r.Mount("/admin", admin.Routes())
	})

	// OpenAPI spec servida estaticamente
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "internal/api/openapi.yaml")
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		Error(w, http.StatusNotFound, fmt.Sprintf("rota não encontrada: %s %s", r.Method, r.URL.Path))
	})

	return r
}
