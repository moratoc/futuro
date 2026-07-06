package reconciliation

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AccountPosition é a posição de uma conta derivada do ledger.
type AccountPosition struct {
	AccountCode  string    `json:"account_code"`
	AccountType  string    `json:"account_type"`
	Currency     string    `json:"currency"`
	BalanceMinor int64     `json:"balance_minor"`
	EntryCount   int       `json:"entry_count"`
	AsOf         time.Time `json:"as_of"`
}

// InvariantViolation é uma transacção que viola a soma-zero.
type InvariantViolation struct {
	LedgerTransactionID string `json:"ledger_transaction_id"`
	Currency            string `json:"currency"`
	ImbalanceMinor      int64  `json:"imbalance_minor"`
}

// Report é o relatório de reconciliação interna.
type Report struct {
	GeneratedAt time.Time            `json:"generated_at"`
	Positions   []AccountPosition    `json:"positions"`
	Violations  []InvariantViolation `json:"violations"`
	Healthy     bool                 `json:"healthy"`
}

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// Run gera o relatório completo: posição de todas as contas + violações de invariante.
func (s *Service) Run(ctx context.Context) (*Report, error) {
	positions, err := s.positions(ctx)
	if err != nil {
		return nil, err
	}
	violations, err := s.violations(ctx)
	if err != nil {
		return nil, err
	}
	return &Report{
		GeneratedAt: time.Now().UTC(),
		Positions:   positions,
		Violations:  violations,
		Healthy:     len(violations) == 0,
	}, nil
}

func (s *Service) positions(ctx context.Context) ([]AccountPosition, error) {
	rows, err := s.db.Query(ctx,
		`SELECT a.code, a.type, a.currency,
		        COALESCE(SUM(CASE WHEN e.direction = 'debit' THEN e.amount_minor ELSE -e.amount_minor END), 0),
		        COUNT(e.id)
		 FROM account a
		 LEFT JOIN entry e ON e.account_id = a.id
		 GROUP BY a.code, a.type, a.currency
		 ORDER BY a.code`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now().UTC()
	var positions []AccountPosition
	for rows.Next() {
		var p AccountPosition
		if err := rows.Scan(&p.AccountCode, &p.AccountType, &p.Currency, &p.BalanceMinor, &p.EntryCount); err != nil {
			return nil, err
		}
		p.AsOf = now
		positions = append(positions, p)
	}
	return positions, nil
}

func (s *Service) violations(ctx context.Context) ([]InvariantViolation, error) {
	rows, err := s.db.Query(ctx,
		`SELECT ledger_transaction_id::text, currency,
		        SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE -amount_minor END)
		 FROM entry
		 GROUP BY ledger_transaction_id, currency
		 HAVING SUM(CASE WHEN direction = 'debit' THEN amount_minor ELSE -amount_minor END) <> 0`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	violations := []InvariantViolation{}
	for rows.Next() {
		var v InvariantViolation
		if err := rows.Scan(&v.LedgerTransactionID, &v.Currency, &v.ImbalanceMinor); err != nil {
			return nil, err
		}
		violations = append(violations, v)
	}
	return violations, nil
}
