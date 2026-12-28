package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

type accountResponse struct {
	ID      int    `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

func main() {
	mux := http.NewServeMux()

	store := &AccountStore{
		accounts: map[int]*Account{
			1: &Account{ID: 1, Owner: "Egor", Balance: 100},
			2: &Account{ID: 2, Owner: "Liza", Balance: 30},
		},
	}
	srv := &server{store: store}

	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /accounts/{id}", srv.getAccounts)
	mux.HandleFunc("POST /transfers", srv.createTransfer)

	fmt.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println(err)
	}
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
