package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"onboarding-backend/internal/config"

	_ "github.com/lib/pq"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to open database:", err)
	}
	defer db.Close()

	// Small retry loop so first boot is smooth when DB is still starting.
	for i := 1; i <= 10; i++ {
		if err := db.Ping(); err == nil {
			log.Println("database connection: ok")
			break
		} else {
			log.Printf("database ping failed (attempt %d/10): %v", i, err)
			time.Sleep(2 * time.Second)
			if i == 10 {
				log.Fatal("database not reachable after retries")
			}
		}
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/db-check", func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"db": "down", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"db": "up"})
	})

	r.Run(":" + cfg.Port)
}