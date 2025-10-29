package handler

import (
	"net/http"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
)

// TaskHandler handles task-related HTTP requests
type TaskHandler struct {
	taskSubmissionService service.TaskSubmissionService
	taskResultService     service.TaskResultService
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(taskSubmissionService service.TaskSubmissionService, taskResultService service.TaskResultService) *TaskHandler {
	return &TaskHandler{
		taskSubmissionService: taskSubmissionService,
		taskResultService:     taskResultService,
	}
}

// SubmitTask handles task submission requests
// @Summary Submit a new task
// @Description Submit a new task for execution based on a task template
// @Tags tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param request body service.TaskSubmissionRequest true "Task submission request"
// @Success 200 {object} service.TaskSubmissionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/tasks [post]
func (h *TaskHandler) SubmitTask(c *gin.Context) {
	var request service.TaskSubmissionRequest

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

	// Submit task
	response, err := h.taskSubmissionService.SubmitTask(c.Request.Context(), &request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to submit task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// CancelTask handles task cancellation requests
// @Summary Cancel a task
// @Description Cancel a pending or running task
// @Tags tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param taskId path string true "Task ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/tasks/{taskId}/cancel [post]
func (h *TaskHandler) CancelTask(c *gin.Context) {
	taskID := c.Param("taskId")

	// Get authenticated user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "Authentication required",
		})
		return
	}

	// Cancel task
	if err := h.taskSubmissionService.CancelTask(c.Request.Context(), taskID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Failed to cancel task",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Task cancelled successfully",
	})
}

// GetTask handles task retrieval requests
// @Summary Get task details
// @Description Get details of a specific task by ID
// @Tags tasks
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param taskId path string true "Task ID"
// @Success 200 {object} domain.Task
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/tasks/{taskId} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID := c.Param("taskId")

	if taskID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: "Task ID is required",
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

	// Get task result
	task, err := h.taskResultService.GetTaskResult(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Task not found",
			Message: err.Error(),
		})
		return
	}

	// Verify that the user owns the task (unless admin)
	userRole, _ := c.Get("user_role")
	if userRole != "admin" && task.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error:   "Forbidden",
			Message: "You can only access your own tasks",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}
