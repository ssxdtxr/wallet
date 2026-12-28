package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

var ErrAccountNotFound = errors.New("Account not found")

type AccountStore struct {
	accounts map[int]*Account
}

func (a *AccountStore) Get(id int) (*Account, error) {
	account, ok := a.accounts[id]

	if !ok {
		return nil, ErrAccountNotFound
	}

	return account, nil
}

type server struct {
	store *AccountStore
}

func (s *server) getAccounts(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	account, err := s.store.Get(id)

	if err != nil {
		switch {
		case errors.Is(err, ErrAccountNotFound):
			http.Error(w, ErrAccountNotFound.Error(), http.StatusNotFound)
			return
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	resp := accountResponse{ID: account.ID, Owner: account.Owner, Balance: account.Balance}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Println(err)
	}
}

func (s *server) createTransfer(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
