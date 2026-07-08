package wallet

import "errors"

// Typed wallet errors, mapped from upstream statuses in sdk.go.
var (
	ErrInsufficientBalance = errors.New("wallet: insufficient balance")
	ErrWalletNotFound      = errors.New("wallet: wallet not found")
)
