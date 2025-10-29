package repository

// This file provides example usage of the repositories
// It is not meant to be executed, but serves as documentation

import (
	"context"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"gorm.io/gorm"
)

// ExampleRepositoryUsage demonstrates how to use the repositories
func ExampleRepositoryUsage(db *gorm.DB) {
	ctx := context.Background()

	// Initialize repositories
	taskRepo := NewTaskRepository(db)
	workerRepo := NewWorkerRepository(db)
	workRecordRepo := NewWorkRecordRepository(db)

	// Example 1: Create a worker with capabilities
	worker := &domain.Worker{
		ID:            "worker-123",
		AccountID:     "account-456",
		Status:        domain.WorkerStatusIdle,
		LastHeartbeat: time.Now(),
		RegisteredAt:  time.Now(),
		Capabilities: []domain.WorkerCapability{
			{
				WorkerID:    "worker-123",
				Tag:         "python",
				Description: "Python programming",
				CustomAttributes: domain.JSONB{
					"version": "3.9",
				},
			},
			{
				WorkerID:    "worker-123",
				Tag:         "data-processing",
				Description: "Data processing capabilities",
			},
		},
	}
	_ = workerRepo.Create(ctx, worker)

	// Example 2: Find workers by capability tags
	workers, _ := workerRepo.FindByCapabilityTags(ctx, []string{"python", "data-processing"})
	_ = workers

	// Example 3: Create a task
	task := &domain.Task{
		ID:         "task-789",
		UserID:     "user-001",
		TemplateID: "template-001",
		Status:     domain.TaskStatusPending,
		Parameters: domain.JSONB{
			"input": "some data",
		},
		ErrorHandling: domain.ErrorHandlingRetry,
		Priority:      1,
		Timeout:       3600,
	}
	_ = taskRepo.Create(ctx, task)

	// Example 4: Update task status and assign workers
	_ = taskRepo.UpdateStatus(ctx, "task-789", domain.TaskStatusScheduled)
	_ = taskRepo.UpdateAssignedWorkers(ctx, "task-789", []string{"worker-123"})

	// Example 5: Create a work record
	workRecord := &domain.WorkRecord{
		ID:        "record-001",
		WorkerID:  "worker-123",
		TaskID:    "task-789",
		StartTime: time.Now(),
		Status:    domain.TaskStatusRunning,
	}
	_ = workRecordRepo.Create(ctx, workRecord)

	// Example 6: Complete the work record
	endTime := time.Now()
	executionTime := int(endTime.Sub(workRecord.StartTime).Seconds())
	_ = workRecordRepo.UpdateEndTime(ctx, "record-001", endTime, executionTime)
	_ = workRecordRepo.UpdateStatus(ctx, "record-001", domain.TaskStatusCompleted)

	// Example 7: Save task result
	result := domain.JSONB{
		"output": "processed data",
		"status": "success",
	}
	_ = taskRepo.SaveResult(ctx, "task-789", result)
	_ = taskRepo.UpdateStatus(ctx, "task-789", domain.TaskStatusCompleted)
	_ = taskRepo.SetCompletedAt(ctx, "task-789", time.Now())

	// Example 8: Query user's tasks
	userTasks, _ := taskRepo.FindByUserID(ctx, "user-001", 10, 0)
	_ = userTasks

	// Example 9: Get worker statistics
	statsStartTime := time.Now().AddDate(0, -1, 0) // Last month
	statsEndTime := time.Now()
	stats, _ := workRecordRepo.GetWorkerStats(ctx, "worker-123", statsStartTime, statsEndTime)
	_ = stats

	// Example 10: Update worker heartbeat
	_ = workerRepo.UpdateHeartbeat(ctx, "worker-123", time.Now())

	// Example 11: Find idle workers
	idleWorkers, _ := workerRepo.FindByStatus(ctx, domain.WorkerStatusIdle)
	_ = idleWorkers
}
