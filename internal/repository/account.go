// Package repository Доступ к данным в бд. Выполнение SQL запросов и превращение в структуру стррок таблиц.
package repository

import (
	"context"
	"errors"
	"wallet/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

func (a *AccountRepository) Get(ctx context.Context, id int) (*domain.Account, error) {
	account := &domain.Account{}

	err := a.pool.QueryRow(ctx, "SELECT id, owner, balance FROM accounts WHERE id = $1", id).
		Scan(&account.ID, &account.Owner, &account.Balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	}

	if err != nil {
		return nil, err
	}

	return account, nil
}

func (a *AccountRepository) Transfer(ctx context.Context, fromID, toID int, amount int64) error {
	if amount <= 0 {
		return domain.ErrInvalidAmount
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
		return domain.ErrInsufficientFunds
	}

	tag, err = tx.Exec(ctx,
		"UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrAccountNotFound
	}

	return tx.Commit(ctx)

}
