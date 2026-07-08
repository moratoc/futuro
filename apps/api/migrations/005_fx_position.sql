-- +goose Up
-- +goose StatementBegin

-- Contas de posição cambial: cada perna da conversão EUR→AOA passa pela
-- posição da sua própria moeda. Elimina a mistura de moedas numa só conta
-- (antes expense:payout:aoa recebia lançamentos EUR e AOA).
--
-- No pagamento:
--   EUR: débito transit / crédito fx:position:eur   (entregámos EUR à posição)
--   AOA: débito fx:position:aoa / crédito float:sponsor (a posição entrega AOA)
--
-- O par (saldo fx:position:eur, saldo fx:position:aoa) é a exposição cambial
-- da operação — reconciliável com a taxa registada em cada quote.

INSERT INTO account (code, type, currency, description) VALUES
    ('fx:position:eur', 'equity', 'EUR', 'Posição cambial EUR (perna de origem)'),
    ('fx:position:aoa', 'equity', 'AOA', 'Posição cambial AOA (perna de destino)')
ON CONFLICT (code) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Não remove as contas se tiverem lançamentos (o ledger é imutável);
-- apenas as remove se estiverem vazias.
DELETE FROM account a
WHERE a.code IN ('fx:position:eur', 'fx:position:aoa')
  AND NOT EXISTS (SELECT 1 FROM entry e WHERE e.account_id = a.id);
-- +goose StatementEnd
