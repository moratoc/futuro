package remittance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/futuro-remit/futuro/internal/connectors"
)

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Create(ctx context.Context, rem *Remittance) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO remittance (id, idempotency_key, customer_id, beneficiary_id, state, state_updated_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		rem.ID, rem.IdempotencyKey, rem.CustomerID, rem.BeneficiaryID,
		string(rem.State), rem.StateUpdatedAt, rem.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("falha ao inserir remessa: %w", err)
	}
	return nil
}

func (r *postgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*Remittance, error) {
	return r.scan(ctx, `SELECT id, idempotency_key, customer_id, beneficiary_id, quote_id, state, state_updated_at, COALESCE(error_code,''), created_at
	                     FROM remittance WHERE id = $1`, id)
}

func (r *postgresRepo) GetByIdempotencyKey(ctx context.Context, key string) (*Remittance, error) {
	return r.scan(ctx, `SELECT id, idempotency_key, customer_id, beneficiary_id, quote_id, state, state_updated_at, COALESCE(error_code,''), created_at
	                     FROM remittance WHERE idempotency_key = $1`, key)
}

func (r *postgresRepo) scan(ctx context.Context, query string, arg any) (*Remittance, error) {
	var rem Remittance
	var state string
	err := r.db.QueryRow(ctx, query, arg).Scan(
		&rem.ID, &rem.IdempotencyKey, &rem.CustomerID, &rem.BeneficiaryID,
		&rem.QuoteID, &state, &rem.StateUpdatedAt, &rem.ErrorCode, &rem.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("remessa não encontrada")
		}
		return nil, err
	}
	rem.State = State(state)
	return &rem, nil
}

func (r *postgresRepo) UpdateState(ctx context.Context, id uuid.UUID, from, to State, actor string, metadata map[string]any) error {
	metaJSON, _ := json.Marshal(metadata)

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	res, err := tx.Exec(ctx,
		`UPDATE remittance SET state = $1, state_updated_at = $2 WHERE id = $3 AND state = $4`,
		string(to), time.Now().UTC(), id, string(from),
	)
	if err != nil {
		return fmt.Errorf("falha ao actualizar estado: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("%w: remessa %s não está em estado %s", ErrInvalidTransition, id, from)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO remittance_event (id, remittance_id, from_state, to_state, actor, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(), id, string(from), string(to), actor, metaJSON,
	)
	if err != nil {
		return fmt.Errorf("falha ao registar evento: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *postgresRepo) SetQuote(ctx context.Context, id uuid.UUID, quoteID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE remittance SET quote_id = $1 WHERE id = $2`,
		quoteID, id,
	)
	return err
}

func (r *postgresRepo) SetError(ctx context.Context, id uuid.UUID, errorCode string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE remittance SET error_code = $1 WHERE id = $2`,
		errorCode, id,
	)
	return err
}

func (r *postgresRepo) RecordConnectorOperation(ctx context.Context, op *ConnectorOperation) error {
	reqJSON, _ := json.Marshal(op.RequestPayload)
	resJSON, _ := json.Marshal(op.ResponsePayload)
	_, err := r.db.Exec(ctx,
		`INSERT INTO connector_operation (id, remittance_id, connector_type, external_ref, status, request_payload, response_payload)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		op.ID, op.RemittanceID, op.ConnectorType, op.ExternalRef, op.Status, reqJSON, resJSON,
	)
	return err
}

func (r *postgresRepo) ListByCustomer(ctx context.Context, customerID uuid.UUID, limit, offset int) ([]*Remittance, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, idempotency_key, customer_id, beneficiary_id, quote_id, state, state_updated_at, COALESCE(error_code,''), created_at
		 FROM remittance WHERE customer_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		customerID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*Remittance
	for rows.Next() {
		var rem Remittance
		var state string
		if err := rows.Scan(&rem.ID, &rem.IdempotencyKey, &rem.CustomerID, &rem.BeneficiaryID,
			&rem.QuoteID, &state, &rem.StateUpdatedAt, &rem.ErrorCode, &rem.CreatedAt); err != nil {
			return nil, err
		}
		rem.State = State(state)
		results = append(results, &rem)
	}
	return results, nil
}

// List devolve remessas paginadas, opcionalmente filtradas por estado.
// Devolve também o total para paginação.
func (r *postgresRepo) List(ctx context.Context, stateFilter string, limit, offset int) ([]*Remittance, int, error) {
	where := ""
	args := []any{limit, offset}
	if stateFilter != "" {
		where = "WHERE state = $3"
		args = append(args, stateFilter)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, idempotency_key, customer_id, beneficiary_id, quote_id, state, state_updated_at, COALESCE(error_code,''), created_at
		 FROM remittance `+where+`
		 ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*Remittance
	for rows.Next() {
		var rem Remittance
		var state string
		if err := rows.Scan(&rem.ID, &rem.IdempotencyKey, &rem.CustomerID, &rem.BeneficiaryID,
			&rem.QuoteID, &state, &rem.StateUpdatedAt, &rem.ErrorCode, &rem.CreatedAt); err != nil {
			return nil, 0, err
		}
		rem.State = State(state)
		results = append(results, &rem)
	}

	var total int
	countQuery := `SELECT COUNT(*) FROM remittance`
	if stateFilter != "" {
		err = r.db.QueryRow(ctx, countQuery+" WHERE state = $1", stateFilter).Scan(&total)
	} else {
		err = r.db.QueryRow(ctx, countQuery).Scan(&total)
	}
	if err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

// ListEvents devolve o histórico de transições de uma remessa (auditoria).
func (r *postgresRepo) ListEvents(ctx context.Context, remittanceID uuid.UUID) ([]*Event, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, remittance_id, from_state, to_state, actor, COALESCE(metadata, '{}'), created_at
		 FROM remittance_event WHERE remittance_id = $1 ORDER BY created_at`,
		remittanceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		e := &Event{}
		var from, to string
		var meta []byte
		if err := rows.Scan(&e.ID, &e.RemittanceID, &from, &to, &e.Actor, &meta, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.FromState = State(from)
		e.ToState = State(to)
		_ = json.Unmarshal(meta, &e.Metadata)
		events = append(events, e)
	}
	return events, nil
}

// SaveQuote persiste a cotação obtida do FX connector.
func SaveQuote(ctx context.Context, db *pgxpool.Pool, q connectors.Quote) error {
	_, err := db.Exec(ctx,
		`INSERT INTO quote (id, from_currency, to_currency, rate, fee_minor, fee_currency, amount_in_minor, amount_out_minor, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 ON CONFLICT (id) DO NOTHING`,
		q.ID, q.FromCurrency, q.ToCurrency, q.Rate, q.FeeMinor, q.FeeCurrency,
		q.AmountInMinor, q.AmountOutMinor, q.ExpiresAt,
	)
	return err
}

// GetQuoteByID lê uma cotação da BD.
func GetQuoteByID(ctx context.Context, db *pgxpool.Pool, id uuid.UUID) (*connectors.Quote, error) {
	var q connectors.Quote
	err := db.QueryRow(ctx,
		`SELECT id, from_currency, to_currency, rate::text, fee_minor, fee_currency, amount_in_minor, amount_out_minor, expires_at
		 FROM quote WHERE id = $1`, id,
	).Scan(&q.ID, &q.FromCurrency, &q.ToCurrency, &q.Rate, &q.FeeMinor, &q.FeeCurrency,
		&q.AmountInMinor, &q.AmountOutMinor, &q.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &q, nil
}
