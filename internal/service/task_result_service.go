package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TaskResultService handles task result persistence and work record creation
type TaskResultService interface {
	// PersistTaskResult persists the aggregated task result and creates work records
	PersistTaskResult(ctx context.Context, taskID string, aggregatedResult *AggregatedResult, status domain.TaskStatus) error

	// GetTaskResult retrieves a task with its result
	GetTaskResult(ctx context.Context, taskID string) (*domain.Task, error)
}

type taskResultService struct {
	taskRepo       domain.TaskRepository
	workRecordRepo domain.WorkRecordRepository
	logger         *zap.Logger
}

// TaskResultServiceConfig holds configuration for task result service
type TaskResultServiceConfig struct {
	TaskRepo       domain.TaskRepository
	WorkRecordRepo domain.WorkRecordRepository
	Logger         *zap.Logger
}

// NewTaskResultService creates a new task result service
func NewTaskResultService(config TaskResultServiceConfig) (TaskResultService, error) {
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.WorkRecordRepo == nil {
		return nil, fmt.Errorf("work record repository cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	return &taskResultService{
		taskRepo:       config.TaskRepo,
		workRecordRepo: config.WorkRecordRepo,
		logger:         config.Logger,
	}, nil
}

// PersistTaskResult persists the aggregated task result and creates work records
func (s *taskResultService) PersistTaskResult(ctx context.Context, taskID string, aggregatedResult *AggregatedResult, status domain.TaskStatus) error {
	s.logger.Info("Persisting task result",
		zap.String("task_id", taskID),
		zap.String("status", string(status)),
	)

	// Verify task exists
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		s.logger.Error("Failed to find task",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Convert aggregated result to JSONB
	resultData := domain.JSONB{
		"task_id":            aggregatedResult.TaskID,
		"aggregated_output":  aggregatedResult.AggregatedOutput,
		"completed_at":       aggregatedResult.CompletedAt,
		"worker_count":       len(aggregatedResult.Results),
	}

	// Add individual worker results
	workerResults := make([]map[string]interface{}, 0, len(aggregatedResult.Results))
	for _, wr := range aggregatedResult.Results {
		workerResults = append(workerResults, map[string]interface{}{
			"worker_id":      wr.WorkerID,
			"output":         wr.Output,
			"execution_time": wr.ExecutionTime,
			"completed_at":   wr.CompletedAt,
		})
	}
	resultData["worker_results"] = workerResults

	// Save result to task
	if err := s.taskRepo.SaveResult(ctx, taskID, resultData); err != nil {
		s.logger.Error("Failed to save task result",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to save task result: %w", err)
	}

	// Update task status
	if err := s.taskRepo.UpdateStatus(ctx, taskID, status); err != nil {
		s.logger.Error("Failed to update task status",
			zap.String("task_id", taskID),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update task status: %w", err)
	}

	// Set completion time
	completedAt := aggregatedResult.CompletedAt
	if err := s.taskRepo.SetCompletedAt(ctx, taskID, completedAt); err != nil {
		s.logger.Error("Failed to set completion time",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to set completion time: %w", err)
	}

	// Create work records for each worker
	for _, workerResult := range aggregatedResult.Results {
		if err := s.createWorkRecord(ctx, task, workerResult, status); err != nil {
			s.logger.Error("Failed to create work record",
				zap.String("task_id", taskID),
				zap.String("worker_id", workerResult.WorkerID),
				zap.Error(err),
			)
			// Continue creating other work records even if one fails
			continue
		}
	}

	s.logger.Info("Task result persisted successfully",
		zap.String("task_id", taskID),
		zap.String("status", string(status)),
		zap.Int("worker_count", len(aggregatedResult.Results)),
	)

	return nil
}

// createWorkRecord creates a work record for a worker's task execution
func (s *taskResultService) createWorkRecord(ctx context.Context, task *domain.Task, workerResult WorkerResult, status domain.TaskStatus) error {
	// Find existing work records to get start time
	existingRecords, err := s.workRecordRepo.FindByTaskID(ctx, task.ID)
	if err != nil {
		s.logger.Error("Failed to find existing work records",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to find existing work records: %w", err)
	}

	// Check if work record already exists for this worker
	var existingRecord *domain.WorkRecord
	for _, record := range existingRecords {
		if record.WorkerID == workerResult.WorkerID {
			existingRecord = record
			break
		}
	}

	if existingRecord != nil {
		// Update existing work record
		s.logger.Info("Updating existing work record",
			zap.String("record_id", existingRecord.ID),
			zap.String("worker_id", workerResult.WorkerID),
		)

		endTime := workerResult.CompletedAt
		if err := s.workRecordRepo.UpdateEndTime(ctx, existingRecord.ID, endTime, workerResult.ExecutionTime); err != nil {
			return fmt.Errorf("failed to update work record end time: %w", err)
		}

		if err := s.workRecordRepo.UpdateStatus(ctx, existingRecord.ID, status); err != nil {
			return fmt.Errorf("failed to update work record status: %w", err)
		}

		return nil
	}

	// Create new work record if it doesn't exist
	// Calculate start time based on execution time
	startTime := workerResult.CompletedAt.Add(-time.Duration(workerResult.ExecutionTime) * time.Second)

	workRecord := &domain.WorkRecord{
		ID:            uuid.New().String(),
		WorkerID:      workerResult.WorkerID,
		TaskID:        task.ID,
		StartTime:     startTime,
		EndTime:       &workerResult.CompletedAt,
		Status:        status,
		ExecutionTime: workerResult.ExecutionTime,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.workRecordRepo.Create(ctx, workRecord); err != nil {
		s.logger.Error("Failed to create work record",
			zap.String("worker_id", workerResult.WorkerID),
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create work record: %w", err)
	}

	s.logger.Info("Work record created",
		zap.String("record_id", workRecord.ID),
		zap.String("worker_id", workerResult.WorkerID),
		zap.String("task_id", task.ID),
		zap.Int("execution_time", workerResult.ExecutionTime),
	)

	return nil
}

// GetTaskResult retrieves a task with its result
func (s *taskResultService) GetTaskResult(ctx context.Context, taskID string) (*domain.Task, error) {
	s.logger.Info("Retrieving task result",
		zap.String("task_id", taskID),
	)

	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		s.logger.Error("Failed to find task",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to find task: %w", err)
	}

	s.logger.Info("Task result retrieved",
		zap.String("task_id", taskID),
		zap.String("status", string(task.Status)),
	)

	return task, nil
}
