# 设计文档

## 概述

全流程集成测试采用Go语言编写，使用标准的testing包和testify断言库。测试将启动真实的Orchestrator服务和多个Worker实例（使用Python SDK），通过HTTP和WebSocket协议进行通信，验证系统的端到端功能。

### 设计原则

1. **真实环境**: 使用真实的数据库、Redis和Kafka实例，而非mock
2. **隔离性**: 每个测试套件使用独立的数据库schema，避免测试间干扰
3. **可重复性**: 测试可以在任何环境中重复运行，结果一致
4. **并行执行**: 支持测试用例并行执行以提高效率
5. **清晰的日志**: 提供详细的测试日志便于调试

## 架构

### 测试架构图

```mermaid
graph TB
    subgraph "Test Suite"
        TC[Test Cases]
        TF[Test Fixtures]
        TH[Test Helpers]
    end
    
    subgraph "Test Infrastructure"
        DB[(Test PostgreSQL)]
        REDIS[Test Redis]
        KAFKA[Test Kafka]
    end
    
    subgraph "System Under Test"
        ORCH[Orchestrator Instance]
        W1[Python Worker 1]
        W2[Python Worker 2]
        WN[Python Worker N]
    end
    
    TC --> TF
    TC --> TH
    TF --> DB
    TF --> REDIS
    TF --> KAFKA
    TF --> ORCH
    TH --> W1
    TH --> W2
    TH --> WN
    
    ORCH --> DB
    ORCH --> REDIS
    ORCH --> KAFKA
    
    W1 -->|HTTP/WS| ORCH
    W2 -->|HTTP/WS| ORCH
    WN -->|HTTP/WS| ORCH
```

## 组件和接口

### 1. 测试基础设施管理

#### TestInfrastructure

**职责**: 管理测试所需的基础设施（数据库、Redis、Kafka）

**接口**:
```go
type TestInfrastructure struct {
    DB          *gorm.DB
    RedisClient *redis.Client
    KafkaClient *kafka.Client
    DBConfig    database.Config
    RedisConfig redis.Config
    KafkaConfig kafka.Config
}

// Setup initializes all infrastructure components
func (ti *TestInfrastructure) Setup() error

// Teardown cleans up all infrastructure components
func (ti *TestInfrastructure) Teardown() error

// CleanDatabase truncates all tables
func (ti *TestInfrastructure) CleanDatabase() error

// CleanRedis flushes all Redis keys
func (ti *TestInfrastructure) CleanRedis() error
```

**实现细节**:
- 使用Docker容器或本地服务
- 为每个测试套件创建独立的数据库schema
- 提供快速清理方法用于测试间重置

### 2. Orchestrator测试实例

#### TestOrchestrator

**职责**: 管理测试用的Orchestrator实例

**接口**:
```go
type TestOrchestrator struct {
    Server          *http.Server
    Router          *gin.Engine
    Config          *config.Config
    Infrastructure  *TestInfrastructure
    BaseURL         string
    
    // Services
    WorkerRegistry      *service.WorkerRegistry
    ConnectionManager   *service.WorkerConnectionManager
    StateManager        *service.WorkerStateManager
    TaskSubmission      *service.TaskSubmissionService
    ScheduledTaskService *service.ScheduledTaskService
    AccountQuery        *service.AccountQueryService
}

// Start starts the orchestrator server
func (to *TestOrchestrator) Start() error

// Stop stops the orchestrator server
func (to *TestOrchestrator) Stop() error

// WaitForReady waits until the server is ready to accept requests
func (to *TestOrchestrator) WaitForReady(timeout time.Duration) error

// GetHTTPClient returns an HTTP client configured for this orchestrator
func (to *TestOrchestrator) GetHTTPClient() *http.Client
```

**实现细节**:
- 使用随机端口避免冲突
- 提供健康检查端点验证服务就绪
- 支持优雅关闭

### 3. Worker测试助手

#### TestWorker

**职责**: 管理测试用的Python Worker实例

**接口**:
```go
type TestWorker struct {
    ID           string
    AccountID    string
    Capabilities WorkerCapabilities
    Process      *exec.Cmd
    SDK          *PythonSDKWrapper
    Connected    bool
    TaskHandler  TaskHandlerFunc
}

type WorkerCapabilities struct {
    Tags              []string
    Description       string
    CustomAttributes  map[string]interface{}
}

type TaskHandlerFunc func(task TaskPayload) (interface{}, error)

// Start starts the worker process
func (tw *TestWorker) Start(orchestratorURL string) error

// Stop stops the worker process
func (tw *TestWorker) Stop() error

// WaitForConnection waits until worker is connected
func (tw *TestWorker) WaitForConnection(timeout time.Duration) error

// SetTaskHandler sets the task handler function
func (tw *TestWorker) SetTaskHandler(handler TaskHandlerFunc)

// GetWorkerID returns the worker ID after registration
func (tw *TestWorker) GetWorkerID() string
```

**实现细节**:
- 使用Python subprocess启动Worker
- 通过临时Python脚本注入任务处理逻辑
- 捕获Worker的stdout/stderr用于调试

#### PythonSDKWrapper

**职责**: 封装Python SDK的调用

**接口**:
```go
type PythonSDKWrapper struct {
    ScriptPath string
    Process    *exec.Cmd
}

// GenerateWorkerScript generates a Python script with custom task handler
func GenerateWorkerScript(
    orchestratorURL string,
    accountID string,
    capabilities WorkerCapabilities,
    taskHandler string,
) (string, error)

// StartWorker starts a worker using the generated script
func (pw *PythonSDKWrapper) StartWorker(scriptPath string) error

// StopWorker stops the worker process
func (pw *PythonSDKWrapper) StopWorker() error
```

### 4. 测试夹具

#### TestFixture

**职责**: 提供测试数据和环境设置

**接口**:
```go
type TestFixture struct {
    Infrastructure *TestInfrastructure
    Orchestrator   *TestOrchestrator
    Workers        []*TestWorker
    Users          []*TestUser
    TaskTemplates  map[string]*TaskTemplate
}

// Setup initializes the test fixture
func (tf *TestFixture) Setup() error

// Teardown cleans up the test fixture
func (tf *TestFixture) Teardown() error

// CreateUser creates a test user and returns auth token
func (tf *TestFixture) CreateUser(accountID string, role string) (*TestUser, error)

// CreateWorker creates and starts a test worker
func (tf *TestFixture) CreateWorker(
    accountID string,
    capabilities WorkerCapabilities,
    handler TaskHandlerFunc,
) (*TestWorker, error)

// RegisterTaskTemplate registers a task template
func (tf *TestFixture) RegisterTaskTemplate(template *TaskTemplate) error

// WaitForWorkersReady waits until all workers are connected and idle
func (tf *TestFixture) WaitForWorkersReady(timeout time.Duration) error
```

### 5. 测试助手函数

#### HTTP Client Helpers

```go
// SubmitTask submits a task and returns task ID
func SubmitTask(
    client *http.Client,
    baseURL string,
    token string,
    templateID string,
    parameters map[string]interface{},
) (string, error)

// GetTask retrieves task information
func GetTask(
    client *http.Client,
    baseURL string,
    token string,
    taskID string,
) (*Task, error)

// WaitForTaskCompletion waits until task is completed
func WaitForTaskCompletion(
    client *http.Client,
    baseURL string,
    token string,
    taskID string,
    timeout time.Duration,
) (*Task, error)

// GetWorkerAccount retrieves worker account information
func GetWorkerAccount(
    client *http.Client,
    baseURL string,
    token string,
    workerID string,
) (*WorkerAccountInfo, error)

// GetUserAccount retrieves user account information
func GetUserAccount(
    client *http.Client,
    baseURL string,
    token string,
    userID string,
) (*UserAccountInfo, error)
```

#### Assertion Helpers

```go
// AssertTaskStatus asserts task has expected status
func AssertTaskStatus(t *testing.T, task *Task, expectedStatus TaskStatus)

// AssertTaskResult asserts task result matches expected
func AssertTaskResult(t *testing.T, task *Task, expectedResult interface{})

// AssertWorkerState asserts worker has expected state
func AssertWorkerState(
    t *testing.T,
    client *http.Client,
    baseURL string,
    workerID string,
    expectedStatus WorkerStatus,
)

// AssertWorkRecordExists asserts work record exists for worker and task
func AssertWorkRecordExists(
    t *testing.T,
    db *gorm.DB,
    workerID string,
    taskID string,
)
```

## 测试套件设计

### 测试套件结构

```
tests/
├── integration/
│   ├── main_test.go              # 测试入口和共享设置
│   ├── fixtures.go               # 测试夹具实现
│   ├── helpers.go                # 测试助手函数
│   ├── infrastructure.go         # 基础设施管理
│   ├── orchestrator.go           # Orchestrator测试实例
│   ├── worker.go                 # Worker测试助手
│   ├── worker_registration_test.go    # Worker注册测试
│   ├── simple_task_test.go            # 简单任务测试
│   ├── redundant_task_test.go         # 冗余任务测试
│   ├── workflow_task_test.go          # 工作流测试
│   ├── capability_matching_test.go    # 能力匹配测试
│   ├── error_handling_test.go         # 错误处理测试
│   ├── worker_state_test.go           # Worker状态测试
│   ├── scheduled_task_test.go         # 定时任务测试
│   ├── account_query_test.go          # 账户查询测试
│   └── concurrent_tasks_test.go       # 并发任务测试
└── scripts/
    └── test_worker_template.py   # Worker脚本模板
```

### 测试用例设计

#### 1. Worker注册和连接测试 (worker_registration_test.go)

```go
func TestWorkerRegistration(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    // Test: Single worker registration
    t.Run("SingleWorkerRegistration", func(t *testing.T) {
        worker := createTestWorker("account1", []string{"tag1"})
        err := worker.Start(fixture.Orchestrator.BaseURL)
        assert.NoError(t, err)
        
        err = worker.WaitForConnection(5 * time.Second)
        assert.NoError(t, err)
        assert.True(t, worker.Connected)
        assert.NotEmpty(t, worker.GetWorkerID())
    })
    
    // Test: Multiple workers registration
    t.Run("MultipleWorkersRegistration", func(t *testing.T) {
        workers := make([]*TestWorker, 3)
        for i := 0; i < 3; i++ {
            workers[i] = createTestWorker(
                fmt.Sprintf("account%d", i),
                []string{"tag1", "tag2"},
            )
            err := workers[i].Start(fixture.Orchestrator.BaseURL)
            assert.NoError(t, err)
        }
        
        for _, worker := range workers {
            err := worker.WaitForConnection(5 * time.Second)
            assert.NoError(t, err)
        }
        
        // Verify all workers are registered
        // Query orchestrator for worker list
    })
}
```

#### 2. 简单任务测试 (simple_task_test.go)

```go
func TestSimpleTask(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    // Create a worker with simple task handler
    worker, err := fixture.CreateWorker(
        "worker-account",
        WorkerCapabilities{Tags: []string{"compute"}},
        func(task TaskPayload) (interface{}, error) {
            // Simple computation
            input := task.Parameters["value"].(float64)
            return map[string]interface{}{
                "result": input * 2,
            }, nil
        },
    )
    require.NoError(t, err)
    
    // Create user and get auth token
    user, err := fixture.CreateUser("user-account", "user")
    require.NoError(t, err)
    
    // Register task template
    template := &TaskTemplate{
        TemplateID:       "simple-compute",
        RequiredTags:     []string{"compute"},
        WorkerRedundancy: 1,
        ErrorHandling:    "fail_fast",
        Timeout:          60,
    }
    err = fixture.RegisterTaskTemplate(template)
    require.NoError(t, err)
    
    // Submit task
    taskID, err := SubmitTask(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        "simple-compute",
        map[string]interface{}{"value": 10.0},
    )
    require.NoError(t, err)
    assert.NotEmpty(t, taskID)
    
    // Wait for task completion
    task, err := WaitForTaskCompletion(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        taskID,
        30 * time.Second,
    )
    require.NoError(t, err)
    
    // Verify task result
    AssertTaskStatus(t, task, TaskStatusCompleted)
    AssertTaskResult(t, task, map[string]interface{}{
        "result": 20.0,
    })
    
    // Verify work record
    AssertWorkRecordExists(t, fixture.Infrastructure.DB, worker.ID, taskID)
}
```

#### 3. Worker冗余任务测试 (redundant_task_test.go)

```go
func TestRedundantTask(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    // Create 3 workers with same capabilities
    workers := make([]*TestWorker, 3)
    for i := 0; i < 3; i++ {
        worker, err := fixture.CreateWorker(
            fmt.Sprintf("worker-account-%d", i),
            WorkerCapabilities{Tags: []string{"compute"}},
            func(task TaskPayload) (interface{}, error) {
                return map[string]interface{}{
                    "worker_id": worker.ID,
                    "result":    "success",
                }, nil
            },
        )
        require.NoError(t, err)
        workers[i] = worker
    }
    
    // Create user
    user, err := fixture.CreateUser("user-account", "user")
    require.NoError(t, err)
    
    // Register task template with redundancy = 3
    template := &TaskTemplate{
        TemplateID:       "redundant-compute",
        RequiredTags:     []string{"compute"},
        WorkerRedundancy: 3,
        ErrorHandling:    "fail_fast",
        Timeout:          60,
    }
    err = fixture.RegisterTaskTemplate(template)
    require.NoError(t, err)
    
    // Submit task
    taskID, err := SubmitTask(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        "redundant-compute",
        map[string]interface{}{"data": "test"},
    )
    require.NoError(t, err)
    
    // Wait for task completion
    task, err := WaitForTaskCompletion(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        taskID,
        30 * time.Second,
    )
    require.NoError(t, err)
    
    // Verify task completed
    AssertTaskStatus(t, task, TaskStatusCompleted)
    
    // Verify result contains outputs from all 3 workers
    result := task.Result.(map[string]interface{})
    results := result["results"].([]interface{})
    assert.Len(t, results, 3)
    
    // Verify work records for all workers
    for _, worker := range workers {
        AssertWorkRecordExists(t, fixture.Infrastructure.DB, worker.ID, taskID)
    }
}
```

#### 4. 工作流任务测试 (workflow_task_test.go)

```go
func TestWorkflowTask(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    // Create workers with different capabilities
    dataWorker, err := fixture.CreateWorker(
        "data-worker",
        WorkerCapabilities{Tags: []string{"data-processing"}},
        func(task TaskPayload) (interface{}, error) {
            // Process data
            return map[string]interface{}{
                "processed_data": "cleaned_data",
            }, nil
        },
    )
    require.NoError(t, err)
    
    computeWorker, err := fixture.CreateWorker(
        "compute-worker",
        WorkerCapabilities{Tags: []string{"compute"}},
        func(task TaskPayload) (interface{}, error) {
            // Compute on processed data
            return map[string]interface{}{
                "computation_result": 42,
            }, nil
        },
    )
    require.NoError(t, err)
    
    // Create user
    user, err := fixture.CreateUser("user-account", "user")
    require.NoError(t, err)
    
    // Register subtask templates
    dataTemplate := &TaskTemplate{
        TemplateID:       "data-processing",
        RequiredTags:     []string{"data-processing"},
        WorkerRedundancy: 1,
    }
    computeTemplate := &TaskTemplate{
        TemplateID:       "compute",
        RequiredTags:     []string{"compute"},
        WorkerRedundancy: 1,
    }
    fixture.RegisterTaskTemplate(dataTemplate)
    fixture.RegisterTaskTemplate(computeTemplate)
    
    // Register workflow template
    workflowTemplate := &TaskTemplate{
        TemplateID:       "data-workflow",
        RequiredTags:     []string{},
        WorkerRedundancy: 0,
        Workflow: &WorkflowDefinition{
            Subtasks: []SubtaskDefinition{
                {
                    SubtaskID:  "step1",
                    TemplateID: "data-processing",
                },
                {
                    SubtaskID:  "step2",
                    TemplateID: "compute",
                },
            },
            Dependencies: []TaskDependency{
                {
                    SubtaskID:  "step2",
                    DependsOn:  []string{"step1"},
                },
            },
        },
    }
    fixture.RegisterTaskTemplate(workflowTemplate)
    
    // Submit workflow task
    taskID, err := SubmitTask(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        "data-workflow",
        map[string]interface{}{"input": "raw_data"},
    )
    require.NoError(t, err)
    
    // Wait for workflow completion
    task, err := WaitForTaskCompletion(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        taskID,
        60 * time.Second,
    )
    require.NoError(t, err)
    
    // Verify workflow completed
    AssertTaskStatus(t, task, TaskStatusCompleted)
    
    // Verify both subtasks completed
    assert.Len(t, task.Subtasks, 2)
    for _, subtask := range task.Subtasks {
        assert.Equal(t, TaskStatusCompleted, subtask.Status)
    }
}
```

#### 5. 能力匹配测试 (capability_matching_test.go)

```go
func TestCapabilityMatching(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    // Create workers with different capabilities
    worker1, _ := fixture.CreateWorker(
        "worker1",
        WorkerCapabilities{Tags: []string{"python", "ml"}},
        simpleTaskHandler,
    )
    
    worker2, _ := fixture.CreateWorker(
        "worker2",
        WorkerCapabilities{Tags: []string{"go", "backend"}},
        simpleTaskHandler,
    )
    
    user, _ := fixture.CreateUser("user", "user")
    
    // Register task template requiring "ml" tag
    template := &TaskTemplate{
        TemplateID:       "ml-task",
        RequiredTags:     []string{"ml"},
        WorkerRedundancy: 1,
    }
    fixture.RegisterTaskTemplate(template)
    
    // Submit task
    taskID, err := SubmitTask(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        "ml-task",
        map[string]interface{}{},
    )
    require.NoError(t, err)
    
    // Wait for task completion
    task, err := WaitForTaskCompletion(
        fixture.Orchestrator.GetHTTPClient(),
        fixture.Orchestrator.BaseURL,
        user.Token,
        taskID,
        30 * time.Second,
    )
    require.NoError(t, err)
    
    // Verify task was assigned to worker1 (has "ml" tag)
    assert.Contains(t, task.AssignedWorkers, worker1.ID)
    assert.NotContains(t, task.AssignedWorkers, worker2.ID)
}
```

#### 6. 错误处理测试 (error_handling_test.go)

```go
func TestErrorHandling(t *testing.T) {
    fixture := setupTestFixture(t)
    defer fixture.Teardown()
    
    t.Run("RetryStrategy", func(t *testing.T) {
        attemptCount := 0
        worker, _ := fixture.CreateWorker(
            "worker",
            WorkerCapabilities{Tags: []string{"compute"}},
            func(task TaskPayload) (interface{}, error) {
                attemptCount++
                if attemptCount < 3 {
                    return nil, errors.New("temporary failure")
                }
                return map[string]interface{}{"success": true}, nil
            },
        )
        
        user, _ := fixture.CreateUser("user", "user")
        
        template := &TaskTemplate{
            TemplateID:       "retry-task",
            RequiredTags:     []string{"compute"},
            WorkerRedundancy: 1,
            ErrorHandling:    "retry",
        }
        fixture.RegisterTaskTemplate(template)
        
        taskID, _ := SubmitTask(
            fixture.Orchestrator.GetHTTPClient(),
            fixture.Orchestrator.BaseURL,
            user.Token,
            "retry-task",
            map[string]interface{}{},
        )
        
        task, err := WaitForTaskCompletion(
            fixture.Orchestrator.GetHTTPClient(),
            fixture.Orchestrator.BaseURL,
            user.Token,
            taskID,
            60 * time.Second,
        )
        require.NoError(t, err)
        
        // Verify task eventually succeeded after retries
        AssertTaskStatus(t, task, TaskStatusCompleted)
        assert.Equal(t, 3, attemptCount)
    })
    
    t.Run("FailFastStrategy", func(t *testing.T) {
        worker, _ := fixture.CreateWorker(
            "worker",
            WorkerCapabilities{Tags: []string{"compute"}},
            func(task TaskPayload) (interface{}, error) {
                return nil, errors.New("immediate failure")
            },
        )
        
        user, _ := fixture.CreateUser("user", "user")
        
        template := &TaskTemplate{
            TemplateID:       "failfast-task",
            RequiredTags:     []string{"compute"},
            WorkerRedundancy: 1,
            ErrorHandling:    "fail_fast",
        }
        fixture.RegisterTaskTemplate(template)
        
        taskID, _ := SubmitTask(
            fixture.Orchestrator.GetHTTPClient(),
            fixture.Orchestrator.BaseURL,
            user.Token,
            "failfast-task",
            map[string]interface{}{},
        )
        
        task, err := WaitForTaskCompletion(
            fixture.Orchestrator.GetHTTPClient(),
            fixture.Orchestrator.BaseURL,
            user.Token,
            taskID,
            30 * time.Second,
        )
        require.NoError(t, err)
        
        // Verify task failed immediately
        AssertTaskStatus(t, task, TaskStatusFailed)
    })
}
```

## 数据模型

测试使用与生产环境相同的数据模型，定义在`internal/domain/models.go`中。

## 测试执行流程

### 测试生命周期

```mermaid
sequenceDiagram
    participant Test as Test Case
    participant Fixture as Test Fixture
    participant Infra as Infrastructure
    participant Orch as Orchestrator
    participant Worker as Test Workers
    
    Test->>Fixture: Setup()
    Fixture->>Infra: Setup()
    Infra->>Infra: Start DB, Redis, Kafka
    Fixture->>Orch: Start()
    Orch->>Infra: Connect to services
    Fixture->>Worker: CreateWorker()
    Worker->>Orch: Register & Connect
    
    Test->>Test: Execute test logic
    Test->>Orch: Submit tasks
    Orch->>Worker: Assign tasks
    Worker->>Orch: Report results
    Test->>Orch: Query results
    
    Test->>Fixture: Teardown()
    Fixture->>Worker: Stop()
    Fixture->>Orch: Stop()
    Fixture->>Infra: Teardown()
    Infra->>Infra: Clean resources
```

### 运行测试

```bash
# 运行所有集成测试
go test -v ./tests/integration/...

# 运行特定测试
go test -v ./tests/integration/ -run TestSimpleTask

# 并行运行测试
go test -v -parallel 4 ./tests/integration/...

# 生成测试覆盖率报告
go test -v -coverprofile=coverage.out ./tests/integration/...
go tool cover -html=coverage.out
```

## 环境配置

### 测试配置文件

```yaml
# tests/integration/config.yaml
database:
  host: localhost
  port: 5432
  user: test_user
  password: test_password
  dbname: test_orchestrator
  sslmode: disable

redis:
  host: localhost
  port: 6379
  password: ""
  db: 1

kafka:
  brokers:
    - localhost:9092
  topic: test-tasks

server:
  host: localhost
  port: 0  # Random port

jwt:
  secret: test-secret-key
  expiration: 3600
```

### Docker Compose for Test Infrastructure

```yaml
# tests/integration/docker-compose.test.yml
version: '3.8'

services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_USER: test_user
      POSTGRES_PASSWORD: test_password
      POSTGRES_DB: test_orchestrator
    ports:
      - "5433:5432"
    tmpfs:
      - /var/lib/postgresql/data

  redis:
    image: redis:7
    ports:
      - "6380:6379"

  kafka:
    image: confluentinc/cp-kafka:7.5.0
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9093
    ports:
      - "9093:9093"
    depends_on:
      - zookeeper

  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    ports:
      - "2182:2181"
```

## 测试最佳实践

### 1. 测试隔离

- 每个测试用例使用独立的数据
- 测试间不共享状态
- 使用`t.Cleanup()`确保资源清理

### 2. 超时控制

- 所有等待操作设置合理超时
- 使用`context.WithTimeout`控制长时间操作
- 避免测试无限等待

### 3. 错误处理

- 使用`require`处理关键错误（测试无法继续）
- 使用`assert`处理验证错误（可以继续）
- 提供清晰的错误消息

### 4. 日志记录

- 记录关键操作和状态变化
- 测试失败时输出详细日志
- 使用结构化日志便于分析

### 5. 性能考虑

- 并行运行独立测试
- 复用测试夹具（谨慎使用）
- 优化数据库操作

## 技术栈

- **测试框架**: Go testing
- **断言库**: testify/assert, testify/require
- **HTTP客户端**: net/http
- **WebSocket**: gorilla/websocket
- **Python**: Python 3.8+ (用于Worker)
- **容器**: Docker, Docker Compose
