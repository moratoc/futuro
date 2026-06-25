-- +goose Up
-- +goose StatementBegin

CREATE TYPE remittance_state AS ENUM (
    'initiated',
    'quoted',
    'collected',
    'compliance_check',
    'paid',
    'reconciled',
    'failed',
    'compensated'
);

CREATE TYPE connector_type AS ENUM ('collection', 'payout', 'fx', 'kyc', 'aml');
CREATE TYPE connector_status AS ENUM ('pending', 'success', 'failed');

CREATE TABLE quote (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_currency    CHAR(3) NOT NULL,
    to_currency      CHAR(3) NOT NULL,
    rate             NUMERIC(20, 8) NOT NULL,
    fee_minor        BIGINT NOT NULL,
    fee_currency     CHAR(3) NOT NULL,
    amount_in_minor  BIGINT NOT NULL,
    amount_out_minor BIGINT NOT NULL,
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE remittance (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key   TEXT NOT NULL UNIQUE,
    customer_id       UUID NOT NULL REFERENCES customer(id),
    beneficiary_id    UUID NOT NULL REFERENCES beneficiary(id),
    quote_id          UUID REFERENCES quote(id),
    state             remittance_state NOT NULL DEFAULT 'initiated',
    state_updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    error_code        TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE remittance_event (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    remittance_id UUID NOT NULL REFERENCES remittance(id),
    from_state    TEXT NOT NULL,
    to_state      TEXT NOT NULL,
    actor         TEXT NOT NULL DEFAULT 'saga',
    metadata      JSONB,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE connector_operation (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    remittance_id     UUID NOT NULL REFERENCES remittance(id),
    connector_type    connector_type NOT NULL,
    external_ref      TEXT,
    status            connector_status NOT NULL DEFAULT 'pending',
    request_payload   JSONB,
    response_payload  JSONB,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_remittance_customer ON remittance(customer_id);
CREATE INDEX idx_remittance_state ON remittance(state);
CREATE INDEX idx_remittance_event_remittance ON remittance_event(remittance_id);
CREATE INDEX idx_connector_op_remittance ON connector_operation(remittance_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS connector_operation;
DROP TABLE IF EXISTS remittance_event;
DROP TABLE IF EXISTS remittance;
DROP TABLE IF EXISTS quote;
DROP TYPE IF EXISTS connector_status;
DROP TYPE IF EXISTS connector_type;
DROP TYPE IF EXISTS remittance_state;
-- +goose StatementEnd
