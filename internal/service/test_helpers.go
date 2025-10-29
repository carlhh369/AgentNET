package service

import (
	"context"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/mock"
)

// MockTaskRepository is a mock implementation of TaskRepository
type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) Create(ctx context.Context, task *domain.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockTaskRepository) UpdateStatus(ctx context.Context, taskID string, status domain.TaskStatus) error {
	args := m.Called(ctx, taskID, status)
	return args.Error(0)
}

func (m *MockTaskRepository) SaveResult(ctx context.Context, taskID string, result domain.JSONB) error {
	args := m.Called(ctx, taskID, result)
	return args.Error(0)
}

func (m *MockTaskRepository) FindByID(ctx context.Context, taskID string) (*domain.Task, error) {
	args := m.Called(ctx, taskID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *MockTaskRepository) FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Task, error) {
	args := m.Called(ctx, userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Task), args.Error(1)
}

func (m *MockTaskRepository) UpdateAssignedWorkers(ctx context.Context, taskID string, workerIDs []string) error {
	args := m.Called(ctx, taskID, workerIDs)
	return args.Error(0)
}

func (m *MockTaskRepository) IncrementRetryCount(ctx context.Context, taskID string) error {
	args := m.Called(ctx, taskID)
	return args.Error(0)
}

func (m *MockTaskRepository) SetCompletedAt(ctx context.Context, taskID string, completedAt time.Time) error {
	args := m.Called(ctx, taskID, completedAt)
	return args.Error(0)
}

// MockWorkRecordRepository is a mock implementation of WorkRecordRepository
type MockWorkRecordRepository struct {
	mock.Mock
}

func (m *MockWorkRecordRepository) Create(ctx context.Context, record *domain.WorkRecord) error {
	args := m.Called(ctx, record)
	return args.Error(0)
}

func (m *MockWorkRecordRepository) FindByWorkerID(ctx context.Context, workerID string, limit, offset int) ([]*domain.WorkRecord, error) {
	args := m.Called(ctx, workerID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WorkRecord), args.Error(1)
}

func (m *MockWorkRecordRepository) FindByTaskID(ctx context.Context, taskID string) ([]*domain.WorkRecord, error) {
	args := m.Called(ctx, taskID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WorkRecord), args.Error(1)
}

func (m *MockWorkRecordRepository) UpdateEndTime(ctx context.Context, recordID string, endTime time.Time, executionTime int) error {
	args := m.Called(ctx, recordID, endTime, executionTime)
	return args.Error(0)
}

func (m *MockWorkRecordRepository) UpdateStatus(ctx context.Context, recordID string, status domain.TaskStatus) error {
	args := m.Called(ctx, recordID, status)
	return args.Error(0)
}

func (m *MockWorkRecordRepository) GetWorkerStats(ctx context.Context, workerID string, startTime, endTime time.Time) (*domain.WorkerStats, error) {
	args := m.Called(ctx, workerID, startTime, endTime)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WorkerStats), args.Error(1)
}

// MockWorkerStateManager is a mock implementation of WorkerStateManager
type MockWorkerStateManager struct {
	mock.Mock
}

func (m *MockWorkerStateManager) GetState(ctx context.Context, workerID string) (*WorkerState, error) {
	args := m.Called(ctx, workerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkerState), args.Error(1)
}

func (m *MockWorkerStateManager) SetState(ctx context.Context, workerID string, status domain.WorkerStatus) error {
	args := m.Called(ctx, workerID, status)
	return args.Error(0)
}

func (m *MockWorkerStateManager) SetStateWithTask(ctx context.Context, workerID string, status domain.WorkerStatus, taskID string) error {
	args := m.Called(ctx, workerID, status, taskID)
	return args.Error(0)
}

func (m *MockWorkerStateManager) GetAvailableWorkers(ctx context.Context, capabilities *WorkerCapabilities) ([]string, error) {
	args := m.Called(ctx, capabilities)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockWorkerStateManager) GetWorkersByStatus(ctx context.Context, status domain.WorkerStatus) ([]string, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockWorkerStateManager) RefreshWorkerState(ctx context.Context, workerID string) error {
	args := m.Called(ctx, workerID)
	return args.Error(0)
}

func (m *MockWorkerStateManager) RemoveWorkerState(ctx context.Context, workerID string) error {
	args := m.Called(ctx, workerID)
	return args.Error(0)
}
