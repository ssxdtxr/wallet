package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestWithdrawConcurrent(t *testing.T) {
	wg := sync.WaitGroup{}
	acc := Account{ID: 1, Owner: "Egor", Balance: 100}
	errs := make([]error, 2)

	for i := range 2 {
		wg.Go(func() {
			if err := acc.Withdraw(100); err != nil {
				errs[i] = err
			}
		})
	}

	wg.Wait()

	countFunds := 0

	for _, v := range errs {
		if errors.Is(v, ErrInsufficientFunds) {
			countFunds += 1
		}
	}

	if countFunds != 1 {
		t.Errorf("refused = %d, want 1", countFunds)
	}

	if acc.Balance != 0 {
		t.Errorf("balance = %d, want 0", acc.Balance)
	}
}

func TestTransferConcurrent(t *testing.T) {
	var wg sync.WaitGroup

	from := Account{ID: 1, Owner: "Egor", Balance: 10_000}
	to := Account{ID: 2, Owner: "Liza", Balance: 0}

	for range 10_000 {
		wg.Go(func() {
			if err := transfer(&from, &to, 1); err != nil {
				fmt.Println(err)
			}
		})
	}

	wg.Wait()

	if from.Balance != 0 || to.Balance != 10_000 {
		t.Errorf("Balance not equal to 10_000, it is %d, from = %d", to.Balance, from.Balance)
	}

}

func TestTransfer(t *testing.T) {
	tests := []struct {
		from, to         *Account
		amount           int64
		wantFrom, wantTo int64
		wantErr          error
	}{
		{&Account{ID: 1, Owner: "Egor", Balance: 100},
			&Account{ID: 2, Owner: "Liza", Balance: 50}, 30, 70, 80, nil},
		{&Account{ID: 1, Owner: "Egor", Balance: 50},
			&Account{ID: 2, Owner: "Liza", Balance: 100}, 300, 50, 100, ErrInsufficientFunds},
		{&Account{ID: 1, Owner: "Egor", Balance: 100},
			&Account{ID: 2, Owner: "Liza", Balance: 50}, -10, 100, 50, ErrInvalidAmount},
	}

	for _, tt := range tests {
		if err := transfer(tt.from, tt.to, tt.amount); !errors.Is(err, tt.wantErr) {
			t.Errorf("transfer() error = %v, wantErr %v", err, tt.wantErr)
		}

		if tt.from.Balance != tt.wantFrom {
			t.Errorf("from = %d, want %d", tt.from.Balance, tt.wantFrom)
		}
		if tt.to.Balance != tt.wantTo {
			t.Errorf("to = %d, want %d", tt.to.Balance, tt.wantTo)
		}
	}
}
