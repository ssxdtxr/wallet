package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func main() {
	from := Account{1, "Egor", 100}
	to := Account{2, "Liza", 30}

	err := transfer(&from, &to, 30)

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

	fmt.Println(from.Balance, to.Balance)
}

func transfer(from, to *Account, amount int64) error {
	if err := from.Withdraw(amount); err != nil {
		return err
	}

	if err := to.Deposit(amount); err != nil {
		return err
	}

	return nil
}
