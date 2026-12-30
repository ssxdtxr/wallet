// Package service Бизнес логика. Не знает про SQL и HTTP
package service

import (
	"context"
	"wallet/internal/domain"
	"wallet/internal/repository"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (a *AccountService) Transfer(ctx context.Context, fromID, toID int, amount int64) error {
	if amount <= 0 {
		return domain.ErrInvalidAmount
	}

	return a.repo.Transfer(ctx, fromID, toID, amount)
}

func (a *AccountService) Get(ctx context.Context, id int) (*domain.Account, error) {
	return a.repo.Get(ctx, id)
}
