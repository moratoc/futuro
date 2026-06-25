package integration_test

import (
	"context"
	"os"
	"testing"

	"github.com/futuro-remit/futuro/internal/ledger"
	"github.com/futuro-remit/futuro/internal/platform/db"
	"github.com/google/uuid"
)

func newTestLedger(t *testing.T) ledger.Service {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL não definida — a saltar testes de integração")
	}
	pool, err := db.NewPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return ledger.NewPostgresService(pool)
}

// TestLedgerInvariant_SumZero verifica que todos os lançamentos somam zero por moeda.
func TestLedgerInvariant_SumZero(t *testing.T) {
	svc := newTestLedger(t)
	ctx := context.Background()

	key := "test-invariant-" + uuid.NewString()

	_, err := svc.Post(ctx, key, "teste de invariante", nil, []ledger.EntryInput{
		{AccountCode: "asset:nostro:eur", Direction: ledger.DirectionDebit, AmountMinor: 10000, Currency: "EUR"},
		{AccountCode: "revenue:fee:eur", Direction: ledger.DirectionCredit, AmountMinor: 10000, Currency: "EUR"},
	})
	if err != nil {
		t.Fatalf("Post: %v", err)
	}

	if err := svc.VerifyInvariants(ctx); err != nil {
		t.Errorf("invariante violada: %v", err)
	}
}

// TestLedgerInvariant_RejectsImbalanced verifica que uma transacção desequilibrada é rejeitada.
func TestLedgerInvariant_RejectsImbalanced(t *testing.T) {
	svc := newTestLedger(t)
	ctx := context.Background()

	_, err := svc.Post(ctx, "test-imbalanced-"+uuid.NewString(), "desequilibrado", nil, []ledger.EntryInput{
		{AccountCode: "asset:nostro:eur", Direction: ledger.DirectionDebit, AmountMinor: 10000, Currency: "EUR"},
		{AccountCode: "revenue:fee:eur", Direction: ledger.DirectionCredit, AmountMinor: 9999, Currency: "EUR"},
	})
	if err == nil {
		t.Error("esperava erro por transacção desequilibrada, mas não ocorreu")
	}
}

// TestLedgerIdempotency verifica que reenviar a mesma chave não duplica lançamentos.
func TestLedgerIdempotency(t *testing.T) {
	svc := newTestLedger(t)
	ctx := context.Background()

	key := "test-idempotency-" + uuid.NewString()
	entries := []ledger.EntryInput{
		{AccountCode: "asset:nostro:eur", Direction: ledger.DirectionDebit, AmountMinor: 5000, Currency: "EUR"},
		{AccountCode: "revenue:fee:eur", Direction: ledger.DirectionCredit, AmountMinor: 5000, Currency: "EUR"},
	}

	tx1, err := svc.Post(ctx, key, "primeira chamada", nil, entries)
	if err != nil {
		t.Fatalf("primeira Post: %v", err)
	}

	tx2, err := svc.Post(ctx, key, "segunda chamada (reenvio)", nil, entries)
	if err != nil {
		t.Fatalf("segunda Post: %v", err)
	}

	if tx1.ID != tx2.ID {
		t.Errorf("idempotência violada: criadas duas transacções distintas (%s vs %s)", tx1.ID, tx2.ID)
	}

	if len(tx2.Entries) != len(entries) {
		t.Errorf("esperava %d lançamentos, obteve %d", len(entries), len(tx2.Entries))
	}
}

// TestLedgerBalance verifica que o saldo derivado dos lançamentos é correcto.
func TestLedgerBalance(t *testing.T) {
	svc := newTestLedger(t)
	ctx := context.Background()

	// Cria conta de teste isolada
	code := "asset:test:" + uuid.NewString()[:8]
	_, err := svc.CreateAccount(ctx, code, ledger.AccountTypeAsset, "EUR", "conta de teste")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	// Regista dois lançamentos
	for i, amount := range []int64{3000, 2000} {
		key := "test-balance-" + uuid.NewString()
		_, err := svc.Post(ctx, key, "teste de saldo", nil, []ledger.EntryInput{
			{AccountCode: "asset:nostro:eur", Direction: ledger.DirectionCredit, AmountMinor: amount, Currency: "EUR"},
			{AccountCode: code, Direction: ledger.DirectionDebit, AmountMinor: amount, Currency: "EUR"},
		})
		if err != nil {
			t.Fatalf("Post %d: %v", i, err)
		}
	}

	balance, err := svc.Balance(ctx, code)
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}

	if balance != 5000 {
		t.Errorf("saldo esperado 5000, obtido %d", balance)
	}
}
