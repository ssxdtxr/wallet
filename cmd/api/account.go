package main

import "sync"

type Account struct {
	mu      sync.Mutex
	ID      int
	Owner   string
	Balance int64
}

func (a *Account) Withdraw(amount int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if amount <= 0 {
		return ErrInvalidAmount
	}

	if amount > a.Balance {
		return ErrInsufficientFunds
	}

	a.Balance -= amount

	return nil
}

func (a *Account) Deposit(amount int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if amount <= 0 {
		return ErrInvalidAmount
	}

	a.Balance += amount

	return nil
}

func (a *Account) GetBalance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.Balance
}
