package limits

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLimitExceeded = errors.New("limite excedido")

type Checker struct {
	db *pgxpool.Pool
}

func NewChecker(db *pgxpool.Pool) *Checker {
	return &Checker{db: db}
}

// Check verifica todos os limites aplicáveis antes de criar uma remessa.
// Devolve ErrLimitExceeded se algum limite for ultrapassado.
func (c *Checker) Check(ctx context.Context, customerID uuid.UUID, amountMinor int64, currency string) error {
	if err := c.checkPerRemittance(ctx, amountMinor, currency); err != nil {
		return err
	}
	if err := c.checkPerDay(ctx, customerID, amountMinor, currency); err != nil {
		return err
	}
	if err := c.checkPerMonth(ctx, customerID, amountMinor, currency); err != nil {
		return err
	}
	return nil
}

func (c *Checker) checkPerRemittance(ctx context.Context, amountMinor int64, currency string) error {
	var limit int64
	err := c.db.QueryRow(ctx,
		`SELECT amount_minor FROM limit_policy
		 WHERE scope = 'per_remittance' AND currency = $1
		   AND active_from <= NOW()
		   AND (active_until IS NULL OR active_until > NOW())
		 ORDER BY active_from DESC LIMIT 1`,
		currency,
	).Scan(&limit)
	if err != nil {
		return nil // sem política configurada: permitir
	}
	if amountMinor > limit {
		return fmt.Errorf("%w: valor por remessa %d %s excede máximo %d", ErrLimitExceeded, amountMinor, currency, limit)
	}
	return nil
}

func (c *Checker) checkPerDay(ctx context.Context, customerID uuid.UUID, amountMinor int64, currency string) error {
	return c.checkPeriod(ctx, customerID, amountMinor, currency, "per_day", truncateDay(time.Now().UTC()))
}

func (c *Checker) checkPerMonth(ctx context.Context, customerID uuid.UUID, amountMinor int64, currency string) error {
	return c.checkPeriod(ctx, customerID, amountMinor, currency, "per_month", truncateMonth(time.Now().UTC()))
}

func (c *Checker) checkPeriod(ctx context.Context, customerID uuid.UUID, newAmount int64, currency, scope string, since time.Time) error {
	var limit int64
	err := c.db.QueryRow(ctx,
		`SELECT amount_minor FROM limit_policy
		 WHERE scope = $1 AND currency = $2
		   AND active_from <= NOW()
		   AND (active_until IS NULL OR active_until > NOW())
		 ORDER BY active_from DESC LIMIT 1`,
		scope, currency,
	).Scan(&limit)
	if err != nil {
		return nil
	}

	// Soma dos lançamentos de débito na carteira do cliente desde `since`
	// (cada remessa debita a carteira — é a única fonte de verdade do volume enviado)
	walletCode := fmt.Sprintf("liability:wallet:customer:%s", customerID)
	var sent int64
	err = c.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(e.amount_minor), 0)
		 FROM entry e
		 JOIN account a ON a.id = e.account_id
		 WHERE a.code = $1
		   AND e.direction = 'debit'
		   AND e.currency = $2
		   AND e.created_at >= $3`,
		walletCode, currency, since,
	).Scan(&sent)
	if err != nil {
		return nil
	}

	if sent+newAmount > limit {
		return fmt.Errorf("%w: volume %s de %d %s excederia máximo %d (já enviado: %d)",
			ErrLimitExceeded, scope, sent+newAmount, currency, limit, sent)
	}
	return nil
}

func truncateDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func truncateMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}
