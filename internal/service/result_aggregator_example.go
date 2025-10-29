package service

import (
	"context"
	"fmt"
	"log"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// ExampleResultAggregator demonstrates how to use the ResultAggregator
func ExampleResultAggregator() {
	// This is a demonstration of how to use the ResultAggregator
	// In a real application, you would inject actual repository implementations

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Create result aggregator (with mock repositories for demonstration)
	// In production, use actual repository implementations
	var taskRepo domain.TaskRepository
	var workRecordRepo domain.WorkRecordRepository

	aggregator, err := NewResultAggregator(ResultAggregatorConfig{
		TaskRepo:       taskRepo,
		WorkRecordRepo: workRecordRepo,
		Logger:         logger,
	})
	if err != nil {
		log.Fatalf("Failed to create result aggregator: %v", err)
	}

	ctx := context.Background()

	// Example 1: Single Worker Task
	fmt.Println("=== Example 1: Single Worker Task ===")
	
	// Worker completes task and reports result
	singleWorkerResult := map[string]interface{}{
		"status":  "success",
		"message": "Task completed successfully",
		"data": map[string]interface{}{
			"processed_items": 100,
			"errors":          0,
		},
	}

	err = aggregator.AddResult(ctx, "task-single-1", "worker-1", singleWorkerResult)
	if err != nil {
		fmt.Printf("Error adding result: %v\n", err)
	}

	// Check if task is complete
	isComplete, err := aggregator.IsComplete(ctx, "task-single-1")
	if err != nil {
		fmt.Printf("Error checking completion: %v\n", err)
	}
	fmt.Printf("Task complete: %v\n", isComplete)

	// Aggregate results
	if isComplete {
		aggregated, err := aggregator.Aggregate(ctx, "task-single-1")
		if err != nil {
			fmt.Printf("Error aggregating: %v\n", err)
		} else {
			fmt.Printf("Aggregated result: %+v\n", aggregated.AggregatedOutput)
		}

		// Clear results after processing
		_ = aggregator.Clear(ctx, "task-single-1")
	}

	// Example 2: Multiple Worker Task (Redundancy)
	fmt.Println("\n=== Example 2: Multiple Worker Task ===")

	// Task assigned to 3 workers for redundancy
	taskID := "task-multi-1"

	// Worker 1 completes
	result1 := map[string]interface{}{
		"worker_id": "worker-1",
		"result":    "success",
		"data":      []int{1, 2, 3, 4, 5},
	}
	err = aggregator.AddResult(ctx, taskID, "worker-1", result1)
	if err != nil {
		fmt.Printf("Error adding result from worker-1: %v\n", err)
	}

	// Check completion (should be false)
	isComplete, _ = aggregator.IsComplete(ctx, taskID)
	fmt.Printf("After worker-1: Task complete: %v\n", isComplete)

	// Worker 2 completes
	result2 := map[string]interface{}{
		"worker_id": "worker-2",
		"result":    "success",
		"data":      []int{1, 2, 3, 4, 5},
	}
	err = aggregator.AddResult(ctx, taskID, "worker-2", result2)
	if err != nil {
		fmt.Printf("Error adding result from worker-2: %v\n", err)
	}

	// Check completion (should be false)
	isComplete, _ = aggregator.IsComplete(ctx, taskID)
	fmt.Printf("After worker-2: Task complete: %v\n", isComplete)

	// Worker 3 completes
	result3 := map[string]interface{}{
		"worker_id": "worker-3",
		"result":    "success",
		"data":      []int{1, 2, 3, 4, 5},
	}
	err = aggregator.AddResult(ctx, taskID, "worker-3", result3)
	if err != nil {
		fmt.Printf("Error adding result from worker-3: %v\n", err)
	}

	// Check completion (should be true)
	isComplete, _ = aggregator.IsComplete(ctx, taskID)
	fmt.Printf("After worker-3: Task complete: %v\n", isComplete)

	// Aggregate all results
	if isComplete {
		aggregated, err := aggregator.Aggregate(ctx, taskID)
		if err != nil {
			fmt.Printf("Error aggregating: %v\n", err)
		} else {
			fmt.Printf("Number of workers: %d\n", len(aggregated.Results))
			fmt.Printf("Total execution time: %v seconds\n", 
				aggregated.AggregatedOutput["total_execution_time"])
			fmt.Printf("Average execution time: %v seconds\n", 
				aggregated.AggregatedOutput["average_execution_time"])
		}

		// Clear results after processing
		_ = aggregator.Clear(ctx, taskID)
	}

	// Example 3: Integration with Task Execution Monitor
	fmt.Println("\n=== Example 3: Integration Pattern ===")
	fmt.Println("Typical workflow:")
	fmt.Println("1. Task is assigned to workers by TaskScheduler")
	fmt.Println("2. TaskExecutionMonitor starts monitoring")
	fmt.Println("3. Workers complete and report results")
	fmt.Println("4. ResultAggregator collects results")
	fmt.Println("5. When all results collected, aggregate and persist")
	fmt.Println("6. Update task status to COMPLETED")
	fmt.Println("7. Clear aggregator memory")
}

// ExampleResultAggregatorWorkflow demonstrates a complete workflow
func ExampleResultAggregatorWorkflow(
	aggregator ResultAggregator,
	taskRepo domain.TaskRepository,
	ctx context.Context,
	taskID string,
	workerID string,
	result map[string]interface{},
) error {
	// Step 1: Add worker result
	if err := aggregator.AddResult(ctx, taskID, workerID, result); err != nil {
		return fmt.Errorf("failed to add result: %w", err)
	}

	// Step 2: Check if all results are collected
	isComplete, err := aggregator.IsComplete(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to check completion: %w", err)
	}

	// Step 3: If complete, aggregate and persist
	if isComplete {
		// Aggregate results
		aggregated, err := aggregator.Aggregate(ctx, taskID)
		if err != nil {
			return fmt.Errorf("failed to aggregate results: %w", err)
		}

		// Convert to JSONB for persistence
		resultJSON := domain.JSONB(aggregated.AggregatedOutput)

		// Save to database
		if err := taskRepo.SaveResult(ctx, taskID, resultJSON); err != nil {
			return fmt.Errorf("failed to save result: %w", err)
		}

		// Update task status
		if err := taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCompleted); err != nil {
			return fmt.Errorf("failed to update task status: %w", err)
		}

		// Set completion time
		if err := taskRepo.SetCompletedAt(ctx, taskID, aggregated.CompletedAt); err != nil {
			return fmt.Errorf("failed to set completion time: %w", err)
		}

		// Clear aggregator memory
		if err := aggregator.Clear(ctx, taskID); err != nil {
			return fmt.Errorf("failed to clear aggregator: %w", err)
		}

		fmt.Printf("Task %s completed and results persisted\n", taskID)
	} else {
		fmt.Printf("Task %s waiting for more results\n", taskID)
	}

	return nil
}
