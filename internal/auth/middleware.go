package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserID = "user_id"
	ContextUser   = "auth_user"
)

var ErrUserNotFound = errors.New("auth user not found")

type User struct {
	UserID   string   `json:"user_id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	IsActive bool     `json:"is_active"`
	ClientID *string  `json:"client_id"`
	Roles    []string `json:"roles"`
}

type UserWithPassword struct {
	User
	PasswordHash *string
}

type UserVerifier interface {
	FindAuthenticatedUserByID(ctx context.Context, userID string) (User, error)
}

type Middleware struct {
	Tokens         *TokenManager
	Users          UserVerifier
	CookieName     string
	DevAuthEnabled bool
}

func (m Middleware) Require() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := m.authenticate(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Set(ContextUserID, user.UserID)
		c.Set(ContextUser, user)
		c.Next()
	}
}

func UserFromContext(c *gin.Context) (User, bool) {
	user, ok := c.Get(ContextUser)
	if !ok {
		return User{}, false
	}
	typed, ok := user.(User)
	return typed, ok
}

func (m Middleware) authenticate(c *gin.Context) (User, bool) {
	if m.Tokens != nil {
		if token := m.tokenFromRequest(c); token != "" {
			claims, err := m.Tokens.Validate(token)
			if err == nil {
				return m.verifyUser(c.Request.Context(), claims.Subject)
			}
			return User{}, false
		}
	}

	if m.DevAuthEnabled {
		if userID := strings.TrimSpace(c.GetHeader("X-User-Id")); userID != "" {
			return m.verifyUser(c.Request.Context(), userID)
		}
	}

	return User{}, false
}

func (m Middleware) tokenFromRequest(c *gin.Context) string {
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}

	cookieName := strings.TrimSpace(m.CookieName)
	if cookieName == "" {
		return ""
	}
	cookie, err := c.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cookie)
}

func (m Middleware) verifyUser(ctx context.Context, userID string) (User, bool) {
	if m.Users == nil {
		return User{}, false
	}
	user, err := m.Users.FindAuthenticatedUserByID(ctx, userID)
	if err != nil || !user.IsActive {
		return User{}, false
	}
	return user, true
}
