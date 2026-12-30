package main

import (
	"context"
	"fmt"
	"net/http"
	"wallet/internal/config"
	"wallet/internal/handler"
	"wallet/internal/repository"
	"wallet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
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

	accountRepo := repository.NewAccountRepository(pool)
	accountService := service.NewAccountService(accountRepo)
	accountHandler := handler.NewAccountHandler(accountService)

	router := gin.Default()
	api := router.Group("/api")

	router.GET("/health", health)
	api.GET("/accounts/:id", accountHandler.GetAccount)
	api.POST("/transfers", accountHandler.CreateTransfer)

	fmt.Println("listening on :" + cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		fmt.Println(err)
	}
}
