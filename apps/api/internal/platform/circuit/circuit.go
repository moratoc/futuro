// Package circuit implementa um circuit breaker simples por conector.
//
// Estados: closed (normal) → open (após N falhas consecutivas, rejeita já)
// → half-open (após cooldown, deixa passar 1 tentativa de prova)
// → closed se a prova suceder, open de novo se falhar.
package circuit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker aberto")

type state int

const (
	stateClosed state = iota
	stateOpen
	stateHalfOpen
)

type Breaker struct {
	name             string
	failureThreshold int
	cooldown         time.Duration
	callTimeout      time.Duration

	mu            sync.Mutex
	state         state
	failures      int
	openedAt      time.Time
	probeInFlight bool
}

func New(name string, failureThreshold int, cooldown, callTimeout time.Duration) *Breaker {
	return &Breaker{
		name:             name,
		failureThreshold: failureThreshold,
		cooldown:         cooldown,
		callTimeout:      callTimeout,
	}
}

// Do executa fn sob o breaker: aplica timeout, conta falhas e abre/fecha o circuito.
func (b *Breaker) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if err := b.allow(); err != nil {
		return err
	}

	callCtx, cancel := context.WithTimeout(ctx, b.callTimeout)
	defer cancel()

	err := fn(callCtx)
	b.record(err)
	return err
}

func (b *Breaker) allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch b.state {
	case stateClosed:
		return nil
	case stateOpen:
		if time.Since(b.openedAt) >= b.cooldown {
			b.state = stateHalfOpen
			b.probeInFlight = true
			return nil // deixa passar a prova
		}
		return fmt.Errorf("%w: %s (cooldown até %s)", ErrOpen, b.name, b.openedAt.Add(b.cooldown).Format(time.RFC3339))
	case stateHalfOpen:
		if b.probeInFlight {
			return fmt.Errorf("%w: %s (prova em curso)", ErrOpen, b.name)
		}
		b.probeInFlight = true
		return nil
	}
	return nil
}

func (b *Breaker) record(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if err == nil {
		b.state = stateClosed
		b.failures = 0
		b.probeInFlight = false
		return
	}

	b.probeInFlight = false
	b.failures++
	if b.state == stateHalfOpen || b.failures >= b.failureThreshold {
		b.state = stateOpen
		b.openedAt = time.Now()
	}
}

// State devolve o estado actual como string (para métricas/admin).
func (b *Breaker) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case stateOpen:
		return "open"
	case stateHalfOpen:
		return "half-open"
	default:
		return "closed"
	}
}
