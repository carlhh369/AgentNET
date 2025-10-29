package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestRoundRobinStrategy_SelectWorkers(t *testing.T) {
	logger := zap.NewNop()
	strategy := NewRoundRobinStrategy(logger)
	ctx := context.Background()

	task := &domain.Task{
		ID:         "task-1",
		TemplateID: "template-1",
		Priority:   5,
	}

	workers := []*WorkerState{
		{WorkerID: "worker-1", Status: domain.WorkerStatusIdle},
		{WorkerID: "worker-2", Status: domain.WorkerStatusIdle},
		{WorkerID: "worker-3", Status: domain.WorkerStatusIdle},
	}

	tests := []struct {
		name          string
		count         int
		expectedCount int
		expectError   bool
	}{
		{
			name:          "Select one worker",
			count:         1,
			expectedCount: 1,
			expectError:   false,
		},
		{
			name:          "Select two workers",
			count:         2,
			expectedCount: 2,
			expectError:   false,
		},
		{
			name:          "Select all workers",
			count:         3,
			expectedCount: 3,
			expectError:   false,
		},
		{
			name:          "Request more than available",
			count:         5,
			expectedCount: 3,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selected, err := strategy.SelectWorkers(ctx, task, workers, tt.count)
			
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCount, len(selected))
			}
		})
	}
}

func TestLoadBalancingStrategy_SelectWorkers(t *testing.T) {
	logger := zap.NewNop()
	strategy := NewLoadBalancingStrategy(nil, logger)
	ctx := context.Background()

	task := &domain.Task{
		ID:         "task-1",
		TemplateID: "template-1",
	}

	now := time.Now()
	workers := []*WorkerState{
		{WorkerID: "worker-1", Status: domain.WorkerStatusIdle, LastHeartbeat: now.Add(-10 * time.Minute)},
		{WorkerID: "worker-2", Status: domain.WorkerStatusIdle, LastHeartbeat: now.Add(-5 * time.Minute)},
		{WorkerID: "worker-3", Status: domain.WorkerStatusIdle, LastHeartbeat: now.Add(-1 * time.Minute)},
	}

	selected, err := strategy.SelectWorkers(ctx, task, workers, 2)
	
	assert.NoError(t, err)
	assert.Equal(t, 2, len(selected))
	// Should select workers with longest idle time first
	assert.Equal(t, "worker-1", selected[0])
	assert.Equal(t, "worker-2", selected[1])
}

func TestPriorityBasedStrategy_SelectWorkers(t *testing.T) {
	logger := zap.NewNop()
	strategy := NewPriorityBasedStrategy(nil, logger)
	ctx := context.Background()

	task := &domain.Task{
		ID:         "task-1",
		TemplateID: "template-1",
		Priority:   10,
	}

	now := time.Now()
	workers := []*WorkerState{
		{
			WorkerID:      "worker-1",
			Status:        domain.WorkerStatusIdle,
			LastHeartbeat: now.Add(-5 * time.Minute),
			Capabilities: &WorkerCapabilities{
				Tags: []string{"python", "ml"},
			},
		},
		{
			WorkerID:      "worker-2",
			Status:        domain.WorkerStatusIdle,
			LastHeartbeat: now.Add(-2 * time.Minute),
			Capabilities: &WorkerCapabilities{
				Tags: []string{"python"},
			},
		},
	}

	selected, err := strategy.SelectWorkers(ctx, task, workers, 1)
	
	assert.NoError(t, err)
	assert.Equal(t, 1, len(selected))
}

func TestSchedulingStrategy_ErrorCases(t *testing.T) {
	logger := zap.NewNop()
	strategy := NewRoundRobinStrategy(logger)
	ctx := context.Background()

	task := &domain.Task{
		ID: "task-1",
	}

	tests := []struct {
		name        string
		workers     []*WorkerState
		count       int
		expectError bool
	}{
		{
			name:        "No workers available",
			workers:     []*WorkerState{},
			count:       1,
			expectError: true,
		},
		{
			name: "Invalid count (zero)",
			workers: []*WorkerState{
				{WorkerID: "worker-1"},
			},
			count:       0,
			expectError: true,
		},
		{
			name: "Invalid count (negative)",
			workers: []*WorkerState{
				{WorkerID: "worker-1"},
			},
			count:       -1,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := strategy.SelectWorkers(ctx, task, tt.workers, tt.count)
			
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
