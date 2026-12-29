package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAccountNotFound = errors.New("Account not found")

type AccountStore struct {
	pool *pgxpool.Pool
}

func (a *AccountStore) Get(ctx context.Context, id int) (*Account, error) {
	account := &Account{}

	err := a.pool.QueryRow(ctx, "SELECT id, owner, balance FROM accounts WHERE id = $1", id).
		Scan(&account.ID, &account.Owner, &account.Balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAccountNotFound
	}

	if err != nil {
		return nil, err
	}

	return account, nil
}

func (a *AccountStore) Transfer(ctx context.Context, fromID, toID int, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	tx, err := a.pool.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		"UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1", amount, fromID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrInsufficientFunds
	}

	tag, err = tx.Exec(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}

	return tx.Commit(ctx)

}
