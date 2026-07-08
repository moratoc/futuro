package connectors

import (
	"context"

	"github.com/futuro-remit/futuro/internal/platform/circuit"
)

// Decorators que envolvem cada conector num circuit breaker.
// Trocar de parceiro continua a ser trocar o adapter interior;
// o breaker é transversal e fica no ponto de composição.

type payoutWithBreaker struct {
	inner   PayoutConnector
	breaker *circuit.Breaker
}

func NewPayoutWithBreaker(inner PayoutConnector, b *circuit.Breaker) PayoutConnector {
	return &payoutWithBreaker{inner: inner, breaker: b}
}

func (p *payoutWithBreaker) Pay(ctx context.Context, req PayoutRequest) (ConnectorResult, error) {
	var result ConnectorResult
	err := p.breaker.Do(ctx, func(ctx context.Context) error {
		var innerErr error
		result, innerErr = p.inner.Pay(ctx, req)
		return innerErr
	})
	return result, err
}

func (p *payoutWithBreaker) Status(ctx context.Context, externalRef string) (PayoutStatus, error) {
	var status PayoutStatus
	err := p.breaker.Do(ctx, func(ctx context.Context) error {
		var innerErr error
		status, innerErr = p.inner.Status(ctx, externalRef)
		return innerErr
	})
	return status, err
}

func (p *payoutWithBreaker) Reverse(ctx context.Context, externalRef string) error {
	return p.breaker.Do(ctx, func(ctx context.Context) error {
		return p.inner.Reverse(ctx, externalRef)
	})
}

type collectionWithBreaker struct {
	inner   CollectionConnector
	breaker *circuit.Breaker
}

func NewCollectionWithBreaker(inner CollectionConnector, b *circuit.Breaker) CollectionConnector {
	return &collectionWithBreaker{inner: inner, breaker: b}
}

func (c *collectionWithBreaker) Collect(ctx context.Context, req CollectionRequest) (ConnectorResult, error) {
	var result ConnectorResult
	err := c.breaker.Do(ctx, func(ctx context.Context) error {
		var innerErr error
		result, innerErr = c.inner.Collect(ctx, req)
		return innerErr
	})
	return result, err
}

func (c *collectionWithBreaker) Refund(ctx context.Context, externalRef string, req RefundRequest) error {
	return c.breaker.Do(ctx, func(ctx context.Context) error {
		return c.inner.Refund(ctx, externalRef, req)
	})
}

type fxWithBreaker struct {
	inner   FxConnector
	breaker *circuit.Breaker
}

func NewFxWithBreaker(inner FxConnector, b *circuit.Breaker) FxConnector {
	return &fxWithBreaker{inner: inner, breaker: b}
}

func (f *fxWithBreaker) GetQuote(ctx context.Context, req QuoteRequest) (Quote, error) {
	var quote Quote
	err := f.breaker.Do(ctx, func(ctx context.Context) error {
		var innerErr error
		quote, innerErr = f.inner.GetQuote(ctx, req)
		return innerErr
	})
	return quote, err
}
