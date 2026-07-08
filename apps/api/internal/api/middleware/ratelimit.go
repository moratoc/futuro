package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// RateLimit é um limitador token-bucket em memória, por IP de origem.
// Suficiente para o MVP num único processo; em produção multi-instância
// substituir por um limitador partilhado (ex: Redis).
func RateLimit(requestsPerMinute int) func(http.Handler) http.Handler {
	type bucket struct {
		tokens   float64
		lastSeen time.Time
	}

	var (
		mu      sync.Mutex
		buckets = map[string]*bucket{}
	)
	refillPerSec := float64(requestsPerMinute) / 60.0
	burst := float64(requestsPerMinute)

	// Limpeza periódica de IPs inactivos
	go func() {
		for range time.Tick(5 * time.Minute) {
			mu.Lock()
			cutoff := time.Now().Add(-10 * time.Minute)
			for ip, b := range buckets {
				if b.lastSeen.Before(cutoff) {
					delete(buckets, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}

			mu.Lock()
			b, ok := buckets[ip]
			now := time.Now()
			if !ok {
				b = &bucket{tokens: burst, lastSeen: now}
				buckets[ip] = b
			}
			elapsed := now.Sub(b.lastSeen).Seconds()
			b.tokens = min(burst, b.tokens+elapsed*refillPerSec)
			b.lastSeen = now
			allowed := b.tokens >= 1
			if allowed {
				b.tokens--
			}
			mu.Unlock()

			if !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"demasiados pedidos — tenta novamente em breve"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
