package handler

import (
	"net/http"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WorkerStateHandler handles worker state-related HTTP requests
type WorkerStateHandler struct {
	stateManager service.WorkerStateManager
	logger       *zap.Logger
}

// NewWorkerStateHandler creates a new worker state handler
func NewWorkerStateHandler(stateManager service.WorkerStateManager, logger *zap.Logger) *WorkerStateHandler {
	return &WorkerStateHandler{
		stateManager: stateManager,
		logger:       logger,
	}
}

// GetWorkerState handles worker state query requests
// GET /api/workers/:workerId/state
func (h *WorkerStateHandler) GetWorkerState(c *gin.Context) {
	workerID := c.Param("workerId")
	if workerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Worker ID is required",
		})
		return
	}

	// Get worker state
	state, err := h.stateManager.GetState(c.Request.Context(), workerID)
	if err != nil {
		h.logger.Error("Failed to get worker state",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Worker not found",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Worker state retrieved",
		zap.String("worker_id", workerID),
		zap.String("status", string(state.Status)),
	)

	c.JSON(http.StatusOK, state)
}

// GetAvailableWorkers handles available workers query requests
// GET /api/workers/available
func (h *WorkerStateHandler) GetAvailableWorkers(c *gin.Context) {
	// Parse optional capability tags from query parameters
	tags := c.QueryArray("tags")
	
	var capabilities *service.WorkerCapabilities
	if len(tags) > 0 {
		capabilities = &service.WorkerCapabilities{
			Tags: tags,
		}
	}

	// Get available workers
	workerIDs, err := h.stateManager.GetAvailableWorkers(c.Request.Context(), capabilities)
	if err != nil {
		h.logger.Error("Failed to get available workers",
			zap.Strings("tags", tags),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get available workers",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Available workers retrieved",
		zap.Int("count", len(workerIDs)),
		zap.Strings("tags", tags),
	)

	c.JSON(http.StatusOK, gin.H{
		"worker_ids": workerIDs,
		"count":      len(workerIDs),
		"filters": gin.H{
			"tags": tags,
		},
	})
}

// GetWorkersByStatus handles workers by status query requests
// GET /api/workers/status/:status
func (h *WorkerStateHandler) GetWorkersByStatus(c *gin.Context) {
	statusStr := c.Param("status")
	if statusStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Status is required",
		})
		return
	}

	// Validate status
	status := domain.WorkerStatus(statusStr)
	if status != domain.WorkerStatusIdle && 
	   status != domain.WorkerStatusBusy && 
	   status != domain.WorkerStatusOffline {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid status. Must be one of: idle, busy, offline",
		})
		return
	}

	// Get workers by status
	workerIDs, err := h.stateManager.GetWorkersByStatus(c.Request.Context(), status)
	if err != nil {
		h.logger.Error("Failed to get workers by status",
			zap.String("status", statusStr),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get workers by status",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Workers by status retrieved",
		zap.String("status", statusStr),
		zap.Int("count", len(workerIDs)),
	)

	c.JSON(http.StatusOK, gin.H{
		"worker_ids": workerIDs,
		"count":      len(workerIDs),
		"status":     statusStr,
	})
}

// UpdateWorkerState handles worker state update requests
// PUT /api/workers/:workerId/state
func (h *WorkerStateHandler) UpdateWorkerState(c *gin.Context) {
	workerID := c.Param("workerId")
	if workerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Worker ID is required",
		})
		return
	}

	var request struct {
		Status string `json:"status" binding:"required"`
		TaskID string `json:"task_id,omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		h.logger.Error("Invalid state update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate status
	status := domain.WorkerStatus(request.Status)
	if status != domain.WorkerStatusIdle && 
	   status != domain.WorkerStatusBusy && 
	   status != domain.WorkerStatusOffline {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid status. Must be one of: idle, busy, offline",
		})
		return
	}

	// Update worker state
	var err error
	if request.TaskID != "" {
		err = h.stateManager.SetStateWithTask(c.Request.Context(), workerID, status, request.TaskID)
	} else {
		err = h.stateManager.SetState(c.Request.Context(), workerID, status)
	}

	if err != nil {
		h.logger.Error("Failed to update worker state",
			zap.String("worker_id", workerID),
			zap.String("status", request.Status),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update worker state",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Worker state updated",
		zap.String("worker_id", workerID),
		zap.String("status", request.Status),
		zap.String("task_id", request.TaskID),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":   "Worker state updated successfully",
		"worker_id": workerID,
		"status":    request.Status,
		"task_id":   request.TaskID,
	})
}

// RefreshWorkerState handles worker state refresh requests
// POST /api/workers/:workerId/state/refresh
func (h *WorkerStateHandler) RefreshWorkerState(c *gin.Context) {
	workerID := c.Param("workerId")
	if workerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Worker ID is required",
		})
		return
	}

	// Refresh worker state
	if err := h.stateManager.RefreshWorkerState(c.Request.Context(), workerID); err != nil {
		h.logger.Error("Failed to refresh worker state",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to refresh worker state",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("Worker state refreshed",
		zap.String("worker_id", workerID),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":   "Worker state refreshed successfully",
		"worker_id": workerID,
	})
}
