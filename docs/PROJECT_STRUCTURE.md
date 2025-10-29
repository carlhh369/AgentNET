# 项目结构说明

## 目录结构

```
.
├── cmd/                          # 应用程序入口点
│   └── orchestrator/            # Orchestrator主程序
│       └── main.go              # 程序入口，初始化所有组件
│
├── internal/                     # 私有应用代码（不可被外部导入）
│   ├── config/                  # 配置管理
│   │   └── config.go            # 使用Viper加载配置
│   │
│   └── infrastructure/          # 基础设施层
│       ├── database/            # PostgreSQL数据库
│       │   └── database.go      # GORM数据库连接和管理
│       ├── redis/               # Redis缓存
│       │   └── redis.go         # Redis客户端封装
│       ├── kafka/               # Kafka消息队列
│       │   └── kafka.go         # Kafka生产者和消费者
│       ├── logger/              # 日志框架
│       │   └── logger.go        # Zap日志封装
│       └── health/              # 健康检查
│           └── health.go        # 基础设施健康检查
│
├── pkg/                         # 公共库代码（可被外部导入）
│   └── .gitkeep
│
├── api/                         # API定义
│   └── .gitkeep                # OpenAPI/Swagger规范等
│
├── config/                      # 配置文件
│   └── config.yaml             # 默认配置文件
│
├── docs/                        # 文档
│   └── PROJECT_STRUCTURE.md    # 本文件
│
├── .env.example                 # 环境变量示例
├── .gitignore                   # Git忽略文件
├── docker-compose.yml           # Docker Compose配置
├── go.mod                       # Go模块定义
├── Makefile                     # Make命令
└── README.md                    # 项目说明
```

## 核心组件说明

### 1. 配置管理 (internal/config)

使用 Viper 库实现灵活的配置管理，支持：
- YAML配置文件
- 环境变量覆盖（前缀：`ORCHESTRATOR_`）
- 默认值

配置结构：
- `ServerConfig`: HTTP服务器配置
- `DatabaseConfig`: PostgreSQL数据库配置
- `RedisConfig`: Redis缓存配置
- `KafkaConfig`: Kafka消息队列配置
- `LoggerConfig`: 日志配置

### 2. 数据库层 (internal/infrastructure/database)

使用 GORM 作为 ORM 框架，提供：
- PostgreSQL连接管理
- 连接池配置
- 自动迁移支持
- 优雅关闭

连接池设置：
- 最大空闲连接：10
- 最大打开连接：100
- 连接最大生命周期：1小时

### 3. Redis缓存 (internal/infrastructure/redis)

使用 go-redis/v9 客户端，提供：
- Redis连接管理
- 基本操作封装（Set, Get, Delete, Exists）
- 连接健康检查
- 优雅关闭

### 4. Kafka消息队列 (internal/infrastructure/kafka)

使用 segmentio/kafka-go 客户端，提供：
- Kafka生产者（Writer）
- Kafka消费者（Reader）
- 消息发布接口
- 消息消费接口
- 优雅关闭

### 5. 日志框架 (internal/infrastructure/logger)

使用 Zap 高性能日志库，提供：
- 结构化日志
- JSON格式输出
- 可配置日志级别
- ISO8601时间格式

### 6. 健康检查 (internal/infrastructure/health)

提供基础设施组件的健康检查：
- 数据库连接检查
- Redis连接检查
- Kafka客户端检查

## 依赖管理

### 核心依赖

- `gorm.io/gorm`: ORM框架
- `gorm.io/driver/postgres`: PostgreSQL驱动
- `github.com/redis/go-redis/v9`: Redis客户端
- `github.com/segmentio/kafka-go`: Kafka客户端
- `github.com/spf13/viper`: 配置管理
- `go.uber.org/zap`: 日志框架

### 开发工具

- `make`: 构建和任务管理
- `docker-compose`: 本地开发环境

## 配置优先级

1. **环境变量**（最高优先级）
   - 格式：`ORCHESTRATOR_<SECTION>_<KEY>`
   - 示例：`ORCHESTRATOR_DATABASE_HOST=localhost`

2. **配置文件**
   - 位置：`./config/config.yaml` 或 `/etc/orchestrator/config.yaml`
   - 格式：YAML

3. **默认值**（最低优先级）
   - 在 `internal/config/config.go` 中定义

## 启动流程

1. 初始化日志系统
2. 加载配置（文件 + 环境变量）
3. 初始化数据库连接
4. 初始化Redis连接
5. 初始化Kafka客户端
6. 等待中断信号
7. 优雅关闭所有连接

## 本地开发

### 启动基础设施

```bash
make infra-up
```

这将启动：
- PostgreSQL (端口 5432)
- Redis (端口 6379)
- Kafka (端口 9092)

### 运行应用

```bash
make run
```

### 查看日志

```bash
make infra-logs
```

### 停止基础设施

```bash
make infra-down
```

## 下一步

后续任务将在此基础上实现：
- 数据模型定义
- Worker注册和连接管理
- 任务调度和执行
- API端点
- 等等...
