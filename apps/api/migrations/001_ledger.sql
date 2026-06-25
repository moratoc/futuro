-- +goose Up
-- +goose StatementBegin

CREATE TYPE account_type AS ENUM ('asset', 'liability', 'equity', 'revenue', 'expense');
CREATE TYPE entry_direction AS ENUM ('debit', 'credit');

CREATE TABLE account (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        TEXT NOT NULL UNIQUE,
    type        account_type NOT NULL,
    currency    CHAR(3) NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ledger_transaction (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key  TEXT NOT NULL UNIQUE,
    remittance_id    UUID,
    description      TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE entry (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ledger_transaction_id   UUID NOT NULL REFERENCES ledger_transaction(id),
    account_id              UUID NOT NULL REFERENCES account(id),
    direction               entry_direction NOT NULL,
    amount_minor            BIGINT NOT NULL CHECK (amount_minor > 0),
    currency                CHAR(3) NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_entry_ledger_transaction ON entry(ledger_transaction_id);
CREATE INDEX idx_entry_account ON entry(account_id);
CREATE INDEX idx_ledger_transaction_remittance ON ledger_transaction(remittance_id);

-- Seed de contas estruturais
INSERT INTO account (code, type, currency, description) VALUES
    ('asset:nostro:eur',              'asset',     'EUR', 'Dinheiro no principal BaaS'),
    ('asset:transit:eur',             'asset',     'EUR', 'Em trânsito para patrocinador'),
    ('liability:float:sponsor:aoa',   'liability', 'AOA', 'Posição com patrocinador KWiK'),
    ('revenue:fee:eur',               'revenue',   'EUR', 'Taxa FUTURO'),
    ('expense:payout:aoa',            'expense',   'AOA', 'Valor pago ao beneficiário');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS entry;
DROP TABLE IF EXISTS ledger_transaction;
DROP TABLE IF EXISTS account;
DROP TYPE IF EXISTS entry_direction;
DROP TYPE IF EXISTS account_type;
-- +goose StatementEnd
