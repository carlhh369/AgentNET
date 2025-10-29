package handler

import (
	"net/http"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WorkerHandler handles worker-related HTTP requests
type WorkerHandler struct {
	registry service.WorkerRegistry
	logger   *zap.Logger
}

// NewWorkerHandler creates a new worker handler
func NewWorkerHandler(registry service.WorkerRegistry, logger *zap.Logger) *WorkerHandler {
	return &WorkerHandler{
		registry: registry,
		logger:   logger,
	}
}

// RegisterWorker handles worker registration requests
// POST /api/workers/register
func (h *WorkerHandler) RegisterWorker(c *gin.Context) {
	var request service.WorkerRegistrationRequest

	// Bind and validate request
	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.Error("Invalid registration request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate capabilities
	if len(request.Capabilities.Tags) == 0 {
		h.logger.Error("No capability tags provided")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "At least one capability tag is required",
		})
		return
	}

	// Register worker
	response, err := h.registry.RegisterWorker(c.Request.Context(), &request)
	if err != nil {
		h.logger.Error("Failed to register worker", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to register worker",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Worker registered successfully",
		zap.String("worker_id", response.WorkerID),
		zap.String("account_id", request.AccountID),
	)

	c.JSON(http.StatusCreated, response)
}

// UpdateCapabilities handles worker capability update requests
// PUT /api/workers/:workerId/capabilities
func (h *WorkerHandler) UpdateCapabilities(c *gin.Context) {
	workerID := c.Param("workerId")
	if workerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Worker ID is required",
		})
		return
	}

	// Get authenticated worker ID from context (set by auth middleware)
	authenticatedWorkerID, exists := c.Get("worker_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	// Verify that the worker is updating their own capabilities
	if authenticatedWorkerID != workerID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You can only update your own capabilities",
		})
		return
	}

	var capabilities service.WorkerCapabilities
	if err := c.ShouldBindJSON(&capabilities); err != nil {
		h.logger.Error("Invalid capabilities request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate capabilities
	if len(capabilities.Tags) == 0 {
		h.logger.Error("No capability tags provided")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "At least one capability tag is required",
		})
		return
	}

	// Update capabilities
	if err := h.registry.UpdateCapabilities(c.Request.Context(), workerID, &capabilities); err != nil {
		h.logger.Error("Failed to update capabilities",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update capabilities",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Worker capabilities updated successfully",
		zap.String("worker_id", workerID),
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Capabilities updated successfully",
		"worker_id": workerID,
	})
}
