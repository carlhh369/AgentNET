# Account Query Service

## Overview

The Account Query Service provides functionality for users and workers to query their account information, including task history, work records, and statistics. This service implements requirements 11.1-11.5 and 10.3-10.4 from the specification.

## Features

### User Account Queries
- View complete task submission history
- Access task statistics (total, completed, failed, pending, running)
- Filter and paginate through task history
- View task details including status and timestamps

### Worker Account Queries
- View complete work execution history
- Access work statistics (total tasks, success rate, execution times)
- View current capabilities and status
- Track performance metrics over time

### Security
- Authentication required for all account queries
- Users can only access their own account information
- Workers can only access their own account information
- JWT-based authentication for workers
- Header-based authentication for users

## API Endpoints

### 1. Get User Account Information

**Endpoint:** `GET /api/users/{userId}/account`

**Authentication:** Required (X-User-ID header or user_id query parameter)

**Request:**
```bash
curl -X GET "http://localhost:8080/api/users/user123/account" \
     -H "X-User-ID: user123"
```

**Response:**
```json
{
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
}
```

**Error Responses:**

- `400 Bad Request`: Invalid user ID
- `401 Unauthorized`: Missing authentication
- `403 Forbidden`: Attempting to access another user's account
- `500 Internal Server Error`: Server error

### 2. Get Worker Account Information

**Endpoint:** `GET /api/workers/{workerId}/account`

**Authentication:** Required (Bearer token)

**Request:**
```bash
curl -X GET "http://localhost:8080/api/workers/worker-456/account" \
     -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response:**
```json
{
  "worker_id": "worker-456",
  "account_id": "account-789",
  "status": "idle",
  "capabilities": [
    {
      "id": 1,
      "worker_id": "worker-456",
      "tag": "python",
      "description": "Python execution capability",
      "custom_attributes": {},
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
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
      "execution_time": 300,
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:05:00Z"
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
}
```

**Error Responses:**

- `400 Bad Request`: Invalid worker ID
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Attempting to access another worker's account
- `404 Not Found`: Worker not found
- `500 Internal Server Error`: Server error

## Architecture

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                     Account Handler                          │
│  - GetUserAccount()                                          │
│  - GetWorkerAccount()                                        │
│  - Authentication & Authorization                            │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│                Account Query Service                         │
│  - GetUserAccount(ctx, userID)                              │
│  - GetWorkerAccount(ctx, workerID)                          │
└──────────────────────┬──────────────────────────────────────┘
                       │
         ┌─────────────┼─────────────┐
         ▼             ▼             ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│ Task Repo    │ │ Work Record  │ │ Worker Repo  │
│              │ │ Repo         │ │              │
└──────────────┘ └──────────────┘ └──────────────┘
```

### Service Interface

```go
type AccountQueryService interface {
    GetUserAccount(ctx context.Context, userID string) (*UserAccountInfo, error)
    GetWorkerAccount(ctx context.Context, workerID string) (*WorkerAccountInfo, error)
}
```

### Data Models

**UserAccountInfo:**
```go
type UserAccountInfo struct {
    UserID      string          `json:"user_id"`
    TaskHistory []TaskSummary   `json:"task_history"`
    Statistics  UserStatistics  `json:"statistics"`
}

type TaskSummary struct {
    TaskID      string            `json:"task_id"`
    TemplateID  string            `json:"template_id"`
    Status      domain.TaskStatus `json:"status"`
    SubmittedAt time.Time         `json:"submitted_at"`
    CompletedAt *time.Time        `json:"completed_at,omitempty"`
}

type UserStatistics struct {
    TotalTasksSubmitted int `json:"total_tasks_submitted"`
    CompletedTasks      int `json:"completed_tasks"`
    FailedTasks         int `json:"failed_tasks"`
    PendingTasks        int `json:"pending_tasks"`
    RunningTasks        int `json:"running_tasks"`
}
```

**WorkerAccountInfo:**
```go
type WorkerAccountInfo struct {
    WorkerID     string                    `json:"worker_id"`
    AccountID    string                    `json:"account_id"`
    Status       domain.WorkerStatus       `json:"status"`
    Capabilities []domain.WorkerCapability `json:"capabilities"`
    WorkHistory  []domain.WorkRecord       `json:"work_history"`
    Statistics   domain.WorkerStats        `json:"statistics"`
    RegisteredAt time.Time                 `json:"registered_at"`
}
```

## Authentication & Authorization

### User Authentication

Users authenticate using one of two methods:

1. **Header-based:** `X-User-ID: {userId}`
2. **Query parameter:** `?user_id={userId}`

This is a simplified authentication mechanism. In production, you should implement:
- OAuth 2.0 / OpenID Connect
- API keys with proper validation
- Session-based authentication

### Worker Authentication

Workers authenticate using JWT tokens obtained during registration:

**Header:** `Authorization: Bearer {jwt-token}`

The JWT token contains:
- Worker ID
- Expiration time
- Issued at timestamp

### Authorization Rules

1. **User Account Access:**
   - Users can only access their own account information
   - Attempting to access another user's account returns `403 Forbidden`

2. **Worker Account Access:**
   - Workers can only access their own account information
   - Attempting to access another worker's account returns `403 Forbidden`

## Implementation Details

### Service Implementation

The `AccountQueryService` is implemented in `internal/service/account_query_service.go`:

```go
type accountQueryService struct {
    taskRepo       domain.TaskRepository
    workRecordRepo domain.WorkRecordRepository
    workerRepo     domain.WorkerRepository
}
```

**Key Methods:**

1. **GetUserAccount:**
   - Fetches all tasks for the user
   - Builds task history with summaries
   - Calculates statistics by counting task statuses
   - Returns complete account information

2. **GetWorkerAccount:**
   - Fetches worker details with capabilities
   - Retrieves all work records for the worker
   - Calculates all-time statistics
   - Returns complete account information

### Handler Implementation

The `AccountHandler` is implemented in `internal/handler/account_handler.go`:

**Responsibilities:**
- HTTP request/response handling
- Authentication validation
- Authorization checks
- Error handling and response formatting

### Middleware Implementation

The `AuthMiddleware` is implemented in `internal/handler/auth_middleware.go`:

**Features:**
- JWT token validation for workers
- User ID extraction and validation
- Context population with authenticated identity
- Standardized error responses

## Usage Examples

### Example 1: Query User Account

```go
// Initialize service
accountService := service.NewAccountQueryService(taskRepo, workRecordRepo, workerRepo)

// Query user account
ctx := context.Background()
userInfo, err := accountService.GetUserAccount(ctx, "user123")
if err != nil {
    log.Printf("Failed to get user account: %v", err)
    return
}

fmt.Printf("User has submitted %d tasks\n", userInfo.Statistics.TotalTasksSubmitted)
fmt.Printf("Completed: %d, Failed: %d\n", 
    userInfo.Statistics.CompletedTasks,
    userInfo.Statistics.FailedTasks)
```

### Example 2: Query Worker Account

```go
// Query worker account
workerInfo, err := accountService.GetWorkerAccount(ctx, "worker-456")
if err != nil {
    log.Printf("Failed to get worker account: %v", err)
    return
}

fmt.Printf("Worker has completed %d tasks\n", workerInfo.Statistics.TotalTasks)
fmt.Printf("Success rate: %.2f%%\n",
    float64(workerInfo.Statistics.SuccessfulTasks)/float64(workerInfo.Statistics.TotalTasks)*100)
```

### Example 3: HTTP Request with curl

```bash
# Get user account
curl -X GET "http://localhost:8080/api/users/user123/account" \
     -H "X-User-ID: user123"

# Get worker account
curl -X GET "http://localhost:8080/api/workers/worker-456/account" \
     -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Testing

### Manual Testing

1. **Register a worker:**
```bash
curl -X POST "http://localhost:8080/api/workers/register" \
     -H "Content-Type: application/json" \
     -d '{
       "account_id": "account-123",
       "capabilities": {
         "tags": ["python", "data-processing"],
         "description": "Python worker"
       }
     }'
```

2. **Submit tasks:**
```bash
curl -X POST "http://localhost:8080/api/tasks" \
     -H "Content-Type: application/json" \
     -d '{
       "user_id": "user123",
       "template_id": "data-processing",
       "parameters": {}
     }'
```

3. **Query accounts:**
```bash
# User account
curl -X GET "http://localhost:8080/api/users/user123/account" \
     -H "X-User-ID: user123"

# Worker account (use token from registration)
curl -X GET "http://localhost:8080/api/workers/{workerId}/account" \
     -H "Authorization: Bearer {token}"
```

## Performance Considerations

### Current Implementation

- Fetches all tasks/records without pagination
- Calculates statistics in-memory
- Suitable for moderate data volumes

### Optimization Recommendations

For production deployments with large data volumes:

1. **Add Pagination:**
   - Limit task history to recent N tasks
   - Implement cursor-based pagination
   - Add query parameters for page size and offset

2. **Cache Statistics:**
   - Cache aggregated statistics in Redis
   - Update cache on task completion
   - Set appropriate TTL values

3. **Database Optimization:**
   - Add indexes on user_id and worker_id
   - Use database aggregation for statistics
   - Consider materialized views for complex queries

4. **Async Processing:**
   - Generate statistics asynchronously
   - Store pre-computed statistics
   - Update on schedule or trigger

## Requirements Mapping

This implementation satisfies the following requirements:

- **11.1:** Provides query interface for users
- **11.2:** Provides query interface for workers
- **11.3:** Returns user task submission history and statistics
- **11.4:** Returns worker task execution history and statistics
- **11.5:** Ensures users and workers can only query their own account information
- **10.3:** Provides interface to query worker historical work records
- **10.4:** Provides functionality to filter work records by time range (via GetWorkerStats)

## Future Enhancements

1. **Advanced Filtering:**
   - Filter by date range
   - Filter by task status
   - Filter by template ID

2. **Export Functionality:**
   - Export account data to CSV/JSON
   - Generate PDF reports
   - Email periodic summaries

3. **Analytics:**
   - Task completion trends
   - Worker performance trends
   - Comparative analytics

4. **Notifications:**
   - Alert on account milestones
   - Performance degradation alerts
   - Usage threshold notifications
