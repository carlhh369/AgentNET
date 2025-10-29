package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestErrorHandler_RetryStrategy(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockStateManager := new(MockWorkerStateManager)

	handler, err := NewErrorHandler(ErrorHandlerConfig{
		TaskRepo:       mockTaskRepo,
		WorkRecordRepo: mockWorkRecordRepo,
		StateManager:   mockStateManager,
		Logger:         logger,
		MaxRetries:     3,
	})
	assert.NoError(t, err)

	task := &domain.Task{
		ID:            "task-1",
		UserID:        "user-1",
		TemplateID:    "template-1",
		Status:        domain.TaskStatusRunning,
		ErrorHandling: domain.ErrorHandlingRetry,
		RetryCount:    0,
	}

	taskError := &TaskError{
		Code:    string(ErrorTypeExecutionError),
		Message: "execution failed",
	}

	// Mock expectations for first retry
	mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{
		{
			ID:        "record-1",
			WorkerID:  "worker-1",
			TaskID:    "task-1",
			Status:    domain.TaskStatusRunning,
			StartTime: time.Now().Add(-5 * time.Minute),
		},
	}, nil)
	mockWorkRecordRepo.On("UpdateStatus", ctx, "record-1", domain.TaskStatusFailed).Return(nil)
	mockWorkRecordRepo.On("UpdateEndTime", ctx, "record-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("int")).Return(nil)
	mockStateManager.On("SetState", ctx, "worker-1", domain.WorkerStatusIdle).Return(nil)
	mockTaskRepo.On("IncrementRetryCount", ctx, "task-1").Return(nil)
	mockTaskRepo.On("UpdateStatus", ctx, "task-1", domain.TaskStatusPending).Return(nil)
	mockTaskRepo.On("UpdateAssignedWorkers", ctx, "task-1", []string{}).Return(nil)

	err = handler.HandleError(ctx, task, "worker-1", taskError)
	assert.NoError(t, err)

	mockTaskRepo.AssertExpectations(t)
	mockWorkRecordRepo.AssertExpectations(t)
	mockStateManager.AssertExpectations(t)
}

func TestErrorHandler_RetryStrategy_MaxRetriesExceeded(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockStateManager := new(MockWorkerStateManager)

	handler, err := NewErrorHandler(ErrorHandlerConfig{
		TaskRepo:       mockTaskRepo,
		WorkRecordRepo: mockWorkRecordRepo,
		StateManager:   mockStateManager,
		Logger:         logger,
		MaxRetries:     3,
	})
	assert.NoError(t, err)

	task := &domain.Task{
		ID:            "task-1",
		UserID:        "user-1",
		TemplateID:    "template-1",
		Status:        domain.TaskStatusRunning,
		ErrorHandling: domain.ErrorHandlingRetry,
		RetryCount:    3, // Already at max retries
	}

	taskError := &TaskError{
		Code:    string(ErrorTypeExecutionError),
		Message: "execution failed",
	}

	// Mock expectations for max retries exceeded
	mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{
		{
			ID:        "record-1",
			WorkerID:  "worker-1",
			TaskID:    "task-1",
			Status:    domain.TaskStatusRunning,
			StartTime: time.Now().Add(-5 * time.Minute),
		},
	}, nil)
	mockWorkRecordRepo.On("UpdateStatus", ctx, "record-1", domain.TaskStatusFailed).Return(nil)
	mockWorkRecordRepo.On("UpdateEndTime", ctx, "record-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("int")).Return(nil)
	mockStateManager.On("SetState", ctx, "worker-1", domain.WorkerStatusIdle).Return(nil)
	mockTaskRepo.On("SaveResult", ctx, "task-1", mock.AnythingOfType("domain.JSONB")).Return(nil)
	mockTaskRepo.On("UpdateStatus", ctx, "task-1", domain.TaskStatusFailed).Return(nil)
	mockTaskRepo.On("SetCompletedAt", ctx, "task-1", mock.AnythingOfType("time.Time")).Return(nil)

	err = handler.HandleError(ctx, task, "worker-1", taskError)
	assert.NoError(t, err)

	mockTaskRepo.AssertExpectations(t)
	mockWorkRecordRepo.AssertExpectations(t)
	mockStateManager.AssertExpectations(t)
}

func TestErrorHandler_FailFastStrategy(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockStateManager := new(MockWorkerStateManager)

	handler, err := NewErrorHandler(ErrorHandlerConfig{
		TaskRepo:       mockTaskRepo,
		WorkRecordRepo: mockWorkRecordRepo,
		StateManager:   mockStateManager,
		Logger:         logger,
		MaxRetries:     3,
	})
	assert.NoError(t, err)

	task := &domain.Task{
		ID:            "task-1",
		UserID:        "user-1",
		TemplateID:    "template-1",
		Status:        domain.TaskStatusRunning,
		ErrorHandling: domain.ErrorHandlingFailFast,
		RetryCount:    0,
	}

	taskError := &TaskError{
		Code:    string(ErrorTypeExecutionError),
		Message: "execution failed",
	}

	// Mock expectations for fail-fast
	mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{
		{
			ID:        "record-1",
			WorkerID:  "worker-1",
			TaskID:    "task-1",
			Status:    domain.TaskStatusRunning,
			StartTime: time.Now().Add(-5 * time.Minute),
		},
	}, nil)
	mockWorkRecordRepo.On("UpdateStatus", ctx, "record-1", domain.TaskStatusFailed).Return(nil)
	mockWorkRecordRepo.On("UpdateEndTime", ctx, "record-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("int")).Return(nil)
	mockStateManager.On("SetState", ctx, "worker-1", domain.WorkerStatusIdle).Return(nil)
	mockTaskRepo.On("SaveResult", ctx, "task-1", mock.AnythingOfType("domain.JSONB")).Return(nil)
	mockTaskRepo.On("UpdateStatus", ctx, "task-1", domain.TaskStatusFailed).Return(nil)
	mockTaskRepo.On("SetCompletedAt", ctx, "task-1", mock.AnythingOfType("time.Time")).Return(nil)

	err = handler.HandleError(ctx, task, "worker-1", taskError)
	assert.NoError(t, err)

	mockTaskRepo.AssertExpectations(t)
	mockWorkRecordRepo.AssertExpectations(t)
	mockStateManager.AssertExpectations(t)
}

func TestErrorHandler_ReassignStrategy(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)
	mockStateManager := new(MockWorkerStateManager)

	handler, err := NewErrorHandler(ErrorHandlerConfig{
		TaskRepo:       mockTaskRepo,
		WorkRecordRepo: mockWorkRecordRepo,
		StateManager:   mockStateManager,
		Logger:         logger,
		MaxRetries:     3,
	})
	assert.NoError(t, err)

	task := &domain.Task{
		ID:            "task-1",
		UserID:        "user-1",
		TemplateID:    "template-1",
		Status:        domain.TaskStatusRunning,
		ErrorHandling: domain.ErrorHandlingReassign,
		RetryCount:    0,
	}

	taskError := &TaskError{
		Code:    string(ErrorTypeExecutionError),
		Message: "execution failed",
	}

	// Mock expectations for reassign
	mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{
		{
			ID:        "record-1",
			WorkerID:  "worker-1",
			TaskID:    "task-1",
			Status:    domain.TaskStatusRunning,
			StartTime: time.Now().Add(-5 * time.Minute),
		},
	}, nil)
	mockWorkRecordRepo.On("UpdateStatus", ctx, "record-1", domain.TaskStatusFailed).Return(nil)
	mockWorkRecordRepo.On("UpdateEndTime", ctx, "record-1", mock.AnythingOfType("time.Time"), mock.AnythingOfType("int")).Return(nil)
	mockStateManager.On("SetState", ctx, "worker-1", domain.WorkerStatusIdle).Return(nil)
	mockTaskRepo.On("IncrementRetryCount", ctx, "task-1").Return(nil)
	mockTaskRepo.On("UpdateStatus", ctx, "task-1", domain.TaskStatusPending).Return(nil)
	mockTaskRepo.On("UpdateAssignedWorkers", ctx, "task-1", []string{}).Return(nil)

	err = handler.HandleError(ctx, task, "worker-1", taskError)
	assert.NoError(t, err)

	mockTaskRepo.AssertExpectations(t)
	mockWorkRecordRepo.AssertExpectations(t)
	mockStateManager.AssertExpectations(t)
}
