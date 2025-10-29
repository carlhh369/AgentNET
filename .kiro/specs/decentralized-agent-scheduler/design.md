# 设计文档

## 概述

去中心化AI Agent调度平台采用分布式架构，由三个主要组件构成：Orchestrator（编排器）、Worker（执行器）和Client（客户端）。系统设计遵循微服务架构原则，支持云原生部署和水平扩展。

### 核心设计原则

1. **解耦性**: Worker注册和连接使用不同的传输层，任务提交和执行完全异步
2. **可扩展性**: 支持能力匹配器和调度算法的插件化扩展
3. **可靠性**: 持久化存储任务状态和结果，支持故障恢复
4. **开放性**: 提供SDK让开发者快速开发定制化Worker

## 架构

### 系统架构图

```mermaid
graph TB
    subgraph "Client Layer"
        C1[Client 1]
        C2[Client 2]
        CN[Client N]
    end
    
    subgraph "Cloud Infrastructure"
        LB[Load Balancer]
        
        subgraph "Orchestrator Cluster"
            O1[Orchestrator Instance 1]
            O2[Orchestrator Instance 2]
            ON[Orchestrator Instance N]
        end
        
        subgraph "Data Layer"
            DB[(Database)]
            MQ[Message Queue]
            Cache[Redis Cache]
        end
    end
    
    subgraph "Decentralized Worker Network"
        W1[Worker 1]
        W2[Worker 2]
        WN[Worker N]
    end
    
    C1 -->|HTTP/REST| LB
    C2 -->|HTTP/REST| LB
    CN -->|HTTP/REST| LB
    
    LB --> O1
    LB --> O2
    LB --> ON
    
    O1 --> DB
    O2 --> DB
    ON --> DB
    
    O1 --> MQ
    O2 --> MQ
    ON --> MQ
    
    O1 --> Cache
    O2 --> Cache
    ON --> Cache
    
    W1 -->|WebSocket| O1
    W2 -->|WebSocket| O2
    WN -->|WebSocket| ON
    
    W1 -.->|Registration HTTP| LB
    W2 -.->|Registration HTTP| LB
    WN -.->|Registration HTTP| LB
```

### 组件职责

#### Orchestrator
- Worker注册和认证管理
- Worker连接和健康检查
- 任务接收、验证和调度
- 工作流依赖管理
- 结果汇总和持久化
- 账户信息查询服务

#### Worker
- 向Orchestrator注册
- 维持与Orchestrator的连接
- 接收并执行任务
- 上报执行进度和结果

#### Client
- 提交任务请求
- 查询任务状态和结果
- 查询账户信息

## 组件和接口

### 1. Worker管理模块

#### WorkerRegistry（Worker注册器）

**职责**: 处理Worker注册请求，生成和管理认证凭证

**接口**:
```typescript
interface WorkerRegistry {
  // 注册新Worker
  registerWorker(request: WorkerRegistrationRequest): Promise<WorkerRegistrationResponse>
  
  // 更新Worker能力
  updateCapabilities(workerId: string, capabilities: WorkerCapabilities): Promise<void>
  
  // 验证Worker凭证
  validateCredentials(workerId: string, token: string): Promise<boolean>
}

interface WorkerRegistrationRequest {
  accountId: string
  capabilities: WorkerCapabilities
  metadata: Record<string, any>
}

interface WorkerRegistrationResponse {
  workerId: string
  token: string
  connectionEndpoint: string
}

interface WorkerCapabilities {
  tags: string[]
  description: string
  customAttributes: Record<string, any>
}
```

#### WorkerConnectionManager（Worker连接管理器）

**职责**: 管理Worker的WebSocket连接，监控连接健康状态

**接口**:
```typescript
interface WorkerConnectionManager {
  // 建立Worker连接
  connect(workerId: string, token: string): Promise<Connection>
  
  // 断开Worker连接
  disconnect(workerId: string): Promise<void>
  
  // 获取Worker连接状态
  getConnectionStatus(workerId: string): ConnectionStatus
  
  // 健康检查
  healthCheck(): Promise<void>
}

enum ConnectionStatus {
  CONNECTED = 'connected',
  DISCONNECTED = 'disconnected',
  RECONNECTING = 'reconnecting'
}
```

#### WorkerStateManager（Worker状态管理器）

**职责**: 跟踪和更新Worker的工作状态

**接口**:
```typescript
interface WorkerStateManager {
  // 获取Worker状态
  getState(workerId: string): Promise<WorkerState>
  
  // 更新Worker状态
  setState(workerId: string, state: WorkerStatus): Promise<void>
  
  // 获取可用Worker列表
  getAvailableWorkers(capabilities?: WorkerCapabilities): Promise<string[]>
}

enum WorkerStatus {
  IDLE = 'idle',
  BUSY = 'busy',
  OFFLINE = 'offline'
}

interface WorkerState {
  workerId: string
  status: WorkerStatus
  capabilities: WorkerCapabilities
  currentTaskId?: string
  lastHeartbeat: Date
}
```

### 2. 任务管理模块

#### TaskTemplate（任务模版）

**职责**: 定义任务的配置和执行规则

**数据结构**:
```typescript
interface TaskTemplate {
  templateId: string
  name: string
  requiredTags: string[]
  workerRedundancy: number
  workflow?: WorkflowDefinition
  errorHandling: ErrorHandlingStrategy
  timeout: number
}

interface WorkflowDefinition {
  subtasks: SubtaskDefinition[]
  dependencies: TaskDependency[]
}

interface SubtaskDefinition {
  subtaskId: string
  templateId: string
  requiredTags: string[]
}

interface TaskDependency {
  subtaskId: string
  dependsOn: string[]
}

enum ErrorHandlingStrategy {
  RETRY = 'retry',
  FAIL_FAST = 'fail_fast',
  REASSIGN = 'reassign'
}
```

#### TaskSubmissionService（任务提交服务）

**职责**: 接收和验证任务请求，生成任务实例

**接口**:
```typescript
interface TaskSubmissionService {
  // 提交任务
  submitTask(request: TaskSubmissionRequest): Promise<TaskSubmissionResponse>
  
  // 创建定时任务
  scheduleTask(request: ScheduledTaskRequest): Promise<string>
  
  // 取消任务
  cancelTask(taskId: string, userId: string): Promise<void>
}

interface TaskSubmissionRequest {
  userId: string
  templateId: string
  parameters: Record<string, any>
  priority?: number
}

interface TaskSubmissionResponse {
  taskId: string
  status: TaskStatus
  submittedAt: Date
}

interface ScheduledTaskRequest extends TaskSubmissionRequest {
  schedule: CronExpression
}
```

#### TaskScheduler（任务调度器）

**职责**: 根据Worker能力和状态分配任务

**接口**:
```typescript
interface TaskScheduler {
  // 调度任务
  schedule(task: Task): Promise<ScheduleResult>
  
  // 设置调度策略
  setStrategy(strategy: SchedulingStrategy): void
}

interface SchedulingStrategy {
  // 选择Worker
  selectWorkers(
    task: Task,
    availableWorkers: WorkerState[],
    count: number
  ): Promise<string[]>
}

interface ScheduleResult {
  taskId: string
  assignedWorkers: string[]
  scheduledAt: Date
}

// 内置调度策略
class RoundRobinStrategy implements SchedulingStrategy { }
class LoadBalancingStrategy implements SchedulingStrategy { }
class PriorityBasedStrategy implements SchedulingStrategy { }
```

#### CapabilityMatcher（能力匹配器）

**职责**: 判断Worker能力是否满足任务需求

**接口**:
```typescript
interface CapabilityMatcher {
  // 匹配Worker
  match(
    taskRequirements: TaskRequirements,
    workerCapabilities: WorkerCapabilities
  ): Promise<MatchResult>
}

interface TaskRequirements {
  requiredTags: string[]
  customCriteria?: Record<string, any>
}

interface MatchResult {
  matched: boolean
  score: number
  reason?: string
}

// 内置匹配器实现
class TagBasedMatcher implements CapabilityMatcher { }
class LLMBasedMatcher implements CapabilityMatcher { }
```

#### WorkflowEngine（工作流引擎）

**职责**: 管理工作流任务的执行和依赖关系

**接口**:
```typescript
interface WorkflowEngine {
  // 启动工作流
  startWorkflow(workflowTask: Task): Promise<void>
  
  // 处理子任务完成事件
  onSubtaskComplete(subtaskId: string, result: TaskResult): Promise<void>
  
  // 获取工作流状态
  getWorkflowStatus(workflowId: string): Promise<WorkflowStatus>
}

interface WorkflowStatus {
  workflowId: string
  completedSubtasks: string[]
  pendingSubtasks: string[]
  failedSubtasks: string[]
  overallStatus: TaskStatus
}
```

### 3. 任务执行模块

#### TaskExecutionMonitor（任务执行监控器）

**职责**: 监控任务执行状态，处理超时和失败

**接口**:
```typescript
interface TaskExecutionMonitor {
  // 开始监控任务
  startMonitoring(taskId: string, workerId: string): Promise<void>
  
  // 更新任务进度
  updateProgress(taskId: string, progress: TaskProgress): Promise<void>
  
  // 处理任务完成
  handleCompletion(taskId: string, result: TaskResult): Promise<void>
  
  // 处理任务失败
  handleFailure(taskId: string, error: TaskError): Promise<void>
}

interface TaskProgress {
  percentage: number
  message: string
  timestamp: Date
}

interface TaskResult {
  taskId: string
  workerId: string
  output: any
  completedAt: Date
}

interface TaskError {
  code: string
  message: string
  details?: any
}
```

#### ResultAggregator（结果聚合器）

**职责**: 汇总多个Worker的执行结果

**接口**:
```typescript
interface ResultAggregator {
  // 添加Worker结果
  addResult(taskId: string, workerId: string, result: any): Promise<void>
  
  // 检查是否所有结果已收集
  isComplete(taskId: string): Promise<boolean>
  
  // 聚合结果
  aggregate(taskId: string): Promise<AggregatedResult>
}

interface AggregatedResult {
  taskId: string
  results: WorkerResult[]
  aggregatedOutput: any
  completedAt: Date
}

interface WorkerResult {
  workerId: string
  output: any
  executionTime: number
}
```

### 4. 数据持久化模块

#### TaskRepository（任务仓库）

**职责**: 持久化任务数据

**接口**:
```typescript
interface TaskRepository {
  // 创建任务
  create(task: Task): Promise<void>
  
  // 更新任务状态
  updateStatus(taskId: string, status: TaskStatus): Promise<void>
  
  // 保存任务结果
  saveResult(taskId: string, result: AggregatedResult): Promise<void>
  
  // 查询任务
  findById(taskId: string): Promise<Task | null>
  
  // 查询用户任务历史
  findByUserId(userId: string, options: QueryOptions): Promise<Task[]>
}

enum TaskStatus {
  PENDING = 'pending',
  SCHEDULED = 'scheduled',
  RUNNING = 'running',
  COMPLETED = 'completed',
  FAILED = 'failed',
  TIMEOUT = 'timeout',
  CANCELLED = 'cancelled'
}

interface Task {
  taskId: string
  userId: string
  templateId: string
  parameters: Record<string, any>
  status: TaskStatus
  assignedWorkers: string[]
  result?: AggregatedResult
  createdAt: Date
  updatedAt: Date
}
```

#### WorkRecordRepository（工作记录仓库）

**职责**: 持久化Worker工作记录

**接口**:
```typescript
interface WorkRecordRepository {
  // 创建工作记录
  create(record: WorkRecord): Promise<void>
  
  // 查询Worker工作记录
  findByWorkerId(workerId: string, options: QueryOptions): Promise<WorkRecord[]>
  
  // 统计Worker工作量
  getWorkerStats(workerId: string, timeRange: TimeRange): Promise<WorkerStats>
}

interface WorkRecord {
  recordId: string
  workerId: string
  taskId: string
  startTime: Date
  endTime: Date
  status: TaskStatus
  executionTime: number
}

interface WorkerStats {
  totalTasks: number
  successfulTasks: number
  failedTasks: number
  totalExecutionTime: number
  averageExecutionTime: number
}
```

### 5. 查询服务模块

#### AccountQueryService（账户查询服务）

**职责**: 提供用户和Worker的账户信息查询

**接口**:
```typescript
interface AccountQueryService {
  // 查询用户账户信息
  getUserAccount(userId: string): Promise<UserAccountInfo>
  
  // 查询Worker账户信息
  getWorkerAccount(workerId: string): Promise<WorkerAccountInfo>
}

interface UserAccountInfo {
  userId: string
  taskHistory: TaskSummary[]
  statistics: UserStatistics
}

interface WorkerAccountInfo {
  workerId: string
  capabilities: WorkerCapabilities
  workHistory: WorkRecord[]
  statistics: WorkerStats
}

interface TaskSummary {
  taskId: string
  templateId: string
  status: TaskStatus
  submittedAt: Date
  completedAt?: Date
}

interface UserStatistics {
  totalTasksSubmitted: number
  completedTasks: number
  failedTasks: number
  pendingTasks: number
}
```

### 6. Worker SDK

#### SDK核心接口

**职责**: 简化Worker开发，提供标准化的集成方式

**接口**:
```typescript
class WorkerSDK {
  constructor(config: WorkerConfig)
  
  // 注册Worker
  async register(): Promise<void>
  
  // 连接到Orchestrator
  async connect(): Promise<void>
  
  // 设置任务处理器
  onTask(handler: TaskHandler): void
  
  // 上报任务进度
  async reportProgress(taskId: string, progress: number, message: string): Promise<void>
  
  // 上报任务结果
  async reportResult(taskId: string, result: any): Promise<void>
  
  // 上报任务失败
  async reportFailure(taskId: string, error: Error): Promise<void>
  
  // 断开连接
  async disconnect(): Promise<void>
}

interface WorkerConfig {
  orchestratorUrl: string
  accountId: string
  capabilities: WorkerCapabilities
  reconnectStrategy?: ReconnectStrategy
}

type TaskHandler = (task: TaskPayload) => Promise<any>

interface TaskPayload {
  taskId: string
  templateId: string
  parameters: Record<string, any>
}
```

## 数据模型

### 核心实体关系图

```mermaid
erDiagram
    USER ||--o{ TASK : submits
    WORKER ||--o{ WORK_RECORD : creates
    TASK ||--o{ WORK_RECORD : generates
    TASK ||--o{ SUBTASK : contains
    TASK }o--|| TASK_TEMPLATE : based_on
    WORKER ||--o{ WORKER_CAPABILITY : has
    
    USER {
        string userId PK
        string accountId
        datetime createdAt
    }
    
    WORKER {
        string workerId PK
        string accountId
        string status
        datetime lastHeartbeat
        datetime registeredAt
    }
    
    WORKER_CAPABILITY {
        string workerId FK
        string tag
        string description
        json customAttributes
    }
    
    TASK_TEMPLATE {
        string templateId PK
        string name
        json requiredTags
        int workerRedundancy
        json workflowDefinition
        string errorHandling
        int timeout
    }
    
    TASK {
        string taskId PK
        string userId FK
        string templateId FK
        string status
        json parameters
        json result
        datetime createdAt
        datetime updatedAt
    }
    
    SUBTASK {
        string subtaskId PK
        string parentTaskId FK
        string templateId FK
        string status
        json dependencies
    }
    
    WORK_RECORD {
        string recordId PK
        string workerId FK
        string taskId FK
        datetime startTime
        datetime endTime
        string status
        int executionTime
    }
```

## 错误处理

### 错误处理策略

1. **RETRY（重试）**: 任务失败后自动重试，最多重试3次
2. **FAIL_FAST（快速失败）**: 任务失败后立即标记为失败，不重试
3. **REASSIGN（重新分配）**: 任务失败后分配给其他Worker

### 错误类型

```typescript
enum ErrorType {
  WORKER_TIMEOUT = 'worker_timeout',
  WORKER_DISCONNECTED = 'worker_disconnected',
  TASK_VALIDATION_FAILED = 'task_validation_failed',
  CAPABILITY_MISMATCH = 'capability_mismatch',
  NO_AVAILABLE_WORKERS = 'no_available_workers',
  EXECUTION_ERROR = 'execution_error'
}
```

### 错误处理流程

```mermaid
stateDiagram-v2
    [*] --> TaskRunning
    TaskRunning --> ErrorDetected: Error Occurs
    ErrorDetected --> CheckStrategy: Evaluate Strategy
    
    CheckStrategy --> Retry: RETRY Strategy
    CheckStrategy --> FailFast: FAIL_FAST Strategy
    CheckStrategy --> Reassign: REASSIGN Strategy
    
    Retry --> RetryCount: Check Retry Count
    RetryCount --> TaskRunning: Count < Max
    RetryCount --> TaskFailed: Count >= Max
    
    Reassign --> FindWorker: Find Alternative Worker
    FindWorker --> TaskRunning: Worker Found
    FindWorker --> TaskFailed: No Worker Available
    
    FailFast --> TaskFailed
    TaskFailed --> [*]
    TaskRunning --> TaskCompleted: Success
    TaskCompleted --> [*]
```

## 测试策略

### 单元测试

- 测试各个组件的核心逻辑
- 模拟外部依赖（数据库、消息队列）
- 覆盖率目标：80%以上

### 集成测试

- 测试组件间的交互
- 测试数据库操作
- 测试消息队列通信

### 端到端测试

- 模拟完整的任务提交和执行流程
- 测试Worker注册和连接
- 测试工作流执行

### 性能测试

- 并发任务处理能力
- Worker连接数量上限
- 数据库查询性能

## 部署架构

### 云原生部署

```mermaid
graph TB
    subgraph "Kubernetes Cluster"
        subgraph "Ingress"
            ING[Ingress Controller]
        end
        
        subgraph "Application Layer"
            SVC1[Orchestrator Service]
            POD1[Orchestrator Pod 1]
            POD2[Orchestrator Pod 2]
            PODN[Orchestrator Pod N]
            HPA[Horizontal Pod Autoscaler]
        end
        
        subgraph "Data Layer"
            PG[PostgreSQL StatefulSet]
            REDIS[Redis StatefulSet]
            KAFKA[Kafka StatefulSet]
        end
        
        subgraph "Monitoring"
            PROM[Prometheus]
            GRAF[Grafana]
        end
    end
    
    ING --> SVC1
    SVC1 --> POD1
    SVC1 --> POD2
    SVC1 --> PODN
    
    HPA -.->|Scale| SVC1
    
    POD1 --> PG
    POD1 --> REDIS
    POD1 --> KAFKA
    
    POD2 --> PG
    POD2 --> REDIS
    POD2 --> KAFKA
    
    PODN --> PG
    PODN --> REDIS
    PODN --> KAFKA
    
    POD1 -.->|Metrics| PROM
    POD2 -.->|Metrics| PROM
    PODN -.->|Metrics| PROM
    
    PROM --> GRAF
```

### 扩展策略

1. **水平扩展**: 基于CPU和内存使用率自动扩展Orchestrator实例
2. **数据库分片**: 按用户ID或任务ID进行数据分片
3. **缓存策略**: 使用Redis缓存Worker状态和任务状态
4. **消息队列**: 使用Kafka处理异步任务调度

### 监控指标

- Orchestrator实例数量和健康状态
- Worker连接数量和状态分布
- 任务提交速率和完成速率
- 任务平均执行时间
- 错误率和超时率
- 数据库连接池使用率
- 消息队列积压情况

## 安全考虑

### 认证和授权

- Worker注册时生成JWT token
- 所有API请求需要携带有效token
- 基于角色的访问控制（RBAC）

### 数据加密

- 传输层使用TLS/SSL加密
- 敏感数据（token、密码）使用AES加密存储

### 审计日志

- 记录所有关键操作（注册、任务提交、状态变更）
- 日志包含时间戳、操作者、操作类型、结果

## 技术栈

### Orchestrator
- **语言**: Go
- **框架**: Gin (HTTP) + Gorilla WebSocket
- **数据库**: PostgreSQL
- **缓存**: Redis
- **消息队列**: Kafka
- **ORM**: GORM

### Worker SDK
- **语言**: Python
- **通信**: websocket-client 或 python-socketio
- **HTTP客户端**: requests 或 httpx

### 部署
- **容器化**: Docker
- **编排**: Kubernetes
- **监控**: Prometheus + Grafana
- **日志**: ELK Stack (Elasticsearch, Logstash, Kibana)
