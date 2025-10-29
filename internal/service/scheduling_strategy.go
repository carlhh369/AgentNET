package service

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// SchedulingStrategy defines the interface for task scheduling strategies
type SchedulingStrategy interface {
	// SelectWorkers selects the best workers for a task
	SelectWorkers(
		ctx context.Context,
		task *domain.Task,
		availableWorkers []*WorkerState,
		count int,
	) ([]string, error)
	
	// Name returns the name of the strategy
	Name() string
}

// RoundRobinStrategy implements round-robin worker selection
type RoundRobinStrategy struct {
	mu      sync.Mutex
	counter int
	logger  *zap.Logger
}

// NewRoundRobinStrategy creates a new round-robin strategy
func NewRoundRobinStrategy(logger *zap.Logger) SchedulingStrategy {
	return &RoundRobinStrategy{
		counter: 0,
		logger:  logger,
	}
}

// Name returns the name of the strategy
func (s *RoundRobinStrategy) Name() string {
	return "round-robin"
}

// SelectWorkers selects workers using round-robin algorithm
func (s *RoundRobinStrategy) SelectWorkers(
	ctx context.Context,
	task *domain.Task,
	availableWorkers []*WorkerState,
	count int,
) ([]string, error) {
	if len(availableWorkers) == 0 {
		return nil, fmt.Errorf("no available workers")
	}
	
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}
	
	// If requesting more workers than available, return all available
	if count > len(availableWorkers) {
		s.logger.Warn("Requested more workers than available",
			zap.Int("requested", count),
			zap.Int("available", len(availableWorkers)),
		)
		count = len(availableWorkers)
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	selectedWorkers := make([]string, 0, count)
	workersLen := len(availableWorkers)
	
	for i := 0; i < count; i++ {
		// Select worker using round-robin
		workerIndex := (s.counter + i) % workersLen
		selectedWorkers = append(selectedWorkers, availableWorkers[workerIndex].WorkerID)
	}
	
	// Update counter for next selection
	s.counter = (s.counter + count) % workersLen
	
	s.logger.Debug("Workers selected using round-robin",
		zap.String("task_id", task.ID),
		zap.Strings("workers", selectedWorkers),
	)
	
	return selectedWorkers, nil
}

// LoadBalancingStrategy implements load-based worker selection
type LoadBalancingStrategy struct {
	stateManager WorkerStateManager
	logger       *zap.Logger
}

// NewLoadBalancingStrategy creates a new load balancing strategy
func NewLoadBalancingStrategy(stateManager WorkerStateManager, logger *zap.Logger) SchedulingStrategy {
	return &LoadBalancingStrategy{
		stateManager: stateManager,
		logger:       logger,
	}
}

// Name returns the name of the strategy
func (s *LoadBalancingStrategy) Name() string {
	return "load-balancing"
}

// SelectWorkers selects workers with the least load
func (s *LoadBalancingStrategy) SelectWorkers(
	ctx context.Context,
	task *domain.Task,
	availableWorkers []*WorkerState,
	count int,
) ([]string, error) {
	if len(availableWorkers) == 0 {
		return nil, fmt.Errorf("no available workers")
	}
	
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}
	
	// If requesting more workers than available, return all available
	if count > len(availableWorkers) {
		s.logger.Warn("Requested more workers than available",
			zap.Int("requested", count),
			zap.Int("available", len(availableWorkers)),
		)
		count = len(availableWorkers)
	}
	
	// For load balancing, we prioritize workers that have been idle longest
	// Sort workers by last heartbeat (oldest first = idle longest)
	type workerWithScore struct {
		workerID string
		score    time.Duration
	}
	
	scoredWorkers := make([]workerWithScore, 0, len(availableWorkers))
	now := time.Now()
	
	for _, worker := range availableWorkers {
		// Calculate idle time (time since last heartbeat)
		idleTime := now.Sub(worker.LastHeartbeat)
		scoredWorkers = append(scoredWorkers, workerWithScore{
			workerID: worker.WorkerID,
			score:    idleTime,
		})
	}
	
	// Sort by score (longest idle time first)
	// Simple bubble sort for small arrays
	for i := 0; i < len(scoredWorkers)-1; i++ {
		for j := 0; j < len(scoredWorkers)-i-1; j++ {
			if scoredWorkers[j].score < scoredWorkers[j+1].score {
				scoredWorkers[j], scoredWorkers[j+1] = scoredWorkers[j+1], scoredWorkers[j]
			}
		}
	}
	
	// Select top N workers
	selectedWorkers := make([]string, 0, count)
	for i := 0; i < count && i < len(scoredWorkers); i++ {
		selectedWorkers = append(selectedWorkers, scoredWorkers[i].workerID)
	}
	
	s.logger.Debug("Workers selected using load balancing",
		zap.String("task_id", task.ID),
		zap.Strings("workers", selectedWorkers),
	)
	
	return selectedWorkers, nil
}

// PriorityBasedStrategy implements priority-based worker selection
type PriorityBasedStrategy struct {
	stateManager WorkerStateManager
	logger       *zap.Logger
}

// NewPriorityBasedStrategy creates a new priority-based strategy
func NewPriorityBasedStrategy(stateManager WorkerStateManager, logger *zap.Logger) SchedulingStrategy {
	return &PriorityBasedStrategy{
		stateManager: stateManager,
		logger:       logger,
	}
}

// Name returns the name of the strategy
func (s *PriorityBasedStrategy) Name() string {
	return "priority-based"
}

// SelectWorkers selects workers based on task priority and worker capabilities
func (s *PriorityBasedStrategy) SelectWorkers(
	ctx context.Context,
	task *domain.Task,
	availableWorkers []*WorkerState,
	count int,
) ([]string, error) {
	if len(availableWorkers) == 0 {
		return nil, fmt.Errorf("no available workers")
	}
	
	if count <= 0 {
		return nil, fmt.Errorf("count must be positive")
	}
	
	// If requesting more workers than available, return all available
	if count > len(availableWorkers) {
		s.logger.Warn("Requested more workers than available",
			zap.Int("requested", count),
			zap.Int("available", len(availableWorkers)),
		)
		count = len(availableWorkers)
	}
	
	// Score workers based on:
	// 1. Number of matching capabilities (more is better)
	// 2. Idle time (longer is better for high priority tasks)
	// 3. Random factor for tie-breaking
	
	type workerWithScore struct {
		workerID string
		score    float64
	}
	
	scoredWorkers := make([]workerWithScore, 0, len(availableWorkers))
	now := time.Now()
	
	for _, worker := range availableWorkers {
		score := 0.0
		
		// Factor 1: Capability match count (0-100 points)
		if worker.Capabilities != nil {
			capabilityScore := float64(len(worker.Capabilities.Tags)) * 10.0
			if capabilityScore > 100.0 {
				capabilityScore = 100.0
			}
			score += capabilityScore
		}
		
		// Factor 2: Idle time (0-50 points)
		// For high priority tasks, prefer workers that have been idle longer
		idleTime := now.Sub(worker.LastHeartbeat)
		idleScore := float64(idleTime.Minutes())
		if idleScore > 50.0 {
			idleScore = 50.0
		}
		
		// Weight idle time by task priority
		priorityWeight := 1.0 + (float64(task.Priority) / 10.0)
		score += idleScore * priorityWeight
		
		// Factor 3: Random factor for tie-breaking (0-10 points)
		score += rand.Float64() * 10.0
		
		scoredWorkers = append(scoredWorkers, workerWithScore{
			workerID: worker.WorkerID,
			score:    score,
		})
	}
	
	// Sort by score (highest first)
	for i := 0; i < len(scoredWorkers)-1; i++ {
		for j := 0; j < len(scoredWorkers)-i-1; j++ {
			if scoredWorkers[j].score < scoredWorkers[j+1].score {
				scoredWorkers[j], scoredWorkers[j+1] = scoredWorkers[j+1], scoredWorkers[j]
			}
		}
	}
	
	// Select top N workers
	selectedWorkers := make([]string, 0, count)
	for i := 0; i < count && i < len(scoredWorkers); i++ {
		selectedWorkers = append(selectedWorkers, scoredWorkers[i].workerID)
	}
	
	s.logger.Debug("Workers selected using priority-based strategy",
		zap.String("task_id", task.ID),
		zap.Int("task_priority", task.Priority),
		zap.Strings("workers", selectedWorkers),
	)
	
	return selectedWorkers, nil
}
