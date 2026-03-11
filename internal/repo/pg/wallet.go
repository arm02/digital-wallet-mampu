package pg

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adrianfintech/digital-wallet/internal/domain"
)

type WalletRepo struct {
	pool *pgxpool.Pool
}

func NewWalletRepo(pool *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{pool: pool}
}

func (r *WalletRepo) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error) {
	var w domain.Wallet
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, balance, created_at, updated_at FROM wallets WHERE user_id = $1`, userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrWalletNotFound
	}
	return &w, err
}

func (r *WalletRepo) GetForUpdate(ctx context.Context, tx domain.Tx, userID uuid.UUID) (*domain.Wallet, error) {
	pgTx := tx.(pgx.Tx)

	var w domain.Wallet
	err := pgTx.QueryRow(ctx,
		`SELECT id, user_id, balance, created_at, updated_at FROM wallets WHERE user_id = $1 FOR UPDATE`, userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrWalletNotFound
	}
	return &w, err
}

func (r *WalletRepo) UpdateBalance(ctx context.Context, tx domain.Tx, walletID uuid.UUID, balance int64) error {
	pgTx := tx.(pgx.Tx)
	_, err := pgTx.Exec(ctx,
		`UPDATE wallets SET balance = $1, updated_at = $2 WHERE id = $3`,
		balance, time.Now().UTC(), walletID,
	)
	return err
}
