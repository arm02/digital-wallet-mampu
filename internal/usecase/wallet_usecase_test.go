package usecase

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/adrianfintech/digital-wallet/internal/domain"
)

// mocks

type mockWalletRepo struct{ mock.Mock }

func (m *mockWalletRepo) GetByUserID(ctx context.Context, uid uuid.UUID) (*domain.Wallet, error) {
	a := m.Called(ctx, uid)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*domain.Wallet), a.Error(1)
}

func (m *mockWalletRepo) GetForUpdate(ctx context.Context, tx domain.Tx, uid uuid.UUID) (*domain.Wallet, error) {
	a := m.Called(ctx, tx, uid)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*domain.Wallet), a.Error(1)
}

func (m *mockWalletRepo) UpdateBalance(ctx context.Context, tx domain.Tx, wid uuid.UUID, bal int64) error {
	return m.Called(ctx, tx, wid, bal).Error(0)
}

type mockTxRepo struct{ mock.Mock }

func (m *mockTxRepo) Create(ctx context.Context, tx domain.Tx, t *domain.Transaction) error {
	return m.Called(ctx, tx, t).Error(0)
}

func (m *mockTxRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	a := m.Called(ctx, key)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*domain.Transaction), a.Error(1)
}

type mockCache struct{ mock.Mock }

func (m *mockCache) Get(ctx context.Context, key string) (string, error) {
	a := m.Called(ctx, key)
	return a.String(0), a.Error(1)
}
func (m *mockCache) Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	return m.Called(ctx, key, val, ttl).Error(0)
}
func (m *mockCache) Del(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

type mockTxManager struct{ mock.Mock }

func (m *mockTxManager) WithTx(ctx context.Context, fn func(context.Context, domain.Tx) error) error {
	if a := m.Called(ctx, fn); a.Error(0) != nil {
		return a.Error(0)
	}
	return fn(ctx, nil)
}

// tests

func TestWithdraw_OK(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()
	wid := uuid.New()

	wallets := new(mockWalletRepo)
	txns := new(mockTxRepo)
	c := new(mockCache)
	txm := new(mockTxManager)

	uc := NewWalletUsecase(wallets, txns, c, txm, zerolog.Nop())

	c.On("Get", ctx, mock.Anything).Return("", nil)
	txns.On("GetByIdempotencyKey", ctx, "key-1").Return(nil, nil)
	txm.On("WithTx", ctx, mock.Anything).Return(nil)
	wallets.On("GetForUpdate", ctx, nil, uid).Return(&domain.Wallet{ID: wid, UserID: uid, Balance: 100000}, nil)
	txns.On("Create", ctx, nil, mock.Anything).Return(nil)
	wallets.On("UpdateBalance", ctx, nil, wid, int64(90000)).Return(nil)
	c.On("Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	c.On("Del", mock.Anything, mock.Anything).Return(nil)

	res, err := uc.Withdraw(ctx, uid, 10000, "key-1")

	assert.NoError(t, err)
	assert.Equal(t, int64(90000), res.Balance)
}

func TestWithdraw_InsufficientBalance(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	wallets := new(mockWalletRepo)
	txns := new(mockTxRepo)
	c := new(mockCache)
	txm := new(mockTxManager)

	uc := NewWalletUsecase(wallets, txns, c, txm, zerolog.Nop())

	c.On("Get", ctx, mock.Anything).Return("", nil)
	txns.On("GetByIdempotencyKey", ctx, "key-2").Return(nil, nil)
	txm.On("WithTx", ctx, mock.Anything).Return(nil)
	wallets.On("GetForUpdate", ctx, nil, uid).Return(&domain.Wallet{Balance: 5000}, nil)

	res, err := uc.Withdraw(ctx, uid, 10000, "key-2")

	assert.ErrorIs(t, err, domain.ErrInsufficientBalance)
	assert.Nil(t, res)
}

func TestWithdraw_InvalidAmount(t *testing.T) {
	uc := NewWalletUsecase(nil, nil, nil, nil, zerolog.Nop())

	_, err := uc.Withdraw(context.Background(), uuid.New(), 0, "k")
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)

	_, err = uc.Withdraw(context.Background(), uuid.New(), -1, "k")
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestWithdraw_MissingIdempotencyKey(t *testing.T) {
	uc := NewWalletUsecase(nil, nil, nil, nil, zerolog.Nop())
	_, err := uc.Withdraw(context.Background(), uuid.New(), 1000, "")
	assert.ErrorIs(t, err, domain.ErrMissingIdempotency)
}

func TestWithdraw_Duplicate(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()
	txID := uuid.New()

	wallets := new(mockWalletRepo)
	txns := new(mockTxRepo)
	c := new(mockCache)
	txm := new(mockTxManager)

	uc := NewWalletUsecase(wallets, txns, c, txm, zerolog.Nop())

	c.On("Get", ctx, mock.Anything).Return("", nil)
	txns.On("GetByIdempotencyKey", ctx, "dup-key").Return(&domain.Transaction{ID: txID, UserID: uid}, nil)
	wallets.On("GetByUserID", ctx, uid).Return(&domain.Wallet{Balance: 90000}, nil)
	c.On("Set", ctx, mock.Anything, mock.Anything, mock.Anything).Return(nil)

	res, err := uc.Withdraw(ctx, uid, 10000, "dup-key")

	assert.ErrorIs(t, err, domain.ErrDuplicateTransaction)
	assert.Equal(t, txID, res.TransactionID)
}

func TestGetBalance_CacheHit(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	wallets := new(mockWalletRepo)
	c := new(mockCache)

	uc := NewWalletUsecase(wallets, nil, c, nil, zerolog.Nop())

	cached, _ := json.Marshal(domain.BalanceResult{UserID: uid, Balance: 100000})
	c.On("Get", ctx, mock.Anything).Return(string(cached), nil)

	res, err := uc.GetBalance(ctx, uid)

	assert.NoError(t, err)
	assert.Equal(t, int64(100000), res.Balance)
	wallets.AssertNotCalled(t, "GetByUserID")
}

func TestGetBalance_CacheMiss(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	wallets := new(mockWalletRepo)
	c := new(mockCache)

	uc := NewWalletUsecase(wallets, nil, c, nil, zerolog.Nop())

	c.On("Get", ctx, mock.Anything).Return("", nil)
	wallets.On("GetByUserID", ctx, uid).Return(&domain.Wallet{UserID: uid, Balance: 50000}, nil)
	c.On("Set", ctx, mock.Anything, mock.Anything, balanceTTL).Return(nil)

	res, err := uc.GetBalance(ctx, uid)

	assert.NoError(t, err)
	assert.Equal(t, int64(50000), res.Balance)
}
