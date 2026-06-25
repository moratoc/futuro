-- +goose Up
-- +goose StatementBegin

CREATE TYPE kyc_status AS ENUM ('pending', 'approved', 'rejected', 'review');
CREATE TYPE document_type AS ENUM ('passport', 'national_id', 'residence_permit');
CREATE TYPE lookup_key_type AS ENUM ('phone', 'iban', 'account_number');

CREATE TABLE customer (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name        TEXT NOT NULL,
    email            TEXT UNIQUE,
    phone            TEXT,
    date_of_birth    DATE NOT NULL,
    nationality      CHAR(2) NOT NULL,
    kyc_status       kyc_status NOT NULL DEFAULT 'pending',
    kyc_verified_at  TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE kyc_document (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id     UUID NOT NULL REFERENCES customer(id),
    document_type   document_type NOT NULL,
    document_number TEXT NOT NULL,
    document_expiry DATE NOT NULL,
    address_line    TEXT NOT NULL,
    postal_code     TEXT NOT NULL,
    city            TEXT NOT NULL,
    country         CHAR(2) NOT NULL,
    selfie_ref      TEXT,
    submitted_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Conta de carteira do remetente (passivo: o que se deve ao cliente)
-- Criada dinamicamente quando o cliente é aprovado KYC.
-- A conta segue a convenção: liability:wallet:customer:{customer_id}

CREATE TABLE beneficiary (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id         UUID NOT NULL REFERENCES customer(id),
    name                TEXT NOT NULL,
    lookup_key_type     lookup_key_type NOT NULL,
    lookup_key          TEXT NOT NULL,
    sponsor_account_id  TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (customer_id, lookup_key_type, lookup_key)
);

CREATE INDEX idx_beneficiary_customer ON beneficiary(customer_id);
CREATE INDEX idx_kyc_document_customer ON kyc_document(customer_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS beneficiary;
DROP TABLE IF EXISTS kyc_document;
DROP TABLE IF EXISTS customer;
DROP TYPE IF EXISTS lookup_key_type;
DROP TYPE IF EXISTS document_type;
DROP TYPE IF EXISTS kyc_status;
-- +goose StatementEnd
