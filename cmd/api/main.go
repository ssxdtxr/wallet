package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type accountResponse struct {
	ID      int    `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

func main() {
	router := gin.Default()
	api := router.Group("/api")

	store := &AccountStore{
		accounts: map[int]*Account{
			1: &Account{ID: 1, Owner: "Egor", Balance: 100},
			2: &Account{ID: 2, Owner: "Liza", Balance: 30},
		},
	}
	srv := &server{store: store}

	router.GET("/health", health)
	api.GET("/accounts/:id", srv.getAccounts)
	api.POST("/transfers", srv.createTransfer)

	fmt.Println("listening on :8080")
	if err := router.Run(":8080"); err != nil {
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
