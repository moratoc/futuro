package ledger

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrAccountNotFound      = errors.New("conta não encontrada")
	ErrImbalancedTransaction = errors.New("transacção desequilibrada: soma dos lançamentos ≠ 0")
	ErrDuplicateIdempotencyKey = errors.New("chave de idempotência já existe")
)

type AccountType string

const (
	AccountTypeAsset     AccountType = "asset"
	AccountTypeLiability AccountType = "liability"
	AccountTypeEquity    AccountType = "equity"
	AccountTypeRevenue   AccountType = "revenue"
	AccountTypeExpense   AccountType = "expense"
)

type Direction string

const (
	DirectionDebit  Direction = "debit"
	DirectionCredit Direction = "credit"
)

type Account struct {
	ID          uuid.UUID
	Code        string
	Type        AccountType
	Currency    string
	Description string
	CreatedAt   time.Time
}

type Entry struct {
	ID                   uuid.UUID
	LedgerTransactionID  uuid.UUID
	AccountID            uuid.UUID
	Direction            Direction
	AmountMinor          int64
	Currency             string
	CreatedAt            time.Time
}

type Transaction struct {
	ID             uuid.UUID
	IdempotencyKey string
	RemittanceID   *uuid.UUID
	Description    string
	Entries        []Entry
	CreatedAt      time.Time
}

// EntryInput é o input para criar um lançamento numa transacção.
type EntryInput struct {
	AccountCode string
	Direction   Direction
	AmountMinor int64
	Currency    string
}

// Service é a interface pública do módulo ledger.
// Outros módulos falam APENAS com esta interface.
type Service interface {
	// Post cria uma transacção de dupla entrada de forma atómica e idempotente.
	// Se idempotencyKey já existir, devolve a transacção original sem criar nova.
	Post(ctx context.Context, idempotencyKey string, description string, remittanceID *uuid.UUID, entries []EntryInput) (*Transaction, error)

	// GetAccount devolve uma conta pelo seu código único.
	GetAccount(ctx context.Context, code string) (*Account, error)

	// CreateAccount cria uma conta nova (usado para carteiras de clientes).
	CreateAccount(ctx context.Context, code string, accountType AccountType, currency string, description string) (*Account, error)

	// Balance calcula o saldo de uma conta como soma dos lançamentos.
	// Não armazena saldo — deriva sempre do ledger (única fonte de verdade).
	Balance(ctx context.Context, accountCode string) (int64, error)

	// VerifyInvariants verifica que todas as transacções têm soma zero por moeda.
	// Usado em testes; pode ser chamado por um job de reconciliação interna.
	VerifyInvariants(ctx context.Context) error
}
