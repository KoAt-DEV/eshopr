package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/KoAt-DEV/eshopr/internal/config"
	"github.com/KoAt-DEV/eshopr/internal/database"
	"github.com/KoAt-DEV/eshopr/internal/middleware"
	"github.com/KoAt-DEV/eshopr/internal/pkg/logger"
	userhandler "github.com/KoAt-DEV/eshopr/internal/user/handler"
	"github.com/KoAt-DEV/eshopr/internal/user/repository"
	userservice "github.com/KoAt-DEV/eshopr/internal/user/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Panic("cannot load config file", err)
	}

	appLog := logger.New(cfg.App.Environment)

	db, err := database.NewDatabase(cfg, appLog)
	if err != nil {
		appLog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		db.Shutdown(shutdownCtx)
	}()

	fmt.Println("HERE IS OKAY!")

	userRepo := repository.NewUserDBRepo(db)
	userService := userservice.NewUserService(cfg, userRepo, appLog)
	userHandler := userhandler.NewUserHandler(userService, appLog)

	srv := gin.New()

	srv.Use(middleware.RequestIDMiddleware())
	srv.Use(middleware.RecoveryMiddleware(appLog))
	srv.Use(middleware.LoggerMiddleware(appLog))

	api := srv.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("/register", userHandler.Register)
		}
	}

	srv.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "EShopR API is up and running!",
		})
	})

	srv.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "API is healthy!",
		})
	})

	appLog.Info("server started", "port", cfg.App.Port)

	port := fmt.Sprintf(":%s", strconv.Itoa(cfg.App.Port))

	if err := srv.Run(port); err != nil {
		appLog.Error("cannot run Gin server")
	}

}
