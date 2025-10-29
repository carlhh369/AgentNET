package handler

import (
	"net/http"
	"strconv"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
)

// ScheduledTaskHandler handles scheduled task-related HTTP requests
type ScheduledTaskHandler struct {
	scheduledTaskService service.ScheduledTaskService
}

// NewScheduledTaskHandler creates a new scheduled task handler
func NewScheduledTaskHandler(scheduledTaskService service.ScheduledTaskService) *ScheduledTaskHandler {
	return &ScheduledTaskHandler{
		scheduledTaskService: scheduledTaskService,
	}
}

// CreateScheduledTask handles scheduled task creation requests
// @Summary Create a scheduled task
// @Description Create a new scheduled task with cron schedule
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param request body service.ScheduledTaskRequest true "Scheduled task request"
// @Success 200 {object} service.ScheduledTaskResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks [post]
func (h *ScheduledTaskHandler) CreateScheduledTask(c *gin.Context) {
	var request service.ScheduledTaskRequest

	// Bind and validate request
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	// Override user ID from request with authenticated user ID
	request.UserID = userID.(string)

	// Create scheduled task
	response, err := h.scheduledTaskService.CreateScheduledTask(c.Request.Context(), &request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to create scheduled task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetScheduledTask handles scheduled task retrieval requests
// @Summary Get scheduled task details
// @Description Get details of a specific scheduled task by ID
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param scheduledTaskId path string true "Scheduled Task ID"
// @Success 200 {object} domain.ScheduledTask
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks/{scheduledTaskId} [get]
func (h *ScheduledTaskHandler) GetScheduledTask(c *gin.Context) {
	scheduledTaskID := c.Param("scheduledTaskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	scheduledTask, err := h.scheduledTaskService.GetScheduledTask(c.Request.Context(), scheduledTaskID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Scheduled task not found",
			Message: err.Error(),
		})
		return
	}

	// Verify that the user owns the scheduled task (unless admin)
	userRole, _ := c.Get("user_role")
	if userRole != "admin" && scheduledTask.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "Forbidden",
			Message: "You can only access your own scheduled tasks",
		})
		return
	}

	c.JSON(http.StatusOK, scheduledTask)
}

// ListScheduledTasks handles scheduled task listing requests
// @Summary List scheduled tasks
// @Description List scheduled tasks for a user
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {array} domain.ScheduledTask
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks [get]
func (h *ScheduledTaskHandler) ListScheduledTasks(c *gin.Context) {
	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	scheduledTasks, err := h.scheduledTaskService.ListScheduledTasks(c.Request.Context(), userID.(string), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to list scheduled tasks",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, scheduledTasks)
}

// UpdateScheduledTask handles scheduled task update requests
// @Summary Update a scheduled task
// @Description Update a scheduled task
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param scheduledTaskId path string true "Scheduled Task ID"
// @Param request body service.UpdateScheduledTaskRequest true "Update request"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks/{scheduledTaskId} [put]
func (h *ScheduledTaskHandler) UpdateScheduledTask(c *gin.Context) {
	scheduledTaskID := c.Param("scheduledTaskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	var request service.UpdateScheduledTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	// Verify ownership before updating
	scheduledTask, err := h.scheduledTaskService.GetScheduledTask(c.Request.Context(), scheduledTaskID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Scheduled task not found",
			Message: err.Error(),
		})
		return
	}

	// Verify that the user owns the scheduled task (unless admin)
	userRole, _ := c.Get("user_role")
	if userRole != "admin" && scheduledTask.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "Forbidden",
			Message: "You can only update your own scheduled tasks",
		})
		return
	}

	if err := h.scheduledTaskService.UpdateScheduledTask(c.Request.Context(), scheduledTaskID, &request); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to update scheduled task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Scheduled task updated successfully",
	})
}

// DeleteScheduledTask handles scheduled task deletion requests
// @Summary Delete a scheduled task
// @Description Delete a scheduled task
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param scheduledTaskId path string true "Scheduled Task ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks/{scheduledTaskId} [delete]
func (h *ScheduledTaskHandler) DeleteScheduledTask(c *gin.Context) {
	scheduledTaskID := c.Param("scheduledTaskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	if err := h.scheduledTaskService.DeleteScheduledTask(c.Request.Context(), scheduledTaskID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to delete scheduled task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Scheduled task deleted successfully",
	})
}

// EnableScheduledTask handles scheduled task enable requests
// @Summary Enable a scheduled task
// @Description Enable a scheduled task
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param scheduledTaskId path string true "Scheduled Task ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks/{scheduledTaskId}/enable [post]
func (h *ScheduledTaskHandler) EnableScheduledTask(c *gin.Context) {
	scheduledTaskID := c.Param("scheduledTaskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	if err := h.scheduledTaskService.EnableScheduledTask(c.Request.Context(), scheduledTaskID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to enable scheduled task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Scheduled task enabled successfully",
	})
}

// DisableScheduledTask handles scheduled task disable requests
// @Summary Disable a scheduled task
// @Description Disable a scheduled task
// @Tags scheduled-tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param scheduledTaskId path string true "Scheduled Task ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/scheduled-tasks/{scheduledTaskId}/disable [post]
func (h *ScheduledTaskHandler) DisableScheduledTask(c *gin.Context) {
	scheduledTaskID := c.Param("scheduledTaskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	if err := h.scheduledTaskService.DisableScheduledTask(c.Request.Context(), scheduledTaskID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to disable scheduled task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Scheduled task disabled successfully",
	})
}
