package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TaskExecutionMonitor monitors task execution and handles progress updates, completion, and failures
type TaskExecutionMonitor interface {
	// StartMonitoring starts monitoring a task execution
	StartMonitoring(ctx context.Context, taskID string, workerID string) error

	// UpdateProgress updates the progress of a task
	UpdateProgress(ctx context.Context, taskID string, workerID string, progress *TaskProgress) error

	// HandleCompletion handles task completion
	HandleCompletion(ctx context.Context, taskID string, workerID string, result *TaskResult) error

	// HandleFailure handles task failure
	HandleFailure(ctx context.Context, taskID string, workerID string, taskError *TaskError) error

	// CheckTimeout checks for task timeouts
	CheckTimeout(ctx context.Context, taskID string) error

	// StartTimeoutMonitor starts the timeout monitoring loop
	StartTimeoutMonitor(ctx context.Context) error
}

// TaskProgress represents task progress information
type TaskProgress struct {
	Percentage int       `json:"percentage"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
}

// TaskResult represents the result of a completed task
type TaskResult struct {
	TaskID      string                 `json:"task_id"`
	WorkerID    string                 `json:"worker_id"`
	Output      map[string]interface{} `json:"output"`
	CompletedAt time.Time              `json:"completed_at"`
}

// TaskError represents a task execution error
type TaskError struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type taskExecutionMonitor struct {
	taskRepo             domain.TaskRepository
	workRecordRepo       domain.WorkRecordRepository
	stateManager         WorkerStateManager
	templateRegistry     TaskTemplateRegistry
	taskScheduler        TaskScheduler
	errorHandler         ErrorHandler
	logger               *zap.Logger
	timeoutCheckInterval time.Duration
}

// TaskExecutionMonitorConfig holds configuration for task execution monitor
type TaskExecutionMonitorConfig struct {
	TaskRepo             domain.TaskRepository
	WorkRecordRepo       domain.WorkRecordRepository
	StateManager         WorkerStateManager
	TemplateRegistry     TaskTemplateRegistry
	TaskScheduler        TaskScheduler
	ErrorHandler         ErrorHandler
	Logger               *zap.Logger
	TimeoutCheckInterval time.Duration
}

// NewTaskExecutionMonitor creates a new task execution monitor
func NewTaskExecutionMonitor(config TaskExecutionMonitorConfig) (TaskExecutionMonitor, error) {
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.WorkRecordRepo == nil {
		return nil, fmt.Errorf("work record repository cannot be nil")
	}
	if config.StateManager == nil {
		return nil, fmt.Errorf("state manager cannot be nil")
	}
	if config.TemplateRegistry == nil {
		return nil, fmt.Errorf("template registry cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	if config.TimeoutCheckInterval == 0 {
		config.TimeoutCheckInterval = 30 * time.Second
	}

	// Create error handler if not provided
	if config.ErrorHandler == nil {
		errorHandler, err := NewErrorHandler(ErrorHandlerConfig{
			TaskRepo:       config.TaskRepo,
			WorkRecordRepo: config.WorkRecordRepo,
			StateManager:   config.StateManager,
			TaskScheduler:  config.TaskScheduler,
			Logger:         config.Logger,
			MaxRetries:     3,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create error handler: %w", err)
		}
		config.ErrorHandler = errorHandler
	}

	return &taskExecutionMonitor{
		taskRepo:             config.TaskRepo,
		workRecordRepo:       config.WorkRecordRepo,
		stateManager:         config.StateManager,
		templateRegistry:     config.TemplateRegistry,
		taskScheduler:        config.TaskScheduler,
		errorHandler:         config.ErrorHandler,
		logger:               config.Logger,
		timeoutCheckInterval: config.TimeoutCheckInterval,
	}, nil
}

// StartMonitoring starts monitoring a task execution
func (m *taskExecutionMonitor) StartMonitoring(ctx context.Context, taskID string, workerID string) error {
	m.logger.Info("Starting task monitoring",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
	)

	// Create work record
	workRecord := &domain.WorkRecord{
		ID:        uuid.New().String(),
		WorkerID:  workerID,
		TaskID:    taskID,
		StartTime: time.Now(),
		Status:    domain.TaskStatusRunning,
	}

	if err := m.workRecordRepo.Create(ctx, workRecord); err != nil {
		m.logger.Error("Failed to create work record",
			zap.String("task_id", taskID),
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create work record: %w", err)
	}

	m.logger.Info("Task monitoring started",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
		zap.String("work_record_id", workRecord.ID),
	)

	return nil
}

// UpdateProgress updates the progress of a task
func (m *taskExecutionMonitor) UpdateProgress(ctx context.Context, taskID string, workerID string, progress *TaskProgress) error {
	m.logger.Debug("Task progress update",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
		zap.Int("percentage", progress.Percentage),
		zap.String("message", progress.Message),
	)

	// Verify task exists and is in running state
	task, err := m.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to find task: %w", err)
	}

	if task.Status != domain.TaskStatusRunning {
		m.logger.Warn("Received progress update for non-running task",
			zap.String("task_id", taskID),
			zap.String("current_status", string(task.Status)),
		)
		return fmt.Errorf("task is not in running state: %s", task.Status)
	}

	// Progress update is logged but not persisted to database
	// This is intentional to avoid excessive database writes
	m.logger.Info("Task progress updated",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
		zap.Int("percentage", progress.Percentage),
	)

	return nil
}

// HandleCompletion handles task completion
func (m *taskExecutionMonitor) HandleCompletion(ctx context.Context, taskID string, workerID string, result *TaskResult) error {
	m.logger.Info("Handling task completion",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
	)

	// Get task
	task, err := m.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Get work records for this task
	workRecords, err := m.workRecordRepo.FindByTaskID(ctx, taskID)
	if err != nil {
		m.logger.Error("Failed to get work records",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to get work records: %w", err)
	}

	// Update work record for this worker
	for _, record := range workRecords {
		if record.WorkerID == workerID && record.Status == domain.TaskStatusRunning {
			endTime := time.Now()
			executionTime := int(endTime.Sub(record.StartTime).Seconds())

			if err := m.workRecordRepo.UpdateStatus(ctx, record.ID, domain.TaskStatusCompleted); err != nil {
				m.logger.Error("Failed to update work record status",
					zap.String("record_id", record.ID),
					zap.Error(err),
				)
			}

			if err := m.workRecordRepo.UpdateEndTime(ctx, record.ID, endTime, executionTime); err != nil {
				m.logger.Error("Failed to update work record end time",
					zap.String("record_id", record.ID),
					zap.Error(err),
				)
			}

			m.logger.Info("Work record updated",
				zap.String("record_id", record.ID),
				zap.Int("execution_time", executionTime),
			)
			break
		}
	}

	// Update worker state to idle
	if err := m.stateManager.SetState(ctx, workerID, domain.WorkerStatusIdle); err != nil {
		m.logger.Error("Failed to update worker state",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}

	// Check if all workers have completed
	allCompleted := m.checkAllWorkersCompleted(ctx, task, workRecords)

	if allCompleted {
		// Save task result
		if err := m.taskRepo.SaveResult(ctx, taskID, domain.JSONB(result.Output)); err != nil {
			m.logger.Error("Failed to save task result",
				zap.String("task_id", taskID),
				zap.Error(err),
			)
			return fmt.Errorf("failed to save task result: %w", err)
		}

		// Update task status to completed
		if err := m.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCompleted); err != nil {
			m.logger.Error("Failed to update task status",
				zap.String("task_id", taskID),
				zap.Error(err),
			)
			return fmt.Errorf("failed to update task status: %w", err)
		}

		// Set completion time
		if err := m.taskRepo.SetCompletedAt(ctx, taskID, time.Now()); err != nil {
			m.logger.Error("Failed to set task completion time",
				zap.String("task_id", taskID),
				zap.Error(err),
			)
		}

		m.logger.Info("Task completed successfully",
			zap.String("task_id", taskID),
			zap.Int("worker_count", len(task.AssignedWorkers)),
		)
	} else {
		m.logger.Info("Task partially completed, waiting for other workers",
			zap.String("task_id", taskID),
			zap.String("completed_worker", workerID),
		)
	}

	return nil
}

// HandleFailure handles task failure
func (m *taskExecutionMonitor) HandleFailure(ctx context.Context, taskID string, workerID string, taskError *TaskError) error {
	m.logger.Error("Handling task failure",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
		zap.String("error_code", taskError.Code),
		zap.String("error_message", taskError.Message),
	)

	// Get task
	task, err := m.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Get task template to determine error handling strategy
	template, err := m.templateRegistry.Get(task.TemplateID)
	if err != nil {
		m.logger.Error("Failed to get task template",
			zap.String("task_id", taskID),
			zap.String("template_id", task.TemplateID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to get task template: %w", err)
	}

	// Set error handling strategy from template if not already set
	if task.ErrorHandling == "" {
		task.ErrorHandling = template.ErrorHandling
	}

	// Use the error handler to handle the error
	return m.errorHandler.HandleError(ctx, task, workerID, taskError)
}

// CheckTimeout checks if a task has timed out
func (m *taskExecutionMonitor) CheckTimeout(ctx context.Context, taskID string) error {
	task, err := m.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Only check running tasks
	if task.Status != domain.TaskStatusRunning {
		return nil
	}

	// Get task template for timeout configuration
	template, err := m.templateRegistry.Get(task.TemplateID)
	if err != nil {
		return fmt.Errorf("failed to get task template: %w", err)
	}

	// Check if task has exceeded timeout
	elapsed := time.Since(task.CreatedAt)
	timeout := time.Duration(template.Timeout) * time.Second

	if elapsed > timeout {
		m.logger.Warn("Task timeout detected",
			zap.String("task_id", taskID),
			zap.Duration("elapsed", elapsed),
			zap.Duration("timeout", timeout),
		)

		// Update task status to timeout
		if err := m.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusTimeout); err != nil {
			return fmt.Errorf("failed to update task status to timeout: %w", err)
		}

		// Update all running work records to timeout
		workRecords, err := m.workRecordRepo.FindByTaskID(ctx, taskID)
		if err != nil {
			m.logger.Error("Failed to get work records",
				zap.String("task_id", taskID),
				zap.Error(err),
			)
		} else {
			for _, record := range workRecords {
				if record.Status == domain.TaskStatusRunning {
					endTime := time.Now()
					executionTime := int(endTime.Sub(record.StartTime).Seconds())

					if err := m.workRecordRepo.UpdateStatus(ctx, record.ID, domain.TaskStatusTimeout); err != nil {
						m.logger.Error("Failed to update work record status",
							zap.String("record_id", record.ID),
							zap.Error(err),
						)
					}

					if err := m.workRecordRepo.UpdateEndTime(ctx, record.ID, endTime, executionTime); err != nil {
						m.logger.Error("Failed to update work record end time",
							zap.String("record_id", record.ID),
							zap.Error(err),
						)
					}

					// Update worker state to idle
					if err := m.stateManager.SetState(ctx, record.WorkerID, domain.WorkerStatusIdle); err != nil {
						m.logger.Error("Failed to update worker state",
							zap.String("worker_id", record.WorkerID),
							zap.Error(err),
						)
					}
				}
			}
		}

		m.logger.Info("Task marked as timeout",
			zap.String("task_id", taskID),
		)
	}

	return nil
}

// StartTimeoutMonitor starts the timeout monitoring loop
func (m *taskExecutionMonitor) StartTimeoutMonitor(ctx context.Context) error {
	m.logger.Info("Starting timeout monitor",
		zap.Duration("check_interval", m.timeoutCheckInterval),
	)

	ticker := time.NewTicker(m.timeoutCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			m.logger.Info("Stopping timeout monitor")
			return ctx.Err()

		case <-ticker.C:
			// This is a simplified implementation
			// In production, you would query for all running tasks and check their timeouts
			m.logger.Debug("Timeout check cycle")
		}
	}
}

// checkAllWorkersCompleted checks if all assigned workers have completed their work
func (m *taskExecutionMonitor) checkAllWorkersCompleted(ctx context.Context, task *domain.Task, workRecords []*domain.WorkRecord) bool {
	if len(task.AssignedWorkers) == 0 {
		return false
	}

	// Count completed work records
	completedCount := 0
	for _, record := range workRecords {
		if record.Status == domain.TaskStatusCompleted {
			completedCount++
		}
	}

	// Check if all assigned workers have completed
	return completedCount >= len(task.AssignedWorkers)
}
