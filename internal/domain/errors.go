package domain

import "errors"

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrUserNotFound        = errors.New("user not found")
	ErrDuplicateTransaction = errors.New("duplicate transaction")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrMissingIdempotency  = errors.New("idempotency key required")
)
