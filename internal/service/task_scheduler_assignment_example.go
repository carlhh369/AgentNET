package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ExampleTaskSchedulingAndAssignment demonstrates the complete task scheduling and assignment flow
func ExampleTaskSchedulingAndAssignment(
	db *gorm.DB,
	kafkaClient *kafka.KafkaClient,
	redisClient *redis.RedisClient,
	logger *zap.Logger,
) error {
	ctx := context.Background()

	// 1. Initialize repositories
	// Note: These should be imported from internal/repository package
	// taskRepo := repository.NewTaskRepository(db)
	// workerRepo := repository.NewWorkerRepository(db)
	// For this example, we assume they are passed as parameters
	var taskRepo domain.TaskRepository
	var workerRepo domain.WorkerRepository

	// 2. Initialize worker state manager
	stateManager := NewWorkerStateManager(redisClient, workerRepo, logger)

	// 3. Initialize capability matcher
	capabilityMatcher := NewTagBasedMatcher()

	// 4. Initialize task template registry
	templateRegistry := NewTaskTemplateRegistry()

	// Register a sample template
	sampleTemplate := &domain.TaskTemplate{
		TemplateID:       "data-processing",
		Name:             "Data Processing Task",
		RequiredTags:     []string{"python", "data-processing"},
		WorkerRedundancy: 2, // Assign to 2 workers for redundancy
		Timeout:          3600,
		ErrorHandling:    domain.ErrorHandlingRetry,
	}
	if err := templateRegistry.Register(sampleTemplate); err != nil {
		return fmt.Errorf("failed to register template: %w", err)
	}

	// 5. Initialize task queue
	taskQueue := NewTaskQueue(kafkaClient, logger)

	// 6. Initialize worker connection manager
	connectionManager := NewWorkerConnectionManager(
		workerRepo,
		logger,
		30*time.Second, // heartbeat interval
		90*time.Second, // heartbeat timeout
	)

	// 7. Initialize task assignment service
	assignmentService := NewTaskAssignmentService(
		connectionManager,
		taskRepo,
		nil, // executionMonitor - would be initialized in real usage
		logger,
	)

	// 8. Initialize scheduling strategy
	strategy := NewLoadBalancingStrategy(stateManager, logger)

	// 9. Initialize task scheduler
	scheduler, err := NewTaskScheduler(TaskSchedulerConfig{
		Strategy:          strategy,
		StateManager:      stateManager,
		CapabilityMatcher: capabilityMatcher,
		TaskRepo:          taskRepo,
		TaskQueue:         taskQueue,
		TemplateRegistry:  templateRegistry,
		AssignmentService: assignmentService,
		Logger:            logger,
	})
	if err != nil {
		return fmt.Errorf("failed to create task scheduler: %w", err)
	}

	// 10. Start the scheduler (begins consuming from Kafka)
	go func() {
		if err := scheduler.Start(ctx); err != nil {
			logger.Error("Scheduler stopped with error", zap.Error(err))
		}
	}()

	// 11. Create and submit a task
	task := &domain.Task{
		ID:         "task-001",
		UserID:     "user-123",
		TemplateID: "data-processing",
		Status:     domain.TaskStatusPending,
		Parameters: domain.JSONB{
			"input_file":  "data.csv",
			"output_file": "result.json",
		},
		Priority:  5,
		Timeout:   3600,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save task to database
	if err := taskRepo.Create(ctx, task); err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	// 12. Schedule the task
	// This will:
	// - Get task template
	// - Find idle workers
	// - Match worker capabilities with task requirements
	// - Select optimal workers using scheduling strategy
	// - Update task status to SCHEDULED
	// - Update worker states to BUSY
	// - Send task to workers via WebSocket
	// - Update task status to RUNNING
	result, err := scheduler.Schedule(ctx, task)
	if err != nil {
		logger.Error("Failed to schedule task", zap.Error(err))
		return err
	}

	logger.Info("Task scheduling result",
		zap.String("task_id", result.TaskID),
		zap.Strings("assigned_workers", result.AssignedWorkers),
		zap.String("status", result.Status),
	)

	// 13. Alternative: Enqueue task for async processing
	// If no workers are available, the task will be queued
	// The scheduler's Kafka consumer will pick it up when workers become available
	if err := taskQueue.Enqueue(ctx, task); err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	logger.Info("Task enqueued for async processing",
		zap.String("task_id", task.ID),
	)

	return nil
}

// ExampleKafkaConsumerFlow demonstrates how the Kafka consumer processes tasks
func ExampleKafkaConsumerFlow() {
	// When the scheduler starts, it begins consuming from Kafka:
	//
	// 1. Kafka consumer reads task from queue
	// 2. Task is deserialized from JSON
	// 3. TaskHandler is called with the task
	// 4. TaskHandler calls scheduler.Schedule(ctx, task)
	// 5. Scheduler performs capability matching and worker selection
	// 6. Task is assigned to workers via WebSocket
	// 7. Task status is updated to RUNNING
	// 8. Kafka message is committed
	//
	// This flow ensures:
	// - Tasks are processed asynchronously
	// - Multiple scheduler instances can consume from the same queue
	// - Failed tasks can be retried
	// - Load is distributed across scheduler instances
}

// ExampleWorkerRedundancy demonstrates how worker redundancy works
func ExampleWorkerRedundancy() {
	// When a task template specifies WorkerRedundancy > 1:
	//
	// 1. Scheduler finds all workers matching task requirements
	// 2. Scheduling strategy selects N workers (where N = WorkerRedundancy)
	// 3. Task is assigned to all N workers simultaneously
	// 4. Each worker receives the same task via WebSocket
	// 5. All workers execute the task independently
	// 6. Results from all workers are collected
	// 7. Results are aggregated (handled by ResultAggregator in task 13)
	//
	// Benefits:
	// - Fault tolerance: If one worker fails, others can complete the task
	// - Result validation: Multiple results can be compared for accuracy
	// - Load distribution: Work is spread across multiple workers
}

// ExampleSwitchingSchedulingStrategies demonstrates switching between different scheduling strategies
func ExampleSwitchingSchedulingStrategies(
	scheduler TaskScheduler,
	stateManager WorkerStateManager,
	logger *zap.Logger,
) {
	// Round Robin Strategy
	// - Distributes tasks evenly across workers
	// - Simple and fair distribution
	roundRobin := NewRoundRobinStrategy(logger)
	scheduler.SetStrategy(roundRobin)

	// Load Balancing Strategy
	// - Considers current worker load
	// - Assigns tasks to least busy workers
	loadBalancing := NewLoadBalancingStrategy(stateManager, logger)
	scheduler.SetStrategy(loadBalancing)

	// Priority Based Strategy
	// - Considers task priority
	// - High priority tasks get best workers
	priorityBased := NewPriorityBasedStrategy(stateManager, logger)
	scheduler.SetStrategy(priorityBased)
}
