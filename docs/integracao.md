# FUTURO — Guia de Integração (Sandbox)

API REST de orquestração de remessas Portugal → Angola.
Ambiente sandbox com parceiros mock — nenhum dinheiro real se move.

## Autenticação

Todos os endpoints `/v1/*` exigem o header `X-Api-Key`. Pedidos sem chave
válida recebem `401`. Limite de 300 pedidos/minuto por IP (`429` + `Retry-After`).

## Idempotência

`POST /v1/remittances` exige o header `Idempotency-Key` (string única por
operação, ex: UUID). Reenviar a mesma chave devolve a remessa original com
`200` — nunca cria duplicado. Recomendado: gerar a chave antes do primeiro
envio e reutilizá-la em qualquer retry.

## Fluxo de uma remessa

```
POST /v1/customers                       → cliente + KYC + carteira
POST /v1/customers/{id}/beneficiaries    → beneficiário (phone | iban)
POST /v1/remittances                     → estado: quoted (cotação embutida)
POST /v1/remittances/{id}/collect        → estado: collected (fundos recolhidos)
POST /v1/remittances/{id}/compliance     → estado: compliance_check (AML)
POST /v1/remittances/{id}/pay            → estado: paid (beneficiário creditado)
GET  /v1/remittances/{id}                → consultar estado + cotação
```

Falha em qualquer passo → estado `failed`; `POST /{id}/compensate` reverte
os lançamentos e termina em `compensated`.

## Estados

| Estado | Significado |
|---|---|
| `initiated` | Criada, sem cotação |
| `quoted` | Cotação FX válida associada |
| `collected` | Fundos debitados da carteira do remetente |
| `compliance_check` | Screening AML/Travel Rule em curso |
| `paid` | Beneficiário creditado via KWiK (mock) |
| `reconciled` | Confirmada contra extracto do parceiro |
| `failed` | Erro não recuperável (ver `error_code`) |
| `compensated` | Lançamentos revertidos, fundos devolvidos |

## Valores e moedas

Todos os montantes são **inteiros em unidades menores** (`amount_minor`):
`100000` = 1 000,00 EUR. Moeda de origem: `EUR`; entrega em `AOA`.
A cotação inclui `rate` (string decimal), `fee_minor` e `amount_out_minor`.

## Webhooks

Configura `WEBHOOK_ENDPOINT` para receber eventos de estado
(`remittance.quoted`, `remittance.paid`, `remittance.compensated`).
Cada entrega inclui `X-Futuro-Signature: sha256=<hmac>` — HMAC-SHA256 do corpo
com o segredo partilhado (`WEBHOOK_SECRET`). Valida em tempo constante.
Entregas falhadas são retentadas pelo worker (intervalo 5 s).

## Limites (sandbox)

| Âmbito | Limite |
|---|---|
| Por remessa | 2 000,00 EUR |
| Por dia (por cliente) | 5 000,00 EUR |
| Por mês (por cliente) | 20 000,00 EUR |

Excedido → `422` com detalhe.

## Cenários de teste no sandbox

- **AML rejection**: usar `sender_name` ou `receiver_name` = `TERROR FINANCING CORP`
  no passo de compliance → remessa `failed`, elegível para compensação.
- **Dados seed**: `go run ./tools/seed` cria 2 clientes e 3 remessas
  (paga, cotada, compensada).

## Administração

- `GET /v1/admin/reconciliation` — posição por conta + violações de invariante
- `GET /v1/admin/remittances/{id}/events` — trilho de auditoria das transições

## OpenAPI

Especificação completa: `GET /openapi.yaml` ou
[apps/api/internal/api/openapi.yaml](../apps/api/internal/api/openapi.yaml).
