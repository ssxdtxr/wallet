package main

import (
	"errors"
	"testing"
)

func TestTransfer(t *testing.T) {
	tests := []struct {
		from, to         int64
		amount           int64
		wantFrom, wantTo int64
		wantErr          error
	}{
		{100, 50, 30, 70, 80, nil},
		{50, 100, 300, 50, 100, ErrInsufficientFunds},
		{100, 50, -10, 100, 50, ErrInvalidAmount},
	}

	for _, tt := range tests {
		from, to, err := transfer(tt.from, tt.to, tt.amount)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("transfer() error = %v, wantErr %v", err, tt.wantErr)
		}
		if from != tt.wantFrom {
			t.Errorf("from = %d, want %d", from, tt.wantFrom)
		}
		if to != tt.wantTo {
			t.Errorf("to = %d, want %d", to, tt.wantTo)
		}
	}
}
