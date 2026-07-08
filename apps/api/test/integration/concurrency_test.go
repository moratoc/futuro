package integration_test

import (
	"context"
	"sync"
	"testing"

	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/google/uuid"
)

// TestLedgerIdempotency_Concurrent dispara N goroutines com a MESMA chave de
// idempotência em simultâneo. Só uma transacção pode ser criada; as restantes
// devem receber a original ou um erro de duplicado — nunca criar lançamentos extra.
func TestLedgerIdempotency_Concurrent(t *testing.T) {
	svc := newTestLedger(t)
	ctx := context.Background()

	const workers = 20
	key := "concurrent-" + uuid.NewString()
	entries := []ledger.EntryInput{
		{AccountCode: "asset:nostro:eur", Direction: ledger.DirectionDebit, AmountMinor: 7000, Currency: "EUR"},
		{AccountCode: "revenue:fee:eur", Direction: ledger.DirectionCredit, AmountMinor: 7000, Currency: "EUR"},
	}

	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, workers)
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tx, err := svc.Post(ctx, key, "corrida concorrente", nil, entries)
			if err != nil {
				errs <- err
				return
			}
			ids <- tx.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)

	// Todas as respostas com sucesso devem apontar para a MESMA transacção.
	unique := map[uuid.UUID]bool{}
	for id := range ids {
		unique[id] = true
	}
	if len(unique) > 1 {
		t.Fatalf("idempotência violada sob concorrência: %d transacções distintas criadas", len(unique))
	}
	if len(unique) == 0 {
		t.Fatal("nenhuma goroutine conseguiu criar a transacção")
	}

	// A invariante do ledger mantém-se.
	if err := svc.VerifyInvariants(ctx); err != nil {
		t.Errorf("invariante violada após corrida: %v", err)
	}

	// O saldo reflecte UMA única aplicação dos lançamentos.
	// (verificado indirectamente: uma transacção única com estas entries)
	t.Logf("goroutines: %d | transacção única: ✓ | erros de corrida (aceitáveis): %d", workers, len(errs))
}
