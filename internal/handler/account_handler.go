package handler

import (
	"net/http"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
)

// AccountHandler handles account-related HTTP requests
type AccountHandler struct {
	accountQueryService service.AccountQueryService
	jwtService          service.JWTService
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(accountQueryService service.AccountQueryService, jwtService service.JWTService) *AccountHandler {
	return &AccountHandler{
		accountQueryService: accountQueryService,
		jwtService:          jwtService,
	}
}

// GetUserAccount handles user account information retrieval
// @Summary Get user account information
// @Description Get user account information including task history and statistics
// @Tags accounts
// @Accept json
// @Produce json
// @Param userId path string true "User ID"
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} service.UserAccountInfo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/users/{userId}/account [get]
func (h *AccountHandler) GetUserAccount(c *gin.Context) {
	userID := c.Param("userId")

	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: "User ID is required",
		})
		return
	}

	// Get authenticated user ID from context (set by auth middleware)
	authenticatedUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	// Verify that the user is requesting their own information
	if authenticatedUserID != userID {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "Forbidden",
			Message: "You can only access your own account information",
		})
		return
	}

	// Get user account information
	accountInfo, err := h.accountQueryService.GetUserAccount(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to retrieve account information",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, accountInfo)
}

// GetWorkerAccount handles worker account information retrieval
// @Summary Get worker account information
// @Description Get worker account information including work history and statistics
// @Tags accounts
// @Accept json
// @Produce json
// @Param workerId path string true "Worker ID"
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} service.WorkerAccountInfo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/workers/{workerId}/account [get]
func (h *AccountHandler) GetWorkerAccount(c *gin.Context) {
	workerID := c.Param("workerId")

	if workerID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: "Worker ID is required",
		})
		return
	}

	// Get authenticated worker ID from context (set by auth middleware)
	authenticatedWorkerID, exists := c.Get("worker_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	// Verify that the worker is requesting their own information
	if authenticatedWorkerID != workerID {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "Forbidden",
			Message: "You can only access your own account information",
		})
		return
	}

	// Get worker account information
	accountInfo, err := h.accountQueryService.GetWorkerAccount(c.Request.Context(), workerID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Worker not found",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, accountInfo)
}
