package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"wallet/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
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
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)

	if err != nil {
		fmt.Println("pool error:", err)
		return
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		fmt.Println("pool error:", err)
		return
	}

	fmt.Println("connected to database")

	router := gin.Default()
	api := router.Group("/api")

	store := &AccountStore{pool}
	srv := &server{store: store}

	router.GET("/health", health)
	api.GET("/accounts/:id", srv.getAccounts)
	api.POST("/transfers", srv.createTransfer)

	fmt.Println("listening on :" + cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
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
