package main

import (
	"errors"
	"testing"
)

func TestTransfer(t *testing.T) {

	tests := []struct {
		from, to         *Account
		amount           int64
		wantFrom, wantTo int64
		wantErr          error
	}{
		{&Account{1, "Egor", 100},
			&Account{2, "Liza", 50}, 30, 70, 80, nil},
		{&Account{1, "Egor", 50},
			&Account{2, "Liza", 100}, 300, 50, 100, ErrInsufficientFunds},
		{&Account{1, "Egor", 100},
			&Account{2, "Liza", 50}, -10, 100, 50, ErrInvalidAmount},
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
