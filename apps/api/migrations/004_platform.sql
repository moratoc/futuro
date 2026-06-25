-- +goose Up
-- +goose StatementBegin

CREATE TABLE idempotency_record (
    key         TEXT PRIMARY KEY,
    scope       TEXT NOT NULL,
    response    JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ
);

CREATE INDEX idx_idempotency_expires ON idempotency_record(expires_at)
    WHERE expires_at IS NOT NULL;

CREATE TABLE outbox_event (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id  UUID NOT NULL,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    published_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbox_unpublished ON outbox_event(created_at)
    WHERE published_at IS NULL;

CREATE TABLE limit_policy (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scope         TEXT NOT NULL,
    currency      CHAR(3) NOT NULL,
    amount_minor  BIGINT NOT NULL,
    applies_to    TEXT NOT NULL DEFAULT 'all',
    active_from   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    active_until  TIMESTAMPTZ
);

-- Seed de limites iniciais (EUR em cêntimos)
INSERT INTO limit_policy (scope, currency, amount_minor, applies_to) VALUES
    ('per_remittance', 'EUR', 200000,  'all'),  -- 2 000,00 EUR
    ('per_day',        'EUR', 500000,  'all'),  -- 5 000,00 EUR
    ('per_month',      'EUR', 2000000, 'all');  -- 20 000,00 EUR

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS limit_policy;
DROP TABLE IF EXISTS outbox_event;
DROP TABLE IF EXISTS idempotency_record;
-- +goose StatementEnd
