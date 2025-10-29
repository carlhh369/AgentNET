package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAccountQueryService_GetUserAccount(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockWorkerRepo := new(MockWorkerRepository)

	service := NewAccountQueryService(mockTaskRepo, mockWorkRecordRepo, mockWorkerRepo)

	now := time.Now()
	tasks := []*domain.Task{
		{
			ID:         "task-1",
			UserID:     "user-1",
			TemplateID: "template-1",
			Status:     domain.TaskStatusCompleted,
			CreatedAt:  now,
		},
		{
			ID:         "task-2",
			UserID:     "user-1",
			TemplateID: "template-2",
			Status:     domain.TaskStatusRunning,
			CreatedAt:  now,
		},
		{
			ID:         "task-3",
			UserID:     "user-1",
			TemplateID: "template-1",
			Status:     domain.TaskStatusFailed,
			CreatedAt:  now,
		},
	}

	// Mock expectations
	mockTaskRepo.On("FindByUserID", ctx, "user-1", 0, 0).Return(tasks, nil)

	// Execute
	accountInfo, err := service.GetUserAccount(ctx, "user-1")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, accountInfo)
	assert.Equal(t, "user-1", accountInfo.UserID)
	assert.Equal(t, 3, len(accountInfo.TaskHistory))
	assert.Equal(t, 3, accountInfo.Statistics.TotalTasksSubmitted)
	assert.Equal(t, 1, accountInfo.Statistics.CompletedTasks)
	assert.Equal(t, 1, accountInfo.Statistics.FailedTasks)
	assert.Equal(t, 1, accountInfo.Statistics.RunningTasks)

	mockTaskRepo.AssertExpectations(t)
}

func TestAccountQueryService_GetWorkerAccount(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockWorkerRepo := new(MockWorkerRepository)

	service := NewAccountQueryService(mockTaskRepo, mockWorkRecordRepo, mockWorkerRepo)

	now := time.Now()
	worker := &domain.Worker{
		ID:        "worker-1",
		AccountID: "account-1",
		Status:    domain.WorkerStatusIdle,
		Capabilities: []domain.WorkerCapability{
			{
				WorkerID: "worker-1",
				Tag:      "python",
			},
		},
		RegisteredAt: now,
	}

	workRecords := []*domain.WorkRecord{
		{
			ID:        "record-1",
			WorkerID:  "worker-1",
			TaskID:    "task-1",
			Status:    domain.TaskStatusCompleted,
			StartTime: now,
		},
	}

	stats := &domain.WorkerStats{
		TotalTasks:       1,
		SuccessfulTasks:  1,
		FailedTasks:      0,
		TotalExecutionTime: 100,
	}

	// Mock expectations
	mockWorkerRepo.On("FindByID", ctx, "worker-1").Return(worker, nil)
	mockWorkRecordRepo.On("FindByWorkerID", ctx, "worker-1", 0, 0).Return(workRecords, nil)
	mockWorkRecordRepo.On("GetWorkerStats", ctx, "worker-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("time.Time")).Return(stats, nil)

	// Execute
	accountInfo, err := service.GetWorkerAccount(ctx, "worker-1")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, accountInfo)
	assert.Equal(t, "worker-1", accountInfo.WorkerID)
	assert.Equal(t, "account-1", accountInfo.AccountID)
	assert.Equal(t, domain.WorkerStatusIdle, accountInfo.Status)
	assert.Equal(t, 1, len(accountInfo.Capabilities))
	assert.Equal(t, 1, len(accountInfo.WorkHistory))
	assert.Equal(t, 1, accountInfo.Statistics.TotalTasks)

	mockWorkerRepo.AssertExpectations(t)
	mockWorkRecordRepo.AssertExpectations(t)
}
