package service

import (
	"context"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/repository"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ExampleTaskExecutionMonitor demonstrates how to use the TaskExecutionMonitor
func ExampleTaskExecutionMonitor(db *gorm.DB, logger *zap.Logger) {
	// Initialize repositories
	taskRepo := repository.NewTaskRepository(db)
	workRecordRepo := repository.NewWorkRecordRepository(db)
	_ = repository.NewWorkerRepository(db) // workerRepo would be used for state manager

	// Initialize state manager (requires Redis client)
	// redisClient := redis.NewRedisClient(...)
	// stateManager := NewWorkerStateManager(redisClient, workerRepo, logger)

	// Initialize template registry
	templateRegistry := NewTaskTemplateRegistry()

	// Register a sample template
	template := &domain.TaskTemplate{
		TemplateID:       "example-task",
		Name:             "Example Task",
		RequiredTags:     []string{"compute", "ml"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          3600, // 1 hour
	}
	templateRegistry.Register(template)

	// Create task execution monitor
	monitor, err := NewTaskExecutionMonitor(TaskExecutionMonitorConfig{
		TaskRepo:             taskRepo,
		WorkRecordRepo:       workRecordRepo,
		StateManager:         nil, // Would be initialized with actual state manager
		TemplateRegistry:     templateRegistry,
		TaskScheduler:        nil, // Optional, for retry/reassign
		Logger:               logger,
		TimeoutCheckInterval: 30 * time.Second,
	})
	if err != nil {
		logger.Fatal("Failed to create task execution monitor", zap.Error(err))
	}

	ctx := context.Background()

	// Example 1: Start monitoring a task
	taskID := "task-123"
	workerID := "worker-456"
	if err := monitor.StartMonitoring(ctx, taskID, workerID); err != nil {
		logger.Error("Failed to start monitoring", zap.Error(err))
	}

	// Example 2: Update task progress
	progress := &TaskProgress{
		Percentage: 50,
		Message:    "Processing data...",
		Timestamp:  time.Now(),
	}
	if err := monitor.UpdateProgress(ctx, taskID, workerID, progress); err != nil {
		logger.Error("Failed to update progress", zap.Error(err))
	}

	// Example 3: Handle task completion
	result := &TaskResult{
		TaskID:   taskID,
		WorkerID: workerID,
		Output: map[string]interface{}{
			"status":  "success",
			"result":  "Task completed successfully",
			"metrics": map[string]interface{}{"accuracy": 0.95},
		},
		CompletedAt: time.Now(),
	}
	if err := monitor.HandleCompletion(ctx, taskID, workerID, result); err != nil {
		logger.Error("Failed to handle completion", zap.Error(err))
	}

	// Example 4: Handle task failure
	taskError := &TaskError{
		Code:    "EXECUTION_ERROR",
		Message: "Failed to process data",
		Details: map[string]interface{}{
			"error_type": "timeout",
			"step":       "data_processing",
		},
	}
	if err := monitor.HandleFailure(ctx, taskID, workerID, taskError); err != nil {
		logger.Error("Failed to handle failure", zap.Error(err))
	}

	// Example 5: Check for timeout
	if err := monitor.CheckTimeout(ctx, taskID); err != nil {
		logger.Error("Failed to check timeout", zap.Error(err))
	}

	// Example 6: Start timeout monitor (runs in background)
	go func() {
		if err := monitor.StartTimeoutMonitor(ctx); err != nil {
			logger.Error("Timeout monitor stopped", zap.Error(err))
		}
	}()
}

// ExampleWorkerMessageHandling demonstrates how workers send messages
func ExampleWorkerMessageHandling() {
	// Workers send messages via WebSocket in the following formats:

	// 1. Task Progress Update
	progressMessage := map[string]interface{}{
		"type": "task_progress",
		"payload": map[string]interface{}{
			"task_id":    "task-123",
			"percentage": 50,
			"message":    "Processing data...",
		},
	}
	_ = progressMessage

	// 2. Task Completion
	completionMessage := map[string]interface{}{
		"type": "task_result",
		"payload": map[string]interface{}{
			"task_id": "task-123",
			"output": map[string]interface{}{
				"status": "success",
				"result": "Task completed successfully",
			},
		},
	}
	_ = completionMessage

	// 3. Task Failure
	failureMessage := map[string]interface{}{
		"type": "task_failure",
		"payload": map[string]interface{}{
			"task_id":       "task-123",
			"error_code":    "EXECUTION_ERROR",
			"error_message": "Failed to process data",
			"error_details": map[string]interface{}{
				"error_type": "timeout",
			},
		},
	}
	_ = failureMessage

	// 4. Heartbeat
	heartbeatMessage := map[string]interface{}{
		"type":    "heartbeat",
		"payload": map[string]interface{}{},
	}
	_ = heartbeatMessage
}

// ExampleErrorHandlingStrategies demonstrates different error handling strategies
func ExampleErrorHandlingStrategies() {
	// Strategy 1: RETRY
	// - Task fails, system automatically retries up to 3 times
	// - After 3 failures, task is marked as FAILED
	retryTemplate := &domain.TaskTemplate{
		TemplateID:       "retry-task",
		Name:             "Retry Task",
		RequiredTags:     []string{"compute"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          1800,
	}
	_ = retryTemplate

	// Strategy 2: FAIL_FAST
	// - Task fails, immediately marked as FAILED
	// - No retry attempts
	failFastTemplate := &domain.TaskTemplate{
		TemplateID:       "fail-fast-task",
		Name:             "Fail Fast Task",
		RequiredTags:     []string{"compute"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingFailFast,
		Timeout:          1800,
	}
	_ = failFastTemplate

	// Strategy 3: REASSIGN
	// - Task fails, system reassigns to a different worker
	// - Original worker is marked as failed for this task
	reassignTemplate := &domain.TaskTemplate{
		TemplateID:       "reassign-task",
		Name:             "Reassign Task",
		RequiredTags:     []string{"compute"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingReassign,
		Timeout:          1800,
	}
	_ = reassignTemplate
}

// ExampleTimeoutMonitoring demonstrates timeout monitoring
func ExampleTimeoutMonitoring(monitor TaskExecutionMonitor, logger *zap.Logger) {
	ctx := context.Background()

	// Start the timeout monitor in a goroutine
	// It will periodically check for tasks that have exceeded their timeout
	go func() {
		if err := monitor.StartTimeoutMonitor(ctx); err != nil {
			logger.Error("Timeout monitor stopped", zap.Error(err))
		}
	}()

	// The monitor will:
	// 1. Check all running tasks periodically (default: every 30 seconds)
	// 2. Compare task elapsed time with template timeout
	// 3. Mark timed-out tasks as TIMEOUT status
	// 4. Update work records to TIMEOUT status
	// 5. Set worker states back to IDLE
}

// ExampleWorkerRedundancyHandling demonstrates handling multiple workers for the same task
func ExampleWorkerRedundancyHandling() {
	// When WorkerRedundancy > 1, the same task is assigned to multiple workers
	// The execution monitor handles this by:
	// 1. Creating separate work records for each worker
	// 2. Tracking completion status for each worker independently
	// 3. Only marking task as COMPLETED when all workers complete
	// 4. Aggregating results from all workers

	redundantTemplate := &domain.TaskTemplate{
		TemplateID:       "redundant-task",
		Name:             "Redundant Task",
		RequiredTags:     []string{"compute"},
		WorkerRedundancy: 3, // Assign to 3 workers
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          3600,
	}
	_ = redundantTemplate

	// Task flow:
	// 1. Task assigned to worker-1, worker-2, worker-3
	// 2. Each worker starts execution (3 work records created)
	// 3. worker-1 completes -> work record updated, task still RUNNING
	// 4. worker-2 completes -> work record updated, task still RUNNING
	// 5. worker-3 completes -> work record updated, task now COMPLETED
	// 6. All workers set back to IDLE
}
