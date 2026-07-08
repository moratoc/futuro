package outbox

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WebhookDispatcher entrega eventos via HTTP POST para um endpoint configurado.
type WebhookDispatcher struct {
	endpoint string
	secret   string
	client   *http.Client
}

func NewWebhookDispatcher(endpoint, secret string) *WebhookDispatcher {
	return &WebhookDispatcher{
		endpoint: endpoint,
		secret:   secret,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (d *WebhookDispatcher) Dispatch(ctx context.Context, event *Event) error {
	if d.endpoint == "" {
		// Sem endpoint configurado: log apenas (modo sandbox)
		return nil
	}

	body, err := json.Marshal(map[string]any{
		"id":           event.ID,
		"event_type":   event.EventType,
		"aggregate_id": event.AggregateID,
		"payload":      event.Payload,
		"occurred_at":  event.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("webhook: falha ao serializar: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("webhook: falha ao criar pedido: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if d.secret != "" {
		// HMAC-SHA256 do corpo — o receptor recalcula com o segredo partilhado
		// e compara em tempo constante para autenticar a origem.
		mac := hmac.New(sha256.New, []byte(d.secret))
		mac.Write(body)
		req.Header.Set("X-Futuro-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: falha na entrega: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook: receptor devolveu %d", resp.StatusCode)
	}
	return nil
}
