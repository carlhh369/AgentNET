# Decentralized Agent Scheduler - Orchestrator

去中心化AI Agent调度平台的编排器（Orchestrator）组件。

## 项目结构

```
.
├── cmd/                    # 应用程序入口
│   └── orchestrator/      # Orchestrator主程序
├── internal/              # 私有应用代码
│   ├── config/           # 配置管理
│   └── infrastructure/   # 基础设施层
│       ├── database/     # 数据库连接
│       ├── redis/        # Redis客户端
│       ├── kafka/        # Kafka客户端
│       └── logger/       # 日志框架
├── pkg/                   # 公共库代码
├── api/                   # API定义
└── config/               # 配置文件

```

## 技术栈

- **语言**: Go 1.21+
- **数据库**: PostgreSQL (使用GORM)
- **缓存**: Redis
- **消息队列**: Kafka
- **配置管理**: Viper
- **日志**: Zap

## 快速开始

### 前置要求

- Go 1.21 或更高版本
- Docker 和 Docker Compose (用于本地开发)

或者手动安装：
- PostgreSQL 14+
- Redis 6+
- Kafka 3+

### 启动基础设施服务

使用 Docker Compose 启动 PostgreSQL、Redis 和 Kafka：

```bash
docker-compose up -d
```

停止服务：

```bash
docker-compose down
```

### 安装依赖

```bash
make deps
```

### 配置

复制示例配置文件：

```bash
cp .env.example .env
```

编辑 `.env` 或 `config/config.yaml` 文件以配置数据库、Redis和Kafka连接。

### 运行

```bash
make run
```

或者构建后运行：

```bash
make build
./bin/orchestrator
```

## 开发

### 格式化代码

```bash
make fmt
```

### 运行测试

```bash
make test
```

### 清理构建产物

```bash
make clean
```

## 配置说明

配置可以通过以下方式提供（优先级从高到低）：

1. 环境变量（前缀 `ORCHESTRATOR_`）
2. 配置文件 `config/config.yaml`
3. 默认值

### 主要配置项

- `server.host`: 服务器监听地址
- `server.port`: 服务器监听端口
- `database.*`: PostgreSQL数据库配置
- `redis.*`: Redis配置
- `kafka.*`: Kafka配置
- `logger.level`: 日志级别 (debug, info, warn, error)

## License

MIT
