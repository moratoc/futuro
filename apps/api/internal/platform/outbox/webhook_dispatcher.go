package outbox

import (
	"bytes"
	"context"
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
		req.Header.Set("X-Futuro-Signature", d.secret) // substituir por HMAC-SHA256 em produção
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
