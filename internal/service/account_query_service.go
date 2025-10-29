package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// AccountQueryService provides account information query functionality
type AccountQueryService interface {
	// GetUserAccount retrieves user account information including task history and statistics
	GetUserAccount(ctx context.Context, userID string) (*UserAccountInfo, error)

	// GetWorkerAccount retrieves worker account information including work history and statistics
	GetWorkerAccount(ctx context.Context, workerID string) (*WorkerAccountInfo, error)
}

// UserAccountInfo represents user account information
type UserAccountInfo struct {
	UserID     string          `json:"user_id"`
	TaskHistory []TaskSummary   `json:"task_history"`
	Statistics UserStatistics  `json:"statistics"`
}

// WorkerAccountInfo represents worker account information
type WorkerAccountInfo struct {
	WorkerID     string                  `json:"worker_id"`
	AccountID    string                  `json:"account_id"`
	Status       domain.WorkerStatus     `json:"status"`
	Capabilities []domain.WorkerCapability `json:"capabilities"`
	WorkHistory  []domain.WorkRecord     `json:"work_history"`
	Statistics   domain.WorkerStats      `json:"statistics"`
	RegisteredAt time.Time               `json:"registered_at"`
}

// TaskSummary represents a summary of a task
type TaskSummary struct {
	TaskID      string            `json:"task_id"`
	TemplateID  string            `json:"template_id"`
	Status      domain.TaskStatus `json:"status"`
	SubmittedAt time.Time         `json:"submitted_at"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
}

// UserStatistics represents user task statistics
type UserStatistics struct {
	TotalTasksSubmitted int `json:"total_tasks_submitted"`
	CompletedTasks      int `json:"completed_tasks"`
	FailedTasks         int `json:"failed_tasks"`
	PendingTasks        int `json:"pending_tasks"`
	RunningTasks        int `json:"running_tasks"`
}

type accountQueryService struct {
	taskRepo       domain.TaskRepository
	workRecordRepo domain.WorkRecordRepository
	workerRepo     domain.WorkerRepository
}

// NewAccountQueryService creates a new account query service
func NewAccountQueryService(
	taskRepo domain.TaskRepository,
	workRecordRepo domain.WorkRecordRepository,
	workerRepo domain.WorkerRepository,
) AccountQueryService {
	return &accountQueryService{
		taskRepo:       taskRepo,
		workRecordRepo: workRecordRepo,
		workerRepo:     workerRepo,
	}
}

// GetUserAccount retrieves user account information
func (s *accountQueryService) GetUserAccount(ctx context.Context, userID string) (*UserAccountInfo, error) {
	// Fetch all tasks for the user (no pagination for complete statistics)
	tasks, err := s.taskRepo.FindByUserID(ctx, userID, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user tasks: %w", err)
	}

	// Build task history and calculate statistics
	taskHistory := make([]TaskSummary, 0, len(tasks))
	stats := UserStatistics{}

	for _, task := range tasks {
		taskHistory = append(taskHistory, TaskSummary{
			TaskID:      task.ID,
			TemplateID:  task.TemplateID,
			Status:      task.Status,
			SubmittedAt: task.CreatedAt,
			CompletedAt: task.CompletedAt,
		})

		// Update statistics
		stats.TotalTasksSubmitted++
		switch task.Status {
		case domain.TaskStatusCompleted:
			stats.CompletedTasks++
		case domain.TaskStatusFailed, domain.TaskStatusTimeout:
			stats.FailedTasks++
		case domain.TaskStatusPending, domain.TaskStatusScheduled:
			stats.PendingTasks++
		case domain.TaskStatusRunning:
			stats.RunningTasks++
		}
	}

	return &UserAccountInfo{
		UserID:      userID,
		TaskHistory: taskHistory,
		Statistics:  stats,
	}, nil
}

// GetWorkerAccount retrieves worker account information
func (s *accountQueryService) GetWorkerAccount(ctx context.Context, workerID string) (*WorkerAccountInfo, error) {
	// Fetch worker details
	worker, err := s.workerRepo.FindByID(ctx, workerID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch worker: %w", err)
	}

	// Fetch work records for the worker (no pagination for complete history)
	workRecords, err := s.workRecordRepo.FindByWorkerID(ctx, workerID, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch work records: %w", err)
	}

	// Convert to slice of values instead of pointers
	workHistory := make([]domain.WorkRecord, 0, len(workRecords))
	for _, record := range workRecords {
		workHistory = append(workHistory, *record)
	}

	// Get worker statistics (all time)
	// Use a very old start time and current time to get all-time stats
	startTime := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	endTime := time.Now()
	stats, err := s.workRecordRepo.GetWorkerStats(ctx, workerID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch worker statistics: %w", err)
	}

	return &WorkerAccountInfo{
		WorkerID:     worker.ID,
		AccountID:    worker.AccountID,
		Status:       worker.Status,
		Capabilities: worker.Capabilities,
		WorkHistory:  workHistory,
		Statistics:   *stats,
		RegisteredAt: worker.RegisteredAt,
	}, nil
}
