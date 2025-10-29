package service

import (
	"context"
	"fmt"
	"log"
)

// ExampleAccountQueryService demonstrates how to use the AccountQueryService
func ExampleAccountQueryService() {
	// This is a demonstration of how to use the AccountQueryService
	// In a real application, these would be properly initialized with actual repositories

	// Example 1: Query user account information
	// GET /api/users/{userId}/account
	// Headers: X-User-ID: user123 (or user_id query parameter)
	fmt.Println("Example 1: Query User Account")
	fmt.Println("Request: GET /api/users/user123/account")
	fmt.Println("Headers: X-User-ID: user123")
	fmt.Println("Response:")
	fmt.Println(`{
  "user_id": "user123",
  "task_history": [
    {
      "task_id": "task-001",
      "template_id": "data-processing",
      "status": "completed",
      "submitted_at": "2024-01-15T10:00:00Z",
      "completed_at": "2024-01-15T10:05:00Z"
    },
    {
      "task_id": "task-002",
      "template_id": "image-analysis",
      "status": "running",
      "submitted_at": "2024-01-15T11:00:00Z"
    }
  ],
  "statistics": {
    "total_tasks_submitted": 10,
    "completed_tasks": 7,
    "failed_tasks": 1,
    "pending_tasks": 1,
    "running_tasks": 1
  }
}`)

	// Example 2: Query worker account information
	// GET /api/workers/{workerId}/account
	// Headers: Authorization: Bearer <worker-jwt-token>
	fmt.Println("\nExample 2: Query Worker Account")
	fmt.Println("Request: GET /api/workers/worker-456/account")
	fmt.Println("Headers: Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...")
	fmt.Println("Response:")
	fmt.Println(`{
  "worker_id": "worker-456",
  "account_id": "account-789",
  "status": "idle",
  "capabilities": [
    {
      "tag": "python",
      "description": "Python execution capability"
    },
    {
      "tag": "data-processing",
      "description": "Data processing capability"
    }
  ],
  "work_history": [
    {
      "id": "record-001",
      "worker_id": "worker-456",
      "task_id": "task-001",
      "start_time": "2024-01-15T10:00:00Z",
      "end_time": "2024-01-15T10:05:00Z",
      "status": "completed",
      "execution_time": 300
    }
  ],
  "statistics": {
    "total_tasks": 25,
    "successful_tasks": 23,
    "failed_tasks": 2,
    "total_execution_time": 7500,
    "average_execution_time": 300.0
  },
  "registered_at": "2024-01-01T00:00:00Z"
}`)

	// Example 3: Using the service programmatically
	fmt.Println("\nExample 3: Programmatic Usage")
	exampleProgrammaticUsage()
}

func exampleProgrammaticUsage() {
	// Assume we have initialized the service with proper repositories
	// var accountQueryService AccountQueryService

	_ = context.Background() // ctx would be used in actual implementation

	// Query user account
	userID := "user123"
	fmt.Printf("Querying account for user: %s\n", userID)
	
	// userAccountInfo, err := accountQueryService.GetUserAccount(ctx, userID)
	// if err != nil {
	//     log.Printf("Failed to get user account: %v", err)
	//     return
	// }
	// fmt.Printf("User has submitted %d tasks\n", userAccountInfo.Statistics.TotalTasksSubmitted)
	// fmt.Printf("Completed: %d, Failed: %d, Pending: %d\n",
	//     userAccountInfo.Statistics.CompletedTasks,
	//     userAccountInfo.Statistics.FailedTasks,
	//     userAccountInfo.Statistics.PendingTasks)

	// Query worker account
	workerID := "worker-456"
	fmt.Printf("Querying account for worker: %s\n", workerID)
	
	// workerAccountInfo, err := accountQueryService.GetWorkerAccount(ctx, workerID)
	// if err != nil {
	//     log.Printf("Failed to get worker account: %v", err)
	//     return
	// }
	// fmt.Printf("Worker has completed %d tasks\n", workerAccountInfo.Statistics.TotalTasks)
	// fmt.Printf("Success rate: %.2f%%\n",
	//     float64(workerAccountInfo.Statistics.SuccessfulTasks)/float64(workerAccountInfo.Statistics.TotalTasks)*100)

	log.Println("Account query examples completed")
}

// Example curl commands for testing:
//
// 1. Get user account information:
//    curl -X GET "http://localhost:8080/api/users/user123/account" \
//         -H "X-User-ID: user123"
//
// 2. Get worker account information:
//    curl -X GET "http://localhost:8080/api/workers/worker-456/account" \
//         -H "Authorization: Bearer <worker-jwt-token>"
//
// 3. Unauthorized access (should fail):
//    curl -X GET "http://localhost:8080/api/users/user123/account" \
//         -H "X-User-ID: user456"
//    Response: {"error":"Forbidden","message":"You can only access your own account information"}
