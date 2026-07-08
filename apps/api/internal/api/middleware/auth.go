package middleware

import (
	"crypto/subtle"
	"net/http"
)

// APIKey valida o header X-Api-Key contra a chave configurada.
// Comparação em tempo constante para evitar timing attacks.
func APIKey(key string) func(http.Handler) http.Handler {
	expected := []byte(key)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := []byte(r.Header.Get("X-Api-Key"))
			if len(got) != len(expected) || subtle.ConstantTimeCompare(got, expected) != 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"não autorizado"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
