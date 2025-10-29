package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// ExampleTaskResultService demonstrates how to use the TaskResultService
func ExampleTaskResultService() {
	// This is a demonstration of how the TaskResultService would be used
	// In practice, this would be called by the task execution monitor or result aggregator

	// Assume we have initialized the service
	var taskResultService TaskResultService
	ctx := context.Background()

	// Example 1: Persist task result after aggregation
	taskID := "task-123"
	
	// Create an aggregated result (typically from ResultAggregator)
	aggregatedResult := &AggregatedResult{
		TaskID: taskID,
		Results: []WorkerResult{
			{
				WorkerID:      "worker-1",
				Output:        map[string]interface{}{"result": "success", "data": "processed data 1"},
				ExecutionTime: 45, // seconds
				CompletedAt:   time.Now(),
			},
			{
				WorkerID:      "worker-2",
				Output:        map[string]interface{}{"result": "success", "data": "processed data 2"},
				ExecutionTime: 50, // seconds
				CompletedAt:   time.Now(),
			},
		},
		AggregatedOutput: map[string]interface{}{
			"outputs":                 []interface{}{"processed data 1", "processed data 2"},
			"worker_count":            2,
			"total_execution_time":    95,
			"average_execution_time":  47,
		},
		CompletedAt: time.Now(),
	}

	// Persist the result with COMPLETED status
	err := taskResultService.PersistTaskResult(ctx, taskID, aggregatedResult, domain.TaskStatusCompleted)
	if err != nil {
		fmt.Printf("Failed to persist task result: %v\n", err)
		return
	}

	fmt.Printf("Task result persisted successfully for task %s\n", taskID)

	// Example 2: Persist failed task result
	failedTaskID := "task-456"
	failedResult := &AggregatedResult{
		TaskID: failedTaskID,
		Results: []WorkerResult{
			{
				WorkerID:      "worker-3",
				Output:        map[string]interface{}{"error": "processing failed", "reason": "timeout"},
				ExecutionTime: 120, // seconds
				CompletedAt:   time.Now(),
			},
		},
		AggregatedOutput: map[string]interface{}{
			"output":         map[string]interface{}{"error": "processing failed"},
			"worker_id":      "worker-3",
			"execution_time": 120,
		},
		CompletedAt: time.Now(),
	}

	err = taskResultService.PersistTaskResult(ctx, failedTaskID, failedResult, domain.TaskStatusFailed)
	if err != nil {
		fmt.Printf("Failed to persist failed task result: %v\n", err)
		return
	}

	fmt.Printf("Failed task result persisted for task %s\n", failedTaskID)

	// Example 3: Retrieve task result
	task, err := taskResultService.GetTaskResult(ctx, taskID)
	if err != nil {
		fmt.Printf("Failed to get task result: %v\n", err)
		return
	}

	fmt.Printf("Retrieved task: ID=%s, Status=%s, UserID=%s\n", 
		task.ID, task.Status, task.UserID)
	
	if task.Result != nil {
		fmt.Printf("Task result: %+v\n", task.Result)
	}

	if task.CompletedAt != nil {
		fmt.Printf("Task completed at: %s\n", task.CompletedAt.Format(time.RFC3339))
	}
}

// ExampleIntegrationWithResultAggregator shows how TaskResultService integrates with ResultAggregator
func ExampleIntegrationWithResultAggregator() {
	// This demonstrates the typical workflow:
	// 1. Workers complete tasks and report results
	// 2. ResultAggregator collects and aggregates results
	// 3. TaskResultService persists the aggregated result
	// 4. Work records are created for each worker

	var resultAggregator ResultAggregator
	var taskResultService TaskResultService
	ctx := context.Background()

	taskID := "task-789"
	
	// Step 1: Workers report results (handled by TaskExecutionMonitor)
	// Worker 1 completes task
	err := resultAggregator.AddResult(ctx, taskID, "worker-1", map[string]interface{}{
		"status": "success",
		"output": "result from worker 1",
	})
	if err != nil {
		fmt.Printf("Failed to add result from worker 1: %v\n", err)
		return
	}

	// Worker 2 completes task
	err = resultAggregator.AddResult(ctx, taskID, "worker-2", map[string]interface{}{
		"status": "success",
		"output": "result from worker 2",
	})
	if err != nil {
		fmt.Printf("Failed to add result from worker 2: %v\n", err)
		return
	}

	// Step 2: Check if all results are collected
	isComplete, err := resultAggregator.IsComplete(ctx, taskID)
	if err != nil {
		fmt.Printf("Failed to check completion: %v\n", err)
		return
	}

	if !isComplete {
		fmt.Println("Not all results collected yet")
		return
	}

	// Step 3: Aggregate results
	aggregatedResult, err := resultAggregator.Aggregate(ctx, taskID)
	if err != nil {
		fmt.Printf("Failed to aggregate results: %v\n", err)
		return
	}

	fmt.Printf("Aggregated results for task %s with %d workers\n", 
		taskID, len(aggregatedResult.Results))

	// Step 4: Persist aggregated result and create work records
	err = taskResultService.PersistTaskResult(ctx, taskID, aggregatedResult, domain.TaskStatusCompleted)
	if err != nil {
		fmt.Printf("Failed to persist task result: %v\n", err)
		return
	}

	fmt.Printf("Task %s completed and persisted successfully\n", taskID)

	// Step 5: Clean up aggregator memory
	err = resultAggregator.Clear(ctx, taskID)
	if err != nil {
		fmt.Printf("Failed to clear aggregator: %v\n", err)
		return
	}

	fmt.Println("Aggregator cleaned up")
}

// ExampleAPIUsage demonstrates how to use the GET /api/tasks/:taskId endpoint
func ExampleAPIUsage() {
	// Client makes HTTP GET request to retrieve task result
	// GET /api/tasks/task-123
	
	// Response will include:
	// {
	//   "id": "task-123",
	//   "user_id": "user-456",
	//   "template_id": "template-789",
	//   "status": "completed",
	//   "parameters": {...},
	//   "assigned_workers": ["worker-1", "worker-2"],
	//   "result": {
	//     "task_id": "task-123",
	//     "aggregated_output": {
	//       "outputs": [...],
	//       "worker_count": 2,
	//       "total_execution_time": 95,
	//       "average_execution_time": 47
	//     },
	//     "worker_results": [
	//       {
	//         "worker_id": "worker-1",
	//         "output": {...},
	//         "execution_time": 45,
	//         "completed_at": "2024-01-01T12:00:00Z"
	//       },
	//       {
	//         "worker_id": "worker-2",
	//         "output": {...},
	//         "execution_time": 50,
	//         "completed_at": "2024-01-01T12:00:05Z"
	//       }
	//     ],
	//     "completed_at": "2024-01-01T12:00:05Z",
	//     "worker_count": 2
	//   },
	//   "created_at": "2024-01-01T11:59:00Z",
	//   "updated_at": "2024-01-01T12:00:05Z",
	//   "completed_at": "2024-01-01T12:00:05Z"
	// }

	fmt.Println("Example API usage for GET /api/tasks/:taskId")
	fmt.Println("This endpoint returns the complete task information including:")
	fmt.Println("- Task metadata (ID, user, template, status)")
	fmt.Println("- Task parameters")
	fmt.Println("- Assigned workers")
	fmt.Println("- Aggregated result with individual worker results")
	fmt.Println("- Timestamps (created, updated, completed)")
}
