package handlers

import (
	"context"
	"net/http"
	"time"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type Authenticator interface {
	Login(ctx context.Context, in services.LoginInput) (services.LoginResult, error)
}

type AuthHTTP struct {
	Svc          Authenticator
	CookieName   string
	CookieSecure bool
	TokenTTL     time.Duration
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login godoc
// @Summary Log in
// @Description Authenticates a local user with email and password and sets an HttpOnly session cookie.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login payload"
// @Success 200 {object} services.LoginResult
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHTTP) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.Login(c.Request.Context(), services.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch err {
		case models.ErrUnauthorized:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		}
		return
	}

	http.SetCookie(c.Writer, h.sessionCookie(out.Token, int(h.TokenTTL.Seconds()), out.ExpiresAt))
	c.JSON(http.StatusOK, out)
}

// Logout godoc
// @Summary Log out
// @Description Clears the session cookie. JWTs remain stateless until expiration.
// @Tags Auth
// @Produce json
// @Success 204
// @Router /auth/logout [post]
func (h *AuthHTTP) Logout(c *gin.Context) {
	http.SetCookie(c.Writer, h.sessionCookie("", -1, time.Unix(0, 0).UTC()))
	c.Status(http.StatusNoContent)
}

// Me godoc
// @Summary Current user
// @Description Returns the authenticated user from the verified session token.
// @Tags Auth
// @Produce json
// @Success 200 {object} auth.User
// @Failure 401 {object} ErrorResponse
// @Router /auth/me [get]
func (h *AuthHTTP) Me(c *gin.Context) {
	user, ok := auth.UserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHTTP) sessionCookie(value string, maxAge int, expires time.Time) *http.Cookie {
	name := h.CookieName
	if name == "" {
		name = "onboardos_session"
	}
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
}
