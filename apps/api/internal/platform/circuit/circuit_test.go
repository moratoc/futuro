package circuit

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func fail(ctx context.Context) error    { return errBoom }
func succeed(ctx context.Context) error { return nil }

func TestBreaker_OpensAfterThreshold(t *testing.T) {
	b := New("teste", 3, time.Minute, time.Second)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if err := b.Do(ctx, fail); !errors.Is(err, errBoom) {
			t.Fatalf("chamada %d: esperava errBoom, obteve %v", i, err)
		}
	}

	// 4ª chamada: circuito aberto, rejeitada sem executar
	if err := b.Do(ctx, succeed); !errors.Is(err, ErrOpen) {
		t.Fatalf("esperava ErrOpen, obteve %v", err)
	}
	if b.State() != "open" {
		t.Fatalf("estado esperado open, obtido %s", b.State())
	}
}

func TestBreaker_HalfOpenRecovers(t *testing.T) {
	b := New("teste", 1, 10*time.Millisecond, time.Second)
	ctx := context.Background()

	_ = b.Do(ctx, fail) // abre

	time.Sleep(15 * time.Millisecond) // espera cooldown

	// Prova em half-open: sucesso fecha o circuito
	if err := b.Do(ctx, succeed); err != nil {
		t.Fatalf("prova devia passar: %v", err)
	}
	if b.State() != "closed" {
		t.Fatalf("estado esperado closed, obtido %s", b.State())
	}
}

func TestBreaker_HalfOpenFailureReopens(t *testing.T) {
	b := New("teste", 1, 10*time.Millisecond, time.Second)
	ctx := context.Background()

	_ = b.Do(ctx, fail) // abre
	time.Sleep(15 * time.Millisecond)

	_ = b.Do(ctx, fail) // prova falha → reabre
	if b.State() != "open" {
		t.Fatalf("estado esperado open após prova falhada, obtido %s", b.State())
	}
}

func TestBreaker_Timeout(t *testing.T) {
	b := New("teste", 5, time.Minute, 20*time.Millisecond)
	ctx := context.Background()

	err := b.Do(ctx, func(ctx context.Context) error {
		select {
		case <-time.After(time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("esperava DeadlineExceeded, obteve %v", err)
	}
}
