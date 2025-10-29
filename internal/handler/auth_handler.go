package handler

import (
	"net/http"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService service.AuthService
	logger      *zap.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// RegisterUser handles user registration requests
// @Summary Register a new user
// @Description Register a new user and receive an authentication token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body service.UserRegistrationRequest true "User registration request"
// @Success 201 {object} service.UserRegistrationResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/auth/register [post]
func (h *AuthHandler) RegisterUser(c *gin.Context) {
	var request service.UserRegistrationRequest

	// Bind and validate request
	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.Error("Invalid registration request", zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	// Register user
	response, err := h.authService.RegisterUser(c.Request.Context(), &request)
	if err != nil {
		h.logger.Error("Failed to register user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to register user",
			Message: err.Error(),
		})
		return
	}

	h.logger.Info("User registered successfully",
		zap.String("user_id", response.UserID),
		zap.String("role", response.Role),
	)

	c.JSON(http.StatusCreated, response)
}

// LoginUser handles user login requests
// @Summary Login a user
// @Description Authenticate a user and receive an authentication token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body service.UserLoginRequest true "User login request"
// @Success 200 {object} service.UserLoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/auth/login [post]
func (h *AuthHandler) LoginUser(c *gin.Context) {
	var request service.UserLoginRequest

	// Bind and validate request
	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.Error("Invalid login request", zap.Error(err))
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	// Login user
	response, err := h.authService.LoginUser(c.Request.Context(), &request)
	if err != nil {
		h.logger.Error("Failed to login user", zap.Error(err))
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Authentication failed",
			Message: err.Error(),
		})
		return
	}

	h.logger.Info("User logged in successfully",
		zap.String("user_id", response.UserID),
	)

	c.JSON(http.StatusOK, response)
}
