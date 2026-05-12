package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/KoAt-DEV/eshopr/internal/config"
	"github.com/KoAt-DEV/eshopr/internal/middleware"
	"github.com/KoAt-DEV/eshopr/internal/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Panic("cannot load config file")
	}

	appLog := logger.New(cfg.App.Environment)

	srv := gin.New()

	srv.Use(middleware.RequestIDMiddleware())
	srv.Use(middleware.RecoveryMiddleware(appLog))
	srv.Use(middleware.LoggerMiddleware(appLog))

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

	port := fmt.Sprintf(":%s", strconv.Itoa(cfg.App.Port))

	if err := srv.Run(port); err != nil {
		appLog.Error("cannot run Gin server")
	}

}
