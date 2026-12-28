package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func main() {

	var alice int64 = 100
	var bob int64 = 50

	a, b, err := transfer(alice, bob, -300)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount):
			fmt.Println(err)
		case errors.Is(err, ErrInsufficientFunds):
			fmt.Println(err)
		default:
			fmt.Println(err)
		}
	} else {
		fmt.Println(a, b, a+b)
	}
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
