package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// TaskScheduler defines the interface for task scheduling
type TaskScheduler interface {
	// Schedule schedules a task for execution
	Schedule(ctx context.Context, task *domain.Task) (*ScheduleResult, error)
	
	// SetStrategy sets the scheduling strategy
	SetStrategy(strategy SchedulingStrategy) error
	
	// GetStrategy returns the current scheduling strategy
	GetStrategy() SchedulingStrategy
	
	// Start starts the scheduler (begins consuming from task queue)
	Start(ctx context.Context) error
	
	// Stop stops the scheduler
	Stop() error
}

// ScheduleResult represents the result of task scheduling
type ScheduleResult struct {
	TaskID          string   `json:"task_id"`
	AssignedWorkers []string `json:"assigned_workers"`
	ScheduledAt     string   `json:"scheduled_at"`
	Status          string   `json:"status"`
}

// taskScheduler implements TaskScheduler
type taskScheduler struct {
	mu                sync.RWMutex
	strategy          SchedulingStrategy
	stateManager      WorkerStateManager
	capabilityMatcher CapabilityMatcher
	taskRepo          domain.TaskRepository
	taskQueue         TaskQueue
	templateRegistry  TaskTemplateRegistry
	assignmentService TaskAssignmentService
	logger            *zap.Logger
	running           bool
	stopChan          chan struct{}
}

// TaskSchedulerConfig holds configuration for task scheduler
type TaskSchedulerConfig struct {
	Strategy          SchedulingStrategy
	StateManager      WorkerStateManager
	CapabilityMatcher CapabilityMatcher
	TaskRepo          domain.TaskRepository
	TaskQueue         TaskQueue
	TemplateRegistry  TaskTemplateRegistry
	AssignmentService TaskAssignmentService
	Logger            *zap.Logger
}

// NewTaskScheduler creates a new task scheduler
func NewTaskScheduler(config TaskSchedulerConfig) (TaskScheduler, error) {
	if config.Strategy == nil {
		return nil, fmt.Errorf("strategy cannot be nil")
	}
	if config.StateManager == nil {
		return nil, fmt.Errorf("state manager cannot be nil")
	}
	if config.CapabilityMatcher == nil {
		return nil, fmt.Errorf("capability matcher cannot be nil")
	}
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.TaskQueue == nil {
		return nil, fmt.Errorf("task queue cannot be nil")
	}
	if config.TemplateRegistry == nil {
		return nil, fmt.Errorf("template registry cannot be nil")
	}
	if config.AssignmentService == nil {
		return nil, fmt.Errorf("assignment service cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}
	
	return &taskScheduler{
		strategy:          config.Strategy,
		stateManager:      config.StateManager,
		capabilityMatcher: config.CapabilityMatcher,
		taskRepo:          config.TaskRepo,
		taskQueue:         config.TaskQueue,
		templateRegistry:  config.TemplateRegistry,
		assignmentService: config.AssignmentService,
		logger:            config.Logger,
		running:           false,
		stopChan:          make(chan struct{}),
	}, nil
}

// Schedule schedules a task for execution
func (s *taskScheduler) Schedule(ctx context.Context, task *domain.Task) (*ScheduleResult, error) {
	if task == nil {
		return nil, fmt.Errorf("task cannot be nil")
	}
	
	s.logger.Info("Scheduling task",
		zap.String("task_id", task.ID),
		zap.String("template_id", task.TemplateID),
		zap.String("user_id", task.UserID),
	)
	
	// Get task template
	template, err := s.templateRegistry.Get(task.TemplateID)
	if err != nil {
		s.logger.Error("Failed to get task template",
			zap.String("task_id", task.ID),
			zap.String("template_id", task.TemplateID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get task template: %w", err)
	}
	
	// Build task requirements from template
	taskRequirements := &TaskRequirements{
		RequiredTags: template.RequiredTags,
	}
	
	// Get all idle workers
	idleWorkerIDs, err := s.stateManager.GetWorkersByStatus(ctx, domain.WorkerStatusIdle)
	if err != nil {
		s.logger.Error("Failed to get idle workers",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get idle workers: %w", err)
	}
	
	if len(idleWorkerIDs) == 0 {
		s.logger.Warn("No idle workers available, task will be queued",
			zap.String("task_id", task.ID),
		)
		
		// Enqueue task for later processing
		if err := s.taskQueue.Enqueue(ctx, task); err != nil {
			return nil, fmt.Errorf("failed to enqueue task: %w", err)
		}
		
		return &ScheduleResult{
			TaskID:          task.ID,
			AssignedWorkers: []string{},
			Status:          "queued",
		}, nil
	}
	
	// Filter workers by capability
	matchedWorkers := make([]*WorkerState, 0)
	for _, workerID := range idleWorkerIDs {
		workerState, err := s.stateManager.GetState(ctx, workerID)
		if err != nil {
			s.logger.Warn("Failed to get worker state",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			continue
		}
		
		// Match worker capabilities with task requirements
		matchResult, err := s.capabilityMatcher.Match(ctx, taskRequirements, workerState.Capabilities)
		if err != nil {
			s.logger.Warn("Failed to match worker capabilities",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			continue
		}
		
		if matchResult.Matched {
			matchedWorkers = append(matchedWorkers, workerState)
			s.logger.Debug("Worker matched for task",
				zap.String("task_id", task.ID),
				zap.String("worker_id", workerID),
				zap.Float64("match_score", matchResult.Score),
			)
		}
	}
	
	if len(matchedWorkers) == 0 {
		s.logger.Warn("No workers with matching capabilities, task will be queued",
			zap.String("task_id", task.ID),
			zap.Strings("required_tags", template.RequiredTags),
		)
		
		// Enqueue task for later processing
		if err := s.taskQueue.Enqueue(ctx, task); err != nil {
			return nil, fmt.Errorf("failed to enqueue task: %w", err)
		}
		
		return &ScheduleResult{
			TaskID:          task.ID,
			AssignedWorkers: []string{},
			Status:          "queued",
		}, nil
	}
	
	// Use scheduling strategy to select workers
	workerCount := template.WorkerRedundancy
	if workerCount <= 0 {
		workerCount = 1
	}
	
	selectedWorkerIDs, err := s.strategy.SelectWorkers(ctx, task, matchedWorkers, workerCount)
	if err != nil {
		s.logger.Error("Failed to select workers",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to select workers: %w", err)
	}
	
	// Update task with assigned workers
	if err := s.taskRepo.UpdateAssignedWorkers(ctx, task.ID, selectedWorkerIDs); err != nil {
		s.logger.Error("Failed to update assigned workers",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to update assigned workers: %w", err)
	}
	
	// Update task status to scheduled
	if err := s.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusScheduled); err != nil {
		s.logger.Error("Failed to update task status",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to update task status: %w", err)
	}
	
	// Update worker states to busy
	for _, workerID := range selectedWorkerIDs {
		if err := s.stateManager.SetStateWithTask(ctx, workerID, domain.WorkerStatusBusy, task.ID); err != nil {
			s.logger.Error("Failed to update worker state",
				zap.String("worker_id", workerID),
				zap.String("task_id", task.ID),
				zap.Error(err),
			)
			// Continue with other workers even if one fails
		}
	}
	
	s.logger.Info("Task scheduled successfully",
		zap.String("task_id", task.ID),
		zap.Strings("assigned_workers", selectedWorkerIDs),
		zap.String("strategy", s.strategy.Name()),
	)
	
	// Assign task to workers via WebSocket
	if err := s.assignmentService.AssignTaskToWorkers(ctx, task, selectedWorkerIDs); err != nil {
		s.logger.Error("Failed to assign task to workers",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		// Task is scheduled but assignment failed - it will remain in SCHEDULED state
		// This can be retried or handled by monitoring
		return &ScheduleResult{
			TaskID:          task.ID,
			AssignedWorkers: selectedWorkerIDs,
			Status:          "scheduled",
		}, fmt.Errorf("task scheduled but assignment failed: %w", err)
	}
	
	s.logger.Info("Task assigned to workers successfully",
		zap.String("task_id", task.ID),
		zap.Strings("assigned_workers", selectedWorkerIDs),
	)
	
	return &ScheduleResult{
		TaskID:          task.ID,
		AssignedWorkers: selectedWorkerIDs,
		Status:          "running",
	}, nil
}

// SetStrategy sets the scheduling strategy
func (s *taskScheduler) SetStrategy(strategy SchedulingStrategy) error {
	if strategy == nil {
		return fmt.Errorf("strategy cannot be nil")
	}
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	oldStrategy := s.strategy.Name()
	s.strategy = strategy
	
	s.logger.Info("Scheduling strategy changed",
		zap.String("old_strategy", oldStrategy),
		zap.String("new_strategy", strategy.Name()),
	)
	
	return nil
}

// GetStrategy returns the current scheduling strategy
func (s *taskScheduler) GetStrategy() SchedulingStrategy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.strategy
}

// Start starts the scheduler (begins consuming from task queue)
func (s *taskScheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("scheduler is already running")
	}
	s.running = true
	s.mu.Unlock()
	
	s.logger.Info("Starting task scheduler",
		zap.String("strategy", s.strategy.Name()),
	)
	
	// Start consuming tasks from queue in a goroutine
	go func() {
		taskHandler := func(ctx context.Context, task *domain.Task) error {
			// Schedule the task
			_, err := s.Schedule(ctx, task)
			return err
		}
		
		if err := s.taskQueue.Dequeue(ctx, taskHandler); err != nil {
			s.logger.Error("Task queue consumer stopped with error",
				zap.Error(err),
			)
		}
	}()
	
	// Wait for stop signal
	<-s.stopChan
	
	s.logger.Info("Task scheduler stopped")
	return nil
}

// Stop stops the scheduler
func (s *taskScheduler) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.running {
		return fmt.Errorf("scheduler is not running")
	}
	
	s.logger.Info("Stopping task scheduler")
	
	close(s.stopChan)
	s.running = false
	
	// Close task queue
	if err := s.taskQueue.Close(); err != nil {
		s.logger.Error("Failed to close task queue",
			zap.Error(err),
		)
		return fmt.Errorf("failed to close task queue: %w", err)
	}
	
	return nil
}
