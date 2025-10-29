package health

import (
	"context"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/database"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
)

// HealthChecker checks the health of infrastructure components
type HealthChecker struct {
	db    *database.Database
	redis *redis.RedisClient
	kafka *kafka.KafkaClient
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *database.Database, redis *redis.RedisClient, kafka *kafka.KafkaClient) *HealthChecker {
	return &HealthChecker{
		db:    db,
		redis: redis,
		kafka: kafka,
	}
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Component string `json:"component"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
}

// CheckAll checks the health of all components
func (h *HealthChecker) CheckAll() []HealthStatus {
	statuses := []HealthStatus{}

	// Check database
	statuses = append(statuses, h.checkDatabase())

	// Check Redis
	statuses = append(statuses, h.checkRedis())

	// Check Kafka
	statuses = append(statuses, h.checkKafka())

	return statuses
}

func (h *HealthChecker) checkDatabase() HealthStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB.DB()
	if err != nil {
		return HealthStatus{
			Component: "database",
			Status:    "unhealthy",
			Message:   err.Error(),
		}
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return HealthStatus{
			Component: "database",
			Status:    "unhealthy",
			Message:   err.Error(),
		}
	}

	return HealthStatus{
		Component: "database",
		Status:    "healthy",
	}
}

func (h *HealthChecker) checkRedis() HealthStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.redis.Ping(ctx).Err(); err != nil {
		return HealthStatus{
			Component: "redis",
			Status:    "unhealthy",
			Message:   err.Error(),
		}
	}

	return HealthStatus{
		Component: "redis",
		Status:    "healthy",
	}
}

func (h *HealthChecker) checkKafka() HealthStatus {
	// Basic check - Kafka client is initialized
	if h.kafka == nil {
		return HealthStatus{
			Component: "kafka",
			Status:    "unhealthy",
			Message:   "kafka client not initialized",
		}
	}

	return HealthStatus{
		Component: "kafka",
		Status:    "healthy",
	}
}
