package main

import (
	"log"

	"onboarding-backend/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	log.Println("DB:", cfg.DatabaseURL)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.Run(":" + cfg.Port)
}
