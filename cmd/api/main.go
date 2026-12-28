package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func main() {
	account := Account{1, "Egor", 100}

	err := account.Withdraw(30)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount):
			fmt.Println(err)
		case errors.Is(err, ErrInsufficientFunds):
			fmt.Println(err)
		default:
			fmt.Println(err)
		}
	}

	fmt.Println(account.Balance)
}

func transfer(from, to, amount int64) (int64, int64, error) {
	if amount <= 0 {
		return from, to, ErrInvalidAmount
	}
	if from < amount {
		return from, to, ErrInsufficientFunds
	}

	from -= amount
	to += amount

	return from, to, nil
}
