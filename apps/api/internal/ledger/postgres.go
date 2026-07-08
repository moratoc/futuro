package ledger

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresService struct {
	db *pgxpool.Pool
}

func NewPostgresService(db *pgxpool.Pool) Service {
	return &postgresService{db: db}
}

func (s *postgresService) Post(ctx context.Context, idempotencyKey, description string, remittanceID *uuid.UUID, inputs []EntryInput) (*Transaction, error) {
	if err := validateEntries(inputs); err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("falha ao iniciar transacção: %w", err)
	}
	defer tx.Rollback(ctx)

	// Idempotência: verifica se a chave já existe
	var existingID uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT id FROM ledger_transaction WHERE idempotency_key = $1`,
		idempotencyKey,
	).Scan(&existingID)

	if err == nil {
		tx.Rollback(ctx)
		return s.getTransactionByID(ctx, existingID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("erro ao verificar idempotência: %w", err)
	}

	txID := uuid.New()
	_, err = tx.Exec(ctx,
		`INSERT INTO ledger_transaction (id, idempotency_key, remittance_id, description)
		 VALUES ($1, $2, $3, $4)`,
		txID, idempotencyKey, remittanceID, description,
	)
	if err != nil {
		// Corrida: outra goroutine/processo inseriu a mesma chave entre o SELECT
		// e este INSERT. Trata como reenvio idempotente — devolve a original.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			_ = tx.Rollback(ctx)
			var winnerID uuid.UUID
			if scanErr := s.db.QueryRow(ctx,
				`SELECT id FROM ledger_transaction WHERE idempotency_key = $1`,
				idempotencyKey,
			).Scan(&winnerID); scanErr == nil {
				return s.getTransactionByID(ctx, winnerID)
			}
		}
		return nil, fmt.Errorf("falha ao criar ledger_transaction: %w", err)
	}

	entries := make([]Entry, 0, len(inputs))
	for _, input := range inputs {
		var accountID uuid.UUID
		err = tx.QueryRow(ctx,
			`SELECT id FROM account WHERE code = $1`,
			input.AccountCode,
		).Scan(&accountID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: %s", ErrAccountNotFound, input.AccountCode)
			}
			return nil, fmt.Errorf("erro ao resolver conta %s: %w", input.AccountCode, err)
		}

		entryID := uuid.New()
		_, err = tx.Exec(ctx,
			`INSERT INTO entry (id, ledger_transaction_id, account_id, direction, amount_minor, currency)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			entryID, txID, accountID, string(input.Direction), input.AmountMinor, input.Currency,
		)
		if err != nil {
			return nil, fmt.Errorf("falha ao criar lançamento: %w", err)
		}

		entries = append(entries, Entry{
			ID:                  entryID,
			LedgerTransactionID: txID,
			AccountID:           accountID,
			Direction:           input.Direction,
			AmountMinor:         input.AmountMinor,
			Currency:            input.Currency,
		})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("falha ao confirmar transacção: %w", err)
	}

	return &Transaction{
		ID:             txID,
		IdempotencyKey: idempotencyKey,
		RemittanceID:   remittanceID,
		Description:    description,
		Entries:        entries,
	}, nil
}

func (s *postgresService) GetAccount(ctx context.Context, code string) (*Account, error) {
	var a Account
	err := s.db.QueryRow(ctx,
		`SELECT id, code, type, currency, COALESCE(description, ''), created_at
		 FROM account WHERE code = $1`, code,
	).Scan(&a.ID, &a.Code, &a.Type, &a.Currency, &a.Description, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (s *postgresService) CreateAccount(ctx context.Context, code string, accountType AccountType, currency, description string) (*Account, error) {
	a := &Account{
		ID:          uuid.New(),
		Code:        code,
		Type:        accountType,
		Currency:    currency,
		Description: description,
	}
	err := s.db.QueryRow(ctx,
		`INSERT INTO account (id, code, type, currency, description)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description
		 RETURNING created_at`,
		a.ID, a.Code, string(a.Type), a.Currency, a.Description,
	).Scan(&a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar conta: %w", err)
	}
	return a, nil
}

func (s *postgresService) Balance(ctx context.Context, accountCode string) (int64, error) {
	var balance int64
	err := s.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(
		     CASE WHEN e.direction = 'debit' THEN e.amount_minor ELSE -e.amount_minor END
		 ), 0)
		 FROM entry e
		 JOIN account a ON a.id = e.account_id
		 WHERE a.code = $1`, accountCode,
	).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("erro ao calcular saldo: %w", err)
	}
	return balance, nil
}

func (s *postgresService) VerifyInvariants(ctx context.Context) error {
	rows, err := s.db.Query(ctx,
		`SELECT ledger_transaction_id, currency,
		        SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE -amount_minor END) AS balance
		 FROM entry
		 GROUP BY ledger_transaction_id, currency
		 HAVING SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE -amount_minor END) <> 0`,
	)
	if err != nil {
		return fmt.Errorf("erro ao verificar invariantes: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var txID uuid.UUID
		var currency string
		var balance int64
		_ = rows.Scan(&txID, &currency, &balance)
		return fmt.Errorf("%w: transacção %s moeda %s saldo=%d", ErrImbalancedTransaction, txID, currency, balance)
	}
	return nil
}

func (s *postgresService) getTransactionByID(ctx context.Context, id uuid.UUID) (*Transaction, error) {
	var t Transaction
	err := s.db.QueryRow(ctx,
		`SELECT id, idempotency_key, remittance_id, description, created_at
		 FROM ledger_transaction WHERE id = $1`, id,
	).Scan(&t.ID, &t.IdempotencyKey, &t.RemittanceID, &t.Description, &t.CreatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx,
		`SELECT id, ledger_transaction_id, account_id, direction, amount_minor, currency, created_at
		 FROM entry WHERE ledger_transaction_id = $1`, id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.LedgerTransactionID, &e.AccountID, &e.Direction, &e.AmountMinor, &e.Currency, &e.CreatedAt); err != nil {
			return nil, err
		}
		t.Entries = append(t.Entries, e)
	}
	return &t, nil
}

// validateEntries verifica a invariante de soma-zero antes de tocar na base de dados.
func validateEntries(inputs []EntryInput) error {
	sums := make(map[string]int64)
	for _, e := range inputs {
		if e.Direction == DirectionDebit {
			sums[e.Currency] += e.AmountMinor
		} else {
			sums[e.Currency] -= e.AmountMinor
		}
	}
	for currency, sum := range sums {
		if sum != 0 {
			return fmt.Errorf("%w: moeda %s diferença=%d", ErrImbalancedTransaction, currency, sum)
		}
	}
	return nil
}
