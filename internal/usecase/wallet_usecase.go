package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/adrianfintech/digital-wallet/internal/domain"
)

const (
	balanceCacheKey   = "wallet:balance:%s"
	balanceTTL        = 5 * time.Minute
	idempotencyCacheKey = "idempotency:%s"
	idempotencyTTL      = 24 * time.Hour
)

type WalletUsecase struct {
	wallets domain.WalletRepo
	txns    domain.TxRepo
	cache   domain.Cache
	txm     domain.TxManager
	log     zerolog.Logger
}

func NewWalletUsecase(
	wallets domain.WalletRepo,
	txns domain.TxRepo,
	cache domain.Cache,
	txm domain.TxManager,
	log zerolog.Logger,
) *WalletUsecase {
	return &WalletUsecase{wallets: wallets, txns: txns, cache: cache, txm: txm, log: log}
}

func (uc *WalletUsecase) Withdraw(ctx context.Context, userID uuid.UUID, amount int64, idempKey string) (*domain.WithdrawResult, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}
	if idempKey == "" {
		return nil, domain.ErrMissingIdempotency
	}

	// check idempotency in redis
	ckey := fmt.Sprintf(idempotencyCacheKey, idempKey)
	if cached, _ := uc.cache.Get(ctx, ckey); cached != "" {
		var res domain.WithdrawResult
		if json.Unmarshal([]byte(cached), &res) == nil {
			return &res, nil
		}
	}

	// check idempotency in db
	existing, err := uc.txns.GetByIdempotencyKey(ctx, idempKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		w, err := uc.wallets.GetByUserID(ctx, userID)
		if err != nil {
			return nil, err
		}
		res := &domain.WithdrawResult{TransactionID: existing.ID, Balance: w.Balance}
		_ = uc.cache.Set(ctx, ckey, res, idempotencyTTL)
		return res, domain.ErrDuplicateTransaction
	}

	var result *domain.WithdrawResult

	err = uc.txm.WithTx(ctx, func(ctx context.Context, tx domain.Tx) error {
		// lock wallet row
		w, err := uc.wallets.GetForUpdate(ctx, tx, userID)
		if err != nil {
			return err
		}

		// prevent overdraft
		if w.Balance < amount {
			return domain.ErrInsufficientBalance
		}

		newBalance := w.Balance - amount

		txn := &domain.Transaction{
			ID:             uuid.New(),
			UserID:         userID,
			Amount:         amount,
			Type:           domain.TxTypeWithdraw,
			Status:         domain.TxStatusCompleted,
			IdempotencyKey: idempKey,
			CreatedAt:      time.Now().UTC(),
		}

		if err := uc.txns.Create(ctx, tx, txn); err != nil {
			return err
		}
		if err := uc.wallets.UpdateBalance(ctx, tx, w.ID, newBalance); err != nil {
			return err
		}

		result = &domain.WithdrawResult{TransactionID: txn.ID, Balance: newBalance}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// invalidate cache async
	go func() {
		bg := context.Background()
		_ = uc.cache.Set(bg, ckey, result, idempotencyTTL)
		_ = uc.cache.Del(bg, fmt.Sprintf(balanceCacheKey, userID))
	}()

	uc.log.Info().
		Str("tx_id", result.TransactionID.String()).
		Str("user_id", userID.String()).
		Int64("amount", amount).
		Msg("withdraw ok")

	return result, nil
}

func (uc *WalletUsecase) GetBalance(ctx context.Context, userID uuid.UUID) (*domain.BalanceResult, error) {
	ckey := fmt.Sprintf(balanceCacheKey, userID)

	if cached, _ := uc.cache.Get(ctx, ckey); cached != "" {
		var res domain.BalanceResult
		if json.Unmarshal([]byte(cached), &res) == nil {
			return &res, nil
		}
	}

	w, err := uc.wallets.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := &domain.BalanceResult{UserID: userID, Balance: w.Balance}
	_ = uc.cache.Set(ctx, ckey, res, balanceTTL)

	return res, nil
}
