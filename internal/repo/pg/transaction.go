package pg

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/adrianfintech/digital-wallet/internal/domain"
)

type TxRepo struct {
	pool *pgxpool.Pool
}

func NewTxRepo(pool *pgxpool.Pool) *TxRepo {
	return &TxRepo{pool: pool}
}

func (r *TxRepo) Create(ctx context.Context, tx domain.Tx, t *domain.Transaction) error {
	pgTx := tx.(pgx.Tx)
	_, err := pgTx.Exec(ctx,
		`INSERT INTO transactions (id, user_id, amount, type, status, idempotency_key, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.ID, t.UserID, t.Amount, t.Type, t.Status, t.IdempotencyKey, t.CreatedAt,
	)
	return err
}

func (r *TxRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	var t domain.Transaction
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, amount, type, status, idempotency_key, created_at
		 FROM transactions WHERE idempotency_key = $1`, key,
	).Scan(&t.ID, &t.UserID, &t.Amount, &t.Type, &t.Status, &t.IdempotencyKey, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &t, err
}
