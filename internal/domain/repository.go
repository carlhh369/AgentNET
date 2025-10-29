package domain

import (
	"context"
	"time"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// FindByID finds a user by ID
	FindByID(ctx context.Context, userID string) (*User, error)

	// FindByAccountID finds a user by account ID
	FindByAccountID(ctx context.Context, accountID string) (*User, error)

	// Update updates a user
	Update(ctx context.Context, user *User) error

	// Delete deletes a user
	Delete(ctx context.Context, userID string) error
}

// TaskRepository defines the interface for task persistence
type TaskRepository interface {
	// Create creates a new task
	Create(ctx context.Context, task *Task) error

	// UpdateStatus updates the status of a task
	UpdateStatus(ctx context.Context, taskID string, status TaskStatus) error

	// SaveResult saves the result of a task
	SaveResult(ctx context.Context, taskID string, result JSONB) error

	// FindByID finds a task by ID
	FindByID(ctx context.Context, taskID string) (*Task, error)

	// FindByUserID finds tasks by user ID with pagination
	FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*Task, error)

	// UpdateAssignedWorkers updates the assigned workers for a task
	UpdateAssignedWorkers(ctx context.Context, taskID string, workerIDs []string) error

	// IncrementRetryCount increments the retry count for a task
	IncrementRetryCount(ctx context.Context, taskID string) error

	// SetCompletedAt sets the completion time for a task
	SetCompletedAt(ctx context.Context, taskID string, completedAt time.Time) error
}

// WorkRecordRepository defines the interface for work record persistence
type WorkRecordRepository interface {
	// Create creates a new work record
	Create(ctx context.Context, record *WorkRecord) error

	// FindByWorkerID finds work records by worker ID with pagination
	FindByWorkerID(ctx context.Context, workerID string, limit, offset int) ([]*WorkRecord, error)

	// FindByTaskID finds work records by task ID
	FindByTaskID(ctx context.Context, taskID string) ([]*WorkRecord, error)

	// UpdateEndTime updates the end time and execution time for a work record
	UpdateEndTime(ctx context.Context, recordID string, endTime time.Time, executionTime int) error

	// UpdateStatus updates the status of a work record
	UpdateStatus(ctx context.Context, recordID string, status TaskStatus) error

	// GetWorkerStats gets statistics for a worker within a time range
	GetWorkerStats(ctx context.Context, workerID string, startTime, endTime time.Time) (*WorkerStats, error)
}

// WorkerRepository defines the interface for worker persistence
type WorkerRepository interface {
	// Create creates a new worker
	Create(ctx context.Context, worker *Worker) error

	// FindByID finds a worker by ID
	FindByID(ctx context.Context, workerID string) (*Worker, error)

	// FindByAccountID finds a worker by account ID
	FindByAccountID(ctx context.Context, accountID string) (*Worker, error)

	// UpdateStatus updates the status of a worker
	UpdateStatus(ctx context.Context, workerID string, status WorkerStatus) error

	// UpdateHeartbeat updates the last heartbeat time for a worker
	UpdateHeartbeat(ctx context.Context, workerID string, heartbeat time.Time) error

	// FindByStatus finds workers by status
	FindByStatus(ctx context.Context, status WorkerStatus) ([]*Worker, error)

	// FindByCapabilityTags finds workers by capability tags
	FindByCapabilityTags(ctx context.Context, tags []string) ([]*Worker, error)

	// UpdateCapabilities updates the capabilities of a worker
	UpdateCapabilities(ctx context.Context, workerID string, capabilities []WorkerCapability) error

	// Delete soft deletes a worker
	Delete(ctx context.Context, workerID string) error
}

// WorkerStats represents statistics for a worker
type WorkerStats struct {
	TotalTasks           int     `json:"total_tasks"`
	SuccessfulTasks      int     `json:"successful_tasks"`
	FailedTasks          int     `json:"failed_tasks"`
	TotalExecutionTime   int     `json:"total_execution_time"`   // in seconds
	AverageExecutionTime float64 `json:"average_execution_time"` // in seconds
}

// ScheduledTaskRepository defines the interface for scheduled task persistence
type ScheduledTaskRepository interface {
	// Create creates a new scheduled task
	Create(ctx context.Context, scheduledTask *ScheduledTask) error

	// FindByID finds a scheduled task by ID
	FindByID(ctx context.Context, scheduledTaskID string) (*ScheduledTask, error)

	// FindByUserID finds scheduled tasks by user ID
	FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*ScheduledTask, error)

	// FindEnabled finds all enabled scheduled tasks
	FindEnabled(ctx context.Context) ([]*ScheduledTask, error)

	// FindDue finds scheduled tasks that are due to run
	FindDue(ctx context.Context, currentTime time.Time) ([]*ScheduledTask, error)

	// Update updates a scheduled task
	Update(ctx context.Context, scheduledTask *ScheduledTask) error

	// UpdateLastRun updates the last run time and next run time
	UpdateLastRun(ctx context.Context, scheduledTaskID string, lastRunAt, nextRunAt time.Time) error

	// UpdateEnabled updates the enabled status
	UpdateEnabled(ctx context.Context, scheduledTaskID string, enabled bool) error

	// Delete deletes a scheduled task
	Delete(ctx context.Context, scheduledTaskID string) error
}
