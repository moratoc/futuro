# FUTURO — CLAUDE.md

Contexto persistente do repositório da plataforma FUTURO. Lê este ficheiro antes
de planear ou escrever código. Responde sempre em português (europeu/angolano).

## Produto
FUTURO é uma infra-estrutura de remessas da diáspora para Angola. Funciona como
um rail de payout: recolhe na origem (corredor inicial Portugal→Angola) e entrega
em segundos via KWiK/EMIS a qualquer banco ou carteira, incluindo o beneficiário
não-bancarizado. Mobile-first (app + USSD).

## Restrições fixas (negócio e regulação)
- Origem: a FUTURO opera como **agente** de um principal BaaS licenciado na UE.
  Recolha, FX e safeguarding são do principal. Sem licença nem float próprios no MVP.
- Angola: entrega via **patrocinador** (PSP/EMI) participante KWiK, que faz o
  câmbio EUR→Kz e emite contas de moeda electrónica Tipo I (Aviso 04/2025).
- A FUTURO **orquestra**; não custodia dinheiro próprio no MVP.

## Arquitectura (camadas)
- Canais: app, USSD, web
- Orquestração & API: fluxos, webhooks, idempotência
- Núcleo: KYC/AML · ledger de dupla entrada & carteiras · FX/tesouraria
- Conectores: recolha (→ principal) e pagamento (→ KWiK via patrocinador)

MVP = **monólito modular** com fronteiras de módulo limpas (separável em serviços
mais tarde). Cada módulo expõe uma interface; nunca acoplar ao interior de outro.

## Inegociáveis de engenharia
1. **O ledger de dupla entrada é a única fonte de verdade do dinheiro.** Nenhum
   saldo vive fora do ledger. Toda a movimentação são lançamentos (débito/crédito)
   que somam zero por transacção e por moeda.
2. **Idempotência ponta a ponta.** Toda a operação com efeito financeiro aceita
   `Idempotency-Key`. Reenviar a mesma chave devolve o mesmo resultado e nunca
   duplica lançamentos.
3. **Saga com compensação.** Cada remessa é uma máquina de estados durável.
   Falhas compensam; nunca deixam dinheiro preso nem duplicado. Efeitos externos
   passam por um **outbox transaccional**.
4. **Isolamento de conectores.** Parceiros externos só atrás de interfaces
   (`CollectionConnector`, `PayoutConnector`, `FxConnector`). Trocar de parceiro =
   trocar um adapter. Adapters mock/sandbox por omissão no MVP.
5. **Reconciliação.** O ledger é confrontável com extractos externos; liquidação
   entre partes por netting.

## Regras de dinheiro (críticas)
- Valores são **inteiros em unidades menores** (ex.: cêntimos de EUR, kwanza menor).
  **Nunca** float/double para dinheiro.
- Todo o valor traz a sua **moeda** (ISO 4217: EUR, AOA). Não somar moedas diferentes.
- FX: taxa com precisão explícita e registada; o resultado da conversão é um
  lançamento no ledger, não um cálculo solto.
- Arredondamento definido e auditável; nunca a favor da casa sem registo.
- Tempo em UTC; timezone só na borda de apresentação.

## Stack e convenções
- Núcleo em **Go**; **Postgres** para ledger e estado. Migrations versionadas e reversíveis.
- Orquestração: máquina de estados durável in-process + **outbox**. Temporal/Kafka
  só na fase de separação — não agora.
- API **REST + webhooks**, contrato **OpenAPI**, ambiente **sandbox**.
- 12-factor; segredos em cofre (KMS/HSM), nunca no código nem no git.
- Observabilidade: **OpenTelemetry**; log de eventos **imutável** e auditável.
- Testes na stack padrão de Go; cobertura obrigatória nas invariantes do ledger
  e na idempotência.

### Estrutura sugerida
```
/cmd            # entrypoints (api, worker)
/internal
  /ledger       # contas, lançamentos, invariantes
  /wallet
  /kyc
  /fx
  /remittance   # saga / máquina de estados
  /connectors   # interfaces + adapters (mock/real)
  /api          # handlers REST, OpenAPI
  /platform     # db, outbox, telemetry, config
/migrations
/test
```

## Modelo de dados (resumo) e invariantes
Entidades centrais: `account`, `ledger_transaction`, `entry`, `wallet`,
`customer`, `beneficiary`, `remittance`, `quote`, `connector_operation`.
(Ver ERD em separado.)

Invariantes que os testes têm de garantir:
- Soma dos `entry` por `ledger_transaction` = 0 (por moeda).
- `account.saldo_minor` = soma dos seus `entry` (derivável e reconciliável).
- A carteira de um cliente é uma conta de **passivo** (o que se deve ao cliente).
- Nenhuma remessa muda de estado sem o lançamento correspondente.
- `Idempotency-Key` é único por scope; reenvio não cria novos lançamentos.

## Máquina de estados da remessa
`iniciada → cotada → recolhida → em_conformidade → paga → conciliada`
mais `falhada` / `compensada`. Cada transição é durável e idempotente; cada
efeito externo passa pelo outbox.

## Glossário
- **Principal**: instituição UE licenciada de quem a FUTURO é agente (origem).
- **Patrocinador**: PSP/EMI angolano participante KWiK (entrega, FX→Kz, Tipo I).
- **KWiK / EMIS**: rail de pagamentos instantâneos interoperável de Angola.
- **Tipo I**: conta de moeda electrónica de inclusão (Aviso 04/2025).
- **Lançamento (entry)**: débito ou crédito numa conta do ledger.
- **Carteira (wallet)**: conta de passivo que representa o saldo de uma entidade.
- **Cotação (quote)**: FX + taxa, com validade.

## Definição de pronto (DoD)
- Testes verdes, incluindo invariantes do ledger e idempotência (reenvio não duplica).
- Saga com caminho de compensação testado.
- Sem segredos no código; migrations reversíveis; OpenAPI actualizado.
- Conformidade (screening AML + Travel Rule) presente como passo explícito,
  ainda que stub no MVP.

## NÃO fazer
- Não integrar APIs reais do principal ou do KWiK no MVP — só interfaces + mock/sandbox.
- Não guardar dinheiro fora do ledger; não usar float para dinheiro.
- Não saltar a `Idempotency-Key` em operações financeiras.
- Não acoplar módulos pelo interior; falar só por interfaces.
- Não fazer migrations destrutivas sem revisão explícita.
