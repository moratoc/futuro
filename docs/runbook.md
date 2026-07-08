# FUTURO — Runbook de Operações

Procedimentos para operar a plataforma. Público: equipa de operações/on-call.

## Princípios

1. **O ledger nunca se edita.** Qualquer correcção é um lançamento novo
   (inverso). Se parecer necessário um UPDATE em `entry` ou
   `ledger_transaction`, o procedimento está errado — pára e escala.
2. **Toda a acção manual fica no trilho de auditoria** — usar sempre os
   endpoints (que registam `remittance_event`), nunca SQL directo ao estado.

## Diagnóstico rápido

```bash
# Saúde geral
curl -s $API/health

# Ledger íntegro? (healthy=true, violations=[])
curl -s $API/v1/admin/reconciliation -H "X-Api-Key: $KEY" | jq '{healthy, violations}'

# Histórico de uma remessa
curl -s $API/v1/admin/remittances/{id}/events -H "X-Api-Key: $KEY" | jq .

# Remessas presas por estado
curl -s "$API/v1/remittances?state=collected" -H "X-Api-Key: $KEY" | jq '.total'
```

## Cenário: remessa presa

**Sintoma:** remessa parada em `quoted`/`collected`/`compliance_check` há mais
tempo do que o normal (minutos, não horas).

1. Consultar o trilho: `GET /v1/admin/remittances/{id}/events` — a última
   transição diz onde parou e o `metadata` traz o erro.
2. Consultar `connector_operation` da remessa (via BD read-only) para ver a
   resposta do parceiro.
3. Se o parceiro estava em baixo (circuit breaker aberto nos logs:
   `circuit breaker aberto: payout`), **reenviar o passo** — todos os passos
   são idempotentes, o reenvio não duplica lançamentos:
   `POST /v1/remittances/{id}/collect` (ou `/compliance`, `/pay`).
4. Se o erro é permanente (ex: conta do beneficiário inválida), forçar o
   caminho de compensação (abaixo).

## Cenário: forçar compensação

**Quando:** remessa em `failed` com fundos recolhidos que têm de voltar
ao remetente.

```bash
curl -X POST $API/v1/remittances/{id}/compensate -H "X-Api-Key: $KEY"
```

- Só funciona a partir de `failed` (a máquina de estados rejeita o resto).
- Cria os lançamentos inversos e termina em `compensated`.
- Confirmar depois: reconciliação `healthy=true` e o saldo da carteira do
  cliente reposto (`GET /v1/admin/reconciliation`).

## Cenário: violação de invariante na reconciliação

**Sintoma:** `healthy=false` com entradas em `violations`.

Isto **não deve acontecer** — o `ledger.Post` valida a soma-zero antes de
escrever. Se acontecer:
1. Congelar operações (parar de aceitar remessas novas — retirar a API key
   dos parceiros ou escalar o rate limit para 0).
2. Identificar a `ledger_transaction` na violação e o processo que a criou
   (`description` + `remittance_id` + logs à hora do `created_at`).
3. Corrigir com lançamento inverso manual **por code review**, nunca a quente.
4. Post-mortem obrigatório: uma violação significa um bug no código do ledger.

## Cenário: circuit breaker aberto

**Sintoma:** erros `circuit breaker aberto: <conector>` nos logs; remessas
a falhar no mesmo passo.

- O breaker abre após 5 falhas consecutivas e testa de novo a cada 30 s
  (half-open). Recupera sozinho quando o parceiro voltar.
- Se persistir > 15 min: contactar o parceiro; as remessas afectadas ficam
  em `quoted`/`collected` e retomam-se com reenvio do passo (idempotente).

## Segredos

- **Nunca** no código nem no git — validado: o repositório é público.
- CI/deploy: GitHub Secrets (`Settings → Secrets and variables → Actions`).
- Runtime local: `.env` (gitignored). Produção: decidir cofre quando a
  plataforma de runtime for escolhida (pendente — ver Marco 5).
- Rotação da API key: gerar nova, distribuir ao parceiro, trocar `API_KEY`
  no ambiente, reiniciar. Janela de sobreposição não suportada no MVP
  (uma chave de cada vez) — coordenar com o parceiro.

## Deploy e rollback

- Cada push a `main` publica `ghcr.io/moratoc/futuro/api:main`.
- Tags `v*` publicam a versão semver — usar estas em produção.
- **Rollback** = voltar à imagem da tag anterior (ex: `api:0.1.0`).
  As migrations são retro-compatíveis dentro de uma minor; migrations
  destrutivas exigem revisão explícita (regra do CLAUDE.md).

## Contas do ledger (referência)

| Conta | Moeda | Papel |
|---|---|---|
| `liability:wallet:customer:{id}` | EUR | Carteira do remetente (passivo) |
| `asset:transit:eur` | EUR | Clearing entre recolha e pagamento |
| `fx:position:eur` / `fx:position:aoa` | EUR/AOA | Pernas da conversão cambial |
| `liability:float:sponsor:aoa` | AOA | Devido ao patrocinador KWiK |
| `revenue:fee:eur` | EUR | Taxa FUTURO |
| `expense:payout:aoa` | AOA | **Obsoleta** desde a migration 005 (mantida por histórico) |
