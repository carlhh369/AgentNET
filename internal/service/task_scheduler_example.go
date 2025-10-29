package service

import (
	"context"
	"fmt"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/config"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
	"go.uber.org/zap"
)

// ExampleTaskSchedulerUsage demonstrates how to use the task scheduler
func ExampleTaskSchedulerUsage() {
	// This is an example function showing how to set up and use the task scheduler
	// It is not meant to be executed directly
	
	logger, _ := zap.NewProduction()
	ctx := context.Background()
	
	// 1. Initialize dependencies
	redisClient, _ := redis.NewRedisClient(config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	})
	
	kafkaClient, _ := kafka.NewKafkaClient(config.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "task-queue",
	})
	
	// Assume these are initialized elsewhere
	var workerRepo domain.WorkerRepository
	var taskRepo domain.TaskRepository
	
	// 2. Create worker state manager
	stateManager := NewWorkerStateManager(redisClient, workerRepo, logger)
	
	// 3. Create capability matcher
	capabilityMatcher := NewTagBasedMatcher()
	
	// 4. Create task template registry
	templateRegistry := NewTaskTemplateRegistry()
	
	// Register a sample template
	template := &domain.TaskTemplate{
		TemplateID:       "data-processing",
		Name:             "Data Processing Task",
		RequiredTags:     []string{"python", "data-processing"},
		WorkerRedundancy: 2,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          3600,
	}
	templateRegistry.Register(template)
	
	// 5. Create task queue
	taskQueue := NewTaskQueue(kafkaClient, logger)
	
	// 6. Create scheduling strategy
	// Option 1: Round-robin strategy
	roundRobinStrategy := NewRoundRobinStrategy(logger)
	
	// Option 2: Load balancing strategy
	loadBalancingStrategy := NewLoadBalancingStrategy(stateManager, logger)
	
	// Option 3: Priority-based strategy
	_ = NewPriorityBasedStrategy(stateManager, logger)
	
	// 7. Create task scheduler with chosen strategy
	scheduler, err := NewTaskScheduler(TaskSchedulerConfig{
		Strategy:          roundRobinStrategy, // or loadBalancingStrategy, or priorityStrategy
		StateManager:      stateManager,
		CapabilityMatcher: capabilityMatcher,
		TaskRepo:          taskRepo,
		TaskQueue:         taskQueue,
		TemplateRegistry:  templateRegistry,
		Logger:            logger,
	})
	
	if err != nil {
		logger.Fatal("Failed to create task scheduler", zap.Error(err))
	}
	
	// 8. Schedule a task
	task := &domain.Task{
		ID:         "task-123",
		UserID:     "user-456",
		TemplateID: "data-processing",
		Status:     domain.TaskStatusPending,
		Parameters: domain.JSONB{
			"input_file": "data.csv",
			"output_dir": "/output",
		},
		Priority: 5,
	}
	
	result, err := scheduler.Schedule(ctx, task)
	if err != nil {
		logger.Error("Failed to schedule task", zap.Error(err))
		return
	}
	
	fmt.Printf("Task scheduled: %s, Status: %s, Workers: %v\n",
		result.TaskID, result.Status, result.AssignedWorkers)
	
	// 9. Change scheduling strategy at runtime
	err = scheduler.SetStrategy(loadBalancingStrategy)
	if err != nil {
		logger.Error("Failed to change strategy", zap.Error(err))
	}
	
	// 10. Start the scheduler to consume from task queue
	// This will run in the background and process tasks from the queue
	go func() {
		if err := scheduler.Start(ctx); err != nil {
			logger.Error("Scheduler stopped", zap.Error(err))
		}
	}()
	
	// 11. Stop the scheduler when done
	// defer scheduler.Stop()
}

// ExampleSchedulingStrategies demonstrates the different scheduling strategies
func ExampleSchedulingStrategies() {
	logger, _ := zap.NewProduction()
	ctx := context.Background()
	
	// Sample task and workers
	task := &domain.Task{
		ID:       "task-1",
		Priority: 10,
	}
	
	workers := []*WorkerState{
		{WorkerID: "worker-1", Status: domain.WorkerStatusIdle},
		{WorkerID: "worker-2", Status: domain.WorkerStatusIdle},
		{WorkerID: "worker-3", Status: domain.WorkerStatusIdle},
	}
	
	// 1. Round-robin strategy - distributes tasks evenly
	roundRobin := NewRoundRobinStrategy(logger)
	selected, _ := roundRobin.SelectWorkers(ctx, task, workers, 2)
	fmt.Printf("Round-robin selected: %v\n", selected)
	
	// 2. Load balancing strategy - selects workers with longest idle time
	var stateManager WorkerStateManager // assume initialized
	loadBalancing := NewLoadBalancingStrategy(stateManager, logger)
	selected, _ = loadBalancing.SelectWorkers(ctx, task, workers, 2)
	fmt.Printf("Load balancing selected: %v\n", selected)
	
	// 3. Priority-based strategy - considers task priority and worker capabilities
	priority := NewPriorityBasedStrategy(stateManager, logger)
	selected, _ = priority.SelectWorkers(ctx, task, workers, 2)
	fmt.Printf("Priority-based selected: %v\n", selected)
}

// ExampleTaskQueue demonstrates how to use the task queue
func ExampleTaskQueue() {
	logger, _ := zap.NewProduction()
	ctx := context.Background()
	
	kafkaClient, _ := kafka.NewKafkaClient(config.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   TaskQueueTopic,
	})
	
	taskQueue := NewTaskQueue(kafkaClient, logger)
	
	// Enqueue a task
	task := &domain.Task{
		ID:         "task-1",
		UserID:     "user-1",
		TemplateID: "template-1",
		Status:     domain.TaskStatusPending,
	}
	
	err := taskQueue.Enqueue(ctx, task)
	if err != nil {
		logger.Error("Failed to enqueue task", zap.Error(err))
	}
	
	// Dequeue and process tasks
	handler := func(ctx context.Context, task *domain.Task) error {
		fmt.Printf("Processing task: %s\n", task.ID)
		// Process the task here
		return nil
	}
	
	// This will block and continuously process tasks
	// Run in a goroutine in production
	go func() {
		if err := taskQueue.Dequeue(ctx, handler); err != nil {
			logger.Error("Task queue consumer error", zap.Error(err))
		}
	}()
}
