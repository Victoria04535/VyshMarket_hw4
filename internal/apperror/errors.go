package apperror

import "errors"

var (
	ErrInvalidAmount      = errors.New("amount must be positive")
	ErrInvalidDescription = errors.New("description must be valid UTF-8 and contain no NUL characters")
	ErrInvalidEvent       = errors.New("invalid payment event")
	ErrNotFound           = errors.New("resource not found")
	ErrAccountExists      = errors.New("account already exists")
	ErrBalanceLimit       = errors.New("balance limit exceeded")
)
