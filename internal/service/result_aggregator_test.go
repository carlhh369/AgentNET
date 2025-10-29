package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNewResultAggregator(t *testing.T) {
	logger := zap.NewNop()
	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)

	t.Run("successful creation", func(t *testing.T) {
		aggregator, err := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		assert.NoError(t, err)
		assert.NotNil(t, aggregator)
	})

	t.Run("nil task repository", func(t *testing.T) {
		aggregator, err := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       nil,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		assert.Error(t, err)
		assert.Nil(t, aggregator)
		assert.Contains(t, err.Error(), "task repository cannot be nil")
	})

	t.Run("nil work record repository", func(t *testing.T) {
		aggregator, err := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: nil,
			Logger:         logger,
		})

		assert.Error(t, err)
		assert.Nil(t, aggregator)
		assert.Contains(t, err.Error(), "work record repository cannot be nil")
	})

	t.Run("nil logger", func(t *testing.T) {
		aggregator, err := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         nil,
		})

		assert.Error(t, err)
		assert.Nil(t, aggregator)
		assert.Contains(t, err.Error(), "logger cannot be nil")
	})
}

func TestAddResult(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	t.Run("add result for single worker task", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-1",
			AssignedWorkers: []string{"worker-1"},
		}

		workRecord := &domain.WorkRecord{
			ID:            "record-1",
			WorkerID:      "worker-1",
			TaskID:        "task-1",
			StartTime:     time.Now().Add(-5 * time.Minute),
			ExecutionTime: 300,
		}

		mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{workRecord}, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		result := map[string]interface{}{
			"status":  "success",
			"message": "Task completed",
		}

		err := aggregator.AddResult(ctx, "task-1", "worker-1", result)

		assert.NoError(t, err)
		mockTaskRepo.AssertExpectations(t)
		mockWorkRecordRepo.AssertExpectations(t)
	})

	t.Run("add result for multiple worker task", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-2",
			AssignedWorkers: []string{"worker-1", "worker-2", "worker-3"},
		}

		workRecords := []*domain.WorkRecord{
			{ID: "record-1", WorkerID: "worker-1", TaskID: "task-2", ExecutionTime: 300},
			{ID: "record-2", WorkerID: "worker-2", TaskID: "task-2", ExecutionTime: 250},
		}

		mockTaskRepo.On("FindByID", ctx, "task-2").Return(task, nil).Times(2)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-2").Return(workRecords, nil).Times(2)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add first result
		result1 := map[string]interface{}{"worker": "worker-1", "data": "result1"}
		err := aggregator.AddResult(ctx, "task-2", "worker-1", result1)
		assert.NoError(t, err)

		// Add second result
		result2 := map[string]interface{}{"worker": "worker-2", "data": "result2"}
		err = aggregator.AddResult(ctx, "task-2", "worker-2", result2)
		assert.NoError(t, err)

		mockTaskRepo.AssertExpectations(t)
		mockWorkRecordRepo.AssertExpectations(t)
	})

	t.Run("worker not assigned to task", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-3",
			AssignedWorkers: []string{"worker-1"},
		}

		mockTaskRepo.On("FindByID", ctx, "task-3").Return(task, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		result := map[string]interface{}{"data": "result"}
		err := aggregator.AddResult(ctx, "task-3", "worker-2", result)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "is not assigned to task")
		mockTaskRepo.AssertExpectations(t)
	})
}

func TestIsComplete(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	t.Run("task is complete - single worker", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-1",
			AssignedWorkers: []string{"worker-1"},
		}

		workRecord := &domain.WorkRecord{
			ID:            "record-1",
			WorkerID:      "worker-1",
			TaskID:        "task-1",
			ExecutionTime: 300,
		}

		mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil).Times(2)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{workRecord}, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add result
		result := map[string]interface{}{"data": "result"}
		_ = aggregator.AddResult(ctx, "task-1", "worker-1", result)

		// Check completion
		isComplete, err := aggregator.IsComplete(ctx, "task-1")

		assert.NoError(t, err)
		assert.True(t, isComplete)
		mockTaskRepo.AssertExpectations(t)
	})

	t.Run("task is incomplete - waiting for more workers", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-2",
			AssignedWorkers: []string{"worker-1", "worker-2", "worker-3"},
		}

		workRecords := []*domain.WorkRecord{
			{ID: "record-1", WorkerID: "worker-1", TaskID: "task-2", ExecutionTime: 300},
		}

		mockTaskRepo.On("FindByID", ctx, "task-2").Return(task, nil).Times(2)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-2").Return(workRecords, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add only one result
		result := map[string]interface{}{"data": "result"}
		_ = aggregator.AddResult(ctx, "task-2", "worker-1", result)

		// Check completion
		isComplete, err := aggregator.IsComplete(ctx, "task-2")

		assert.NoError(t, err)
		assert.False(t, isComplete)
		mockTaskRepo.AssertExpectations(t)
	})

	t.Run("task has no assigned workers", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-3",
			AssignedWorkers: []string{},
		}

		mockTaskRepo.On("FindByID", ctx, "task-3").Return(task, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		isComplete, err := aggregator.IsComplete(ctx, "task-3")

		assert.NoError(t, err)
		assert.False(t, isComplete)
		mockTaskRepo.AssertExpectations(t)
	})
}

func TestAggregate(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	t.Run("aggregate single worker result", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-1",
			AssignedWorkers: []string{"worker-1"},
		}

		workRecord := &domain.WorkRecord{
			ID:            "record-1",
			WorkerID:      "worker-1",
			TaskID:        "task-1",
			ExecutionTime: 300,
		}

		mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil).Times(2)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{workRecord}, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add result
		result := map[string]interface{}{"status": "success", "data": "result1"}
		_ = aggregator.AddResult(ctx, "task-1", "worker-1", result)

		// Aggregate
		aggregated, err := aggregator.Aggregate(ctx, "task-1")

		assert.NoError(t, err)
		assert.NotNil(t, aggregated)
		assert.Equal(t, "task-1", aggregated.TaskID)
		assert.Len(t, aggregated.Results, 1)
		assert.Equal(t, "worker-1", aggregated.Results[0].WorkerID)
		assert.Equal(t, 300, aggregated.Results[0].ExecutionTime)
		assert.NotNil(t, aggregated.AggregatedOutput)
		mockTaskRepo.AssertExpectations(t)
	})

	t.Run("aggregate multiple worker results", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-2",
			AssignedWorkers: []string{"worker-1", "worker-2"},
		}

		workRecords := []*domain.WorkRecord{
			{ID: "record-1", WorkerID: "worker-1", TaskID: "task-2", ExecutionTime: 300},
			{ID: "record-2", WorkerID: "worker-2", TaskID: "task-2", ExecutionTime: 250},
		}

		mockTaskRepo.On("FindByID", ctx, "task-2").Return(task, nil).Times(3)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-2").Return(workRecords, nil).Times(2)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add results
		result1 := map[string]interface{}{"worker": "worker-1", "data": "result1"}
		_ = aggregator.AddResult(ctx, "task-2", "worker-1", result1)

		result2 := map[string]interface{}{"worker": "worker-2", "data": "result2"}
		_ = aggregator.AddResult(ctx, "task-2", "worker-2", result2)

		// Aggregate
		aggregated, err := aggregator.Aggregate(ctx, "task-2")

		assert.NoError(t, err)
		assert.NotNil(t, aggregated)
		assert.Equal(t, "task-2", aggregated.TaskID)
		assert.Len(t, aggregated.Results, 2)
		assert.NotNil(t, aggregated.AggregatedOutput)
		assert.Equal(t, 2, aggregated.AggregatedOutput["worker_count"])
		assert.Equal(t, 550, aggregated.AggregatedOutput["total_execution_time"])
		assert.Equal(t, 275, aggregated.AggregatedOutput["average_execution_time"])
		mockTaskRepo.AssertExpectations(t)
	})

	t.Run("cannot aggregate incomplete results", func(t *testing.T) {
		mockTaskRepo := new(MockTaskRepository)
		mockWorkRecordRepo := new(MockWorkRecordRepository)

		task := &domain.Task{
			ID:              "task-3",
			AssignedWorkers: []string{"worker-1", "worker-2"},
		}

		workRecords := []*domain.WorkRecord{
			{ID: "record-1", WorkerID: "worker-1", TaskID: "task-3", ExecutionTime: 300},
		}

		mockTaskRepo.On("FindByID", ctx, "task-3").Return(task, nil).Times(2)
		mockWorkRecordRepo.On("FindByTaskID", ctx, "task-3").Return(workRecords, nil)

		aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
			TaskRepo:       mockTaskRepo,
			WorkRecordRepo: mockWorkRecordRepo,
			Logger:         logger,
		})

		// Add only one result
		result := map[string]interface{}{"data": "result"}
		_ = aggregator.AddResult(ctx, "task-3", "worker-1", result)

		// Try to aggregate
		aggregated, err := aggregator.Aggregate(ctx, "task-3")

		assert.Error(t, err)
		assert.Nil(t, aggregated)
		assert.Contains(t, err.Error(), "not all results have been collected")
		mockTaskRepo.AssertExpectations(t)
	})
}

func TestClear(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockWorkRecordRepo := new(MockWorkRecordRepository)

	task := &domain.Task{
		ID:              "task-1",
		AssignedWorkers: []string{"worker-1"},
	}

	workRecord := &domain.WorkRecord{
		ID:            "record-1",
		WorkerID:      "worker-1",
		TaskID:        "task-1",
		ExecutionTime: 300,
	}

	mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil).Times(2)
	mockWorkRecordRepo.On("FindByTaskID", ctx, "task-1").Return([]*domain.WorkRecord{workRecord}, nil)

	aggregator, _ := NewResultAggregator(ResultAggregatorConfig{
		TaskRepo:       mockTaskRepo,
		WorkRecordRepo: mockWorkRecordRepo,
		Logger:         logger,
	})

	// Add result
	result := map[string]interface{}{"data": "result"}
	_ = aggregator.AddResult(ctx, "task-1", "worker-1", result)

	// Verify result exists
	isComplete, _ := aggregator.IsComplete(ctx, "task-1")
	assert.True(t, isComplete)

	// Clear results
	err := aggregator.Clear(ctx, "task-1")
	assert.NoError(t, err)

	// Verify results are cleared
	mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil)
	isComplete, _ = aggregator.IsComplete(ctx, "task-1")
	assert.False(t, isComplete)
}
