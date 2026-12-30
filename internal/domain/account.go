// Package domain Доменные сущности и ошибки. Общие для всех слоев
package domain

import (
	"errors"
)

var (
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotFound   = errors.New("account not found")
)

type Account struct {
	ID      int
	Owner   string
	Balance int64
}
