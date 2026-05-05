package handlers

import (
	"context"
	"net/http"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type UserReader interface {
	ListUsers(ctx context.Context, actorUserID string, in services.ListUsersInput) (services.ListUsersResult, error)
	GetUserByID(ctx context.Context, actorUserID string, userID string) (services.GetUserByIDResult, error)
	CreateUser(ctx context.Context, actorUserID string, in services.CreateUserInput) (services.CreateUserResult, error)
}

type UserHTTP struct {
	Svc UserReader
}

type CreateUserRequest struct {
	Name     string   `json:"name" binding:"required"`
	Email    string   `json:"email" binding:"required"`
	Password *string  `json:"password"`
	IsActive *bool    `json:"is_active"`
	ClientID *string  `json:"client_id"`
	Roles    []string `json:"roles"`
}

var userEmailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// ListUsers godoc
// @Summary List users
// @Description Returns application users for assignment and admin workflows.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param search query string false "Filter by user name or email"
// @Param limit query int false "Maximum number of records to return"
// @Param offset query int false "Number of records to skip"
// @Success 200 {array} data_access.UserListItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [get]
func (h *UserHTTP) ListUsers(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit := 50
	offset := 0
	var err error
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
	}

	out, svcErr := h.Svc.ListUsers(c.Request.Context(), actorUserID, services.ListUsersInput{
		Search: strings.TrimSpace(c.Query("search")),
		Limit:  limit,
		Offset: offset,
	})
	if svcErr != nil {
		switch svcErr {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list users"})
		}
		return
	}

	c.JSON(http.StatusOK, out.Users)
}

// GetUserByID godoc
// @Summary Get user by ID
// @Description Returns a single user by user_id.
// @Tags Users
// @Produce json
// @Security DevUserIDAuth
// @Param user_id path string true "User ID"
// @Success 200 {object} data_access.UserListItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{user_id} [get]
func (h *UserHTTP) GetUserByID(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := strings.TrimSpace(c.Param("user_id"))
	out, err := h.Svc.GetUserByID(c.Request.Context(), actorUserID, userID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user"})
		}
		return
	}
	c.JSON(http.StatusOK, out.User)
}

// CreateUser godoc
// @Summary Create user
// @Description Creates an application user and optionally assigns client membership and roles.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "User payload"
// @Success 201 {object} data_access.UserListItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [post]
func (h *UserHTTP) CreateUser(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !userEmailRe.MatchString(strings.TrimSpace(req.Email)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email"})
		return
	}

	out, err := h.Svc.CreateUser(c.Request.Context(), actorUserID, services.CreateUserInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		IsActive: req.IsActive,
		ClientID: req.ClientID,
		Roles:    req.Roles,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.User)
}
