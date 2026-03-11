package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserRepo interface {
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
}

type WalletRepo interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	GetForUpdate(ctx context.Context, tx Tx, userID uuid.UUID) (*Wallet, error)
	UpdateBalance(ctx context.Context, tx Tx, walletID uuid.UUID, balance int64) error
}

type TxRepo interface {
	Create(ctx context.Context, tx Tx, t *Transaction) error
	GetByIdempotencyKey(ctx context.Context, key string) (*Transaction, error)
}

type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error
	Del(ctx context.Context, key string) error
}

type Tx interface{}

type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

type WithdrawResult struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	Balance       int64     `json:"balance"`
}

type BalanceResult struct {
	UserID  uuid.UUID `json:"user_id"`
	Balance int64     `json:"balance"`
}
