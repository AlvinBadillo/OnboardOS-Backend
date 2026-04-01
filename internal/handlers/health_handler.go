package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type DBPinger interface {
	Ping(ctx context.Context) error
}

type HealthHTTP struct {
	DB DBPinger
}

// Health godoc
// @Summary Health check
// @Description Returns API liveness.
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func (h *HealthHTTP) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "ok"})
}

// DBCheck godoc
// @Summary Database connectivity check
// @Description Pings the configured database connection pool and reports whether the database is reachable.
// @Tags Health
// @Produce json
// @Success 200 {object} DBStatusResponse
// @Failure 503 {object} DBStatusResponse
// @Router /db-check [get]
func (h *HealthHTTP) DBCheck(c *gin.Context) {
	pingCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.DB.Ping(pingCtx); err != nil {
		c.JSON(http.StatusServiceUnavailable, DBStatusResponse{
			DB:    "down",
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, DBStatusResponse{DB: "up"})
}
