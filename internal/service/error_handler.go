package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// ErrorType represents different types of task execution errors
type ErrorType string

const (
	ErrorTypeWorkerTimeout       ErrorType = "worker_timeout"
	ErrorTypeWorkerDisconnected  ErrorType = "worker_disconnected"
	ErrorTypeTaskValidationFailed ErrorType = "task_validation_failed"
	ErrorTypeCapabilityMismatch  ErrorType = "capability_mismatch"
	ErrorTypeNoAvailableWorkers  ErrorType = "no_available_workers"
	ErrorTypeExecutionError      ErrorType = "execution_error"
	ErrorTypeInternalError       ErrorType = "internal_error"
	ErrorTypeResourceExhausted   ErrorType = "resource_exhausted"
	ErrorTypeInvalidInput        ErrorType = "invalid_input"
)

// ErrorHandler handles task execution errors with different strategies
type ErrorHandler interface {
	// HandleError handles a task error based on the configured strategy
	HandleError(ctx context.Context, task *domain.Task, workerID string, err *TaskError) error

	// LogError logs error information for audit purposes
	LogError(ctx context.Context, task *domain.Task, workerID string, err *TaskError)
}

// errorHandler implements the ErrorHandler interface
type errorHandler struct {
	taskRepo       domain.TaskRepository
	workRecordRepo domain.WorkRecordRepository
	stateManager   WorkerStateManager
	taskScheduler  TaskScheduler
	logger         *zap.Logger
	maxRetries     int
}

// ErrorHandlerConfig holds configuration for error handler
type ErrorHandlerConfig struct {
	TaskRepo       domain.TaskRepository
	WorkRecordRepo domain.WorkRecordRepository
	StateManager   WorkerStateManager
	TaskScheduler  TaskScheduler
	Logger         *zap.Logger
	MaxRetries     int
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(config ErrorHandlerConfig) (ErrorHandler, error) {
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.WorkRecordRepo == nil {
		return nil, fmt.Errorf("work record repository cannot be nil")
	}
	if config.StateManager == nil {
		return nil, fmt.Errorf("state manager cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	return &errorHandler{
		taskRepo:       config.TaskRepo,
		workRecordRepo: config.WorkRecordRepo,
		stateManager:   config.StateManager,
		taskScheduler:  config.TaskScheduler,
		logger:         config.Logger,
		maxRetries:     config.MaxRetries,
	}, nil
}

// HandleError handles a task error based on the configured strategy
func (h *errorHandler) HandleError(ctx context.Context, task *domain.Task, workerID string, err *TaskError) error {
	// Log the error for audit purposes
	h.LogError(ctx, task, workerID, err)

	// Update work record for this worker
	if updateErr := h.updateFailedWorkRecord(ctx, task.ID, workerID); updateErr != nil {
		h.logger.Error("Failed to update work record",
			zap.String("task_id", task.ID),
			zap.String("worker_id", workerID),
			zap.Error(updateErr),
		)
	}

	// Update worker state to idle
	if stateErr := h.stateManager.SetState(ctx, workerID, domain.WorkerStatusIdle); stateErr != nil {
		h.logger.Error("Failed to update worker state",
			zap.String("worker_id", workerID),
			zap.Error(stateErr),
		)
	}

	// Handle error based on strategy
	switch task.ErrorHandling {
	case domain.ErrorHandlingRetry:
		return h.handleRetryStrategy(ctx, task, err)

	case domain.ErrorHandlingFailFast:
		return h.handleFailFastStrategy(ctx, task, err)

	case domain.ErrorHandlingReassign:
		return h.handleReassignStrategy(ctx, task, workerID, err)

	default:
		h.logger.Error("Unknown error handling strategy, applying fail-fast",
			zap.String("task_id", task.ID),
			zap.String("strategy", string(task.ErrorHandling)),
		)
		return h.handleFailFastStrategy(ctx, task, err)
	}
}

// LogError logs error information for audit purposes
func (h *errorHandler) LogError(ctx context.Context, task *domain.Task, workerID string, err *TaskError) {
	h.logger.Error("Task execution error",
		zap.String("task_id", task.ID),
		zap.String("user_id", task.UserID),
		zap.String("template_id", task.TemplateID),
		zap.String("worker_id", workerID),
		zap.String("error_code", err.Code),
		zap.String("error_message", err.Message),
		zap.Any("error_details", err.Details),
		zap.String("error_handling_strategy", string(task.ErrorHandling)),
		zap.Int("retry_count", task.RetryCount),
		zap.Time("timestamp", time.Now()),
	)
}

// handleRetryStrategy handles the retry error handling strategy
func (h *errorHandler) handleRetryStrategy(ctx context.Context, task *domain.Task, err *TaskError) error {
	h.logger.Info("Applying retry strategy",
		zap.String("task_id", task.ID),
		zap.Int("current_retry_count", task.RetryCount),
		zap.Int("max_retries", h.maxRetries),
	)

	if task.RetryCount >= h.maxRetries {
		h.logger.Warn("Max retries reached, marking task as failed",
			zap.String("task_id", task.ID),
			zap.Int("retry_count", task.RetryCount),
			zap.Int("max_retries", h.maxRetries),
		)

		// Save error details
		errorResult := domain.JSONB{
			"error":        err.Code,
			"message":      err.Message,
			"details":      err.Details,
			"retry_count":  task.RetryCount,
			"final_status": "max_retries_exceeded",
		}

		if saveErr := h.taskRepo.SaveResult(ctx, task.ID, errorResult); saveErr != nil {
			h.logger.Error("Failed to save error result",
				zap.String("task_id", task.ID),
				zap.Error(saveErr),
			)
		}

		if statusErr := h.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusFailed); statusErr != nil {
			return fmt.Errorf("failed to update task status: %w", statusErr)
		}

		if completeErr := h.taskRepo.SetCompletedAt(ctx, task.ID, time.Now()); completeErr != nil {
			h.logger.Error("Failed to set task completion time",
				zap.String("task_id", task.ID),
				zap.Error(completeErr),
			)
		}

		h.logger.Info("Task marked as failed after max retries",
			zap.String("task_id", task.ID),
		)

		return nil
	}

	// Increment retry count
	if incErr := h.taskRepo.IncrementRetryCount(ctx, task.ID); incErr != nil {
		return fmt.Errorf("failed to increment retry count: %w", incErr)
	}

	// Reset task status to pending for retry
	if statusErr := h.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusPending); statusErr != nil {
		return fmt.Errorf("failed to update task status: %w", statusErr)
	}

	// Clear assigned workers for retry
	if clearErr := h.taskRepo.UpdateAssignedWorkers(ctx, task.ID, []string{}); clearErr != nil {
		h.logger.Error("Failed to clear assigned workers",
			zap.String("task_id", task.ID),
			zap.Error(clearErr),
		)
	}

	h.logger.Info("Task scheduled for retry",
		zap.String("task_id", task.ID),
		zap.Int("retry_count", task.RetryCount+1),
		zap.Int("max_retries", h.maxRetries),
	)

	// Reschedule the task if scheduler is available
	if h.taskScheduler != nil {
		go func() {
			retryCtx := context.Background()
			// Reload task to get updated retry count
			retryTask, getErr := h.taskRepo.FindByID(retryCtx, task.ID)
			if getErr != nil {
				h.logger.Error("Failed to reload task for retry",
					zap.String("task_id", task.ID),
					zap.Error(getErr),
				)
				return
			}

			if _, schedErr := h.taskScheduler.Schedule(retryCtx, retryTask); schedErr != nil {
				h.logger.Error("Failed to reschedule task for retry",
					zap.String("task_id", task.ID),
					zap.Error(schedErr),
				)
			} else {
				h.logger.Info("Task successfully rescheduled for retry",
					zap.String("task_id", task.ID),
				)
			}
		}()
	}

	return nil
}

// handleFailFastStrategy handles the fail-fast error handling strategy
func (h *errorHandler) handleFailFastStrategy(ctx context.Context, task *domain.Task, err *TaskError) error {
	h.logger.Info("Applying fail-fast strategy",
		zap.String("task_id", task.ID),
		zap.String("error_code", err.Code),
	)

	// Save error details as result
	errorResult := domain.JSONB{
		"error":   err.Code,
		"message": err.Message,
		"details": err.Details,
		"strategy": "fail_fast",
		"failed_at": time.Now(),
	}

	if saveErr := h.taskRepo.SaveResult(ctx, task.ID, errorResult); saveErr != nil {
		h.logger.Error("Failed to save error result",
			zap.String("task_id", task.ID),
			zap.Error(saveErr),
		)
	}

	// Update task status to failed
	if statusErr := h.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusFailed); statusErr != nil {
		return fmt.Errorf("failed to update task status: %w", statusErr)
	}

	if completeErr := h.taskRepo.SetCompletedAt(ctx, task.ID, time.Now()); completeErr != nil {
		h.logger.Error("Failed to set task completion time",
			zap.String("task_id", task.ID),
			zap.Error(completeErr),
		)
	}

	h.logger.Info("Task marked as failed (fail-fast strategy)",
		zap.String("task_id", task.ID),
		zap.String("error_code", err.Code),
	)

	return nil
}

// handleReassignStrategy handles the reassign error handling strategy
func (h *errorHandler) handleReassignStrategy(ctx context.Context, task *domain.Task, failedWorkerID string, err *TaskError) error {
	h.logger.Info("Applying reassign strategy",
		zap.String("task_id", task.ID),
		zap.String("failed_worker", failedWorkerID),
		zap.String("error_code", err.Code),
	)

	// Check if we've exceeded reasonable reassignment attempts
	// Use retry count as a proxy for reassignment attempts
	const maxReassignments = 3
	if task.RetryCount >= maxReassignments {
		h.logger.Warn("Max reassignments reached, marking task as failed",
			zap.String("task_id", task.ID),
			zap.Int("reassignment_count", task.RetryCount),
		)

		errorResult := domain.JSONB{
			"error":               err.Code,
			"message":             err.Message,
			"details":             err.Details,
			"reassignment_count":  task.RetryCount,
			"final_status":        "max_reassignments_exceeded",
			"last_failed_worker":  failedWorkerID,
		}

		if saveErr := h.taskRepo.SaveResult(ctx, task.ID, errorResult); saveErr != nil {
			h.logger.Error("Failed to save error result",
				zap.String("task_id", task.ID),
				zap.Error(saveErr),
			)
		}

		if statusErr := h.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusFailed); statusErr != nil {
			return fmt.Errorf("failed to update task status: %w", statusErr)
		}

		if completeErr := h.taskRepo.SetCompletedAt(ctx, task.ID, time.Now()); completeErr != nil {
			h.logger.Error("Failed to set task completion time",
				zap.String("task_id", task.ID),
				zap.Error(completeErr),
			)
		}

		return nil
	}

	// Increment retry count (used as reassignment counter)
	if incErr := h.taskRepo.IncrementRetryCount(ctx, task.ID); incErr != nil {
		return fmt.Errorf("failed to increment retry count: %w", incErr)
	}

	// Reset task status to pending for reassignment
	if statusErr := h.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusPending); statusErr != nil {
		return fmt.Errorf("failed to update task status: %w", statusErr)
	}

	// Clear assigned workers (will be reassigned to different worker)
	if clearErr := h.taskRepo.UpdateAssignedWorkers(ctx, task.ID, []string{}); clearErr != nil {
		h.logger.Error("Failed to clear assigned workers",
			zap.String("task_id", task.ID),
			zap.Error(clearErr),
		)
	}

	h.logger.Info("Task prepared for reassignment",
		zap.String("task_id", task.ID),
		zap.String("failed_worker", failedWorkerID),
		zap.Int("reassignment_attempt", task.RetryCount+1),
	)

	// Reschedule the task if scheduler is available
	if h.taskScheduler != nil {
		go func() {
			reassignCtx := context.Background()
			// Reload task to get updated state
			reassignTask, getErr := h.taskRepo.FindByID(reassignCtx, task.ID)
			if getErr != nil {
				h.logger.Error("Failed to reload task for reassignment",
					zap.String("task_id", task.ID),
					zap.Error(getErr),
				)
				return
			}

			if _, schedErr := h.taskScheduler.Schedule(reassignCtx, reassignTask); schedErr != nil {
				h.logger.Error("Failed to reschedule task for reassignment",
					zap.String("task_id", task.ID),
					zap.Error(schedErr),
				)
			} else {
				h.logger.Info("Task successfully rescheduled for reassignment",
					zap.String("task_id", task.ID),
				)
			}
		}()
	}

	return nil
}

// updateFailedWorkRecord updates the work record for a failed task
func (h *errorHandler) updateFailedWorkRecord(ctx context.Context, taskID string, workerID string) error {
	workRecords, err := h.workRecordRepo.FindByTaskID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to get work records: %w", err)
	}

	for _, record := range workRecords {
		if record.WorkerID == workerID && record.Status == domain.TaskStatusRunning {
			endTime := time.Now()
			executionTime := int(endTime.Sub(record.StartTime).Seconds())

			if statusErr := h.workRecordRepo.UpdateStatus(ctx, record.ID, domain.TaskStatusFailed); statusErr != nil {
				h.logger.Error("Failed to update work record status",
					zap.String("record_id", record.ID),
					zap.Error(statusErr),
				)
			}

			if timeErr := h.workRecordRepo.UpdateEndTime(ctx, record.ID, endTime, executionTime); timeErr != nil {
				h.logger.Error("Failed to update work record end time",
					zap.String("record_id", record.ID),
					zap.Error(timeErr),
				)
			}

			h.logger.Info("Work record updated for failed task",
				zap.String("record_id", record.ID),
				zap.String("task_id", taskID),
				zap.String("worker_id", workerID),
				zap.Int("execution_time", executionTime),
			)
			break
		}
	}

	return nil
}
