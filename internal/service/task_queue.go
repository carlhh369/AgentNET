package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"go.uber.org/zap"
)

const (
	// TaskQueueTopic is the Kafka topic for task queue
	TaskQueueTopic = "task-queue"
	
	// TaskQueueConsumerGroup is the consumer group for task queue
	TaskQueueConsumerGroup = "task-scheduler"
)

// TaskQueue defines the interface for task queue operations
type TaskQueue interface {
	// Enqueue adds a task to the queue
	Enqueue(ctx context.Context, task *domain.Task) error
	
	// Dequeue retrieves and processes tasks from the queue
	Dequeue(ctx context.Context, handler TaskHandler) error
	
	// Close closes the queue
	Close() error
}

// TaskHandler is a function that processes a task from the queue
type TaskHandler func(ctx context.Context, task *domain.Task) error

// kafkaTaskQueue implements TaskQueue using Kafka
type kafkaTaskQueue struct {
	kafkaClient *kafka.KafkaClient
	logger      *zap.Logger
}

// NewTaskQueue creates a new task queue using Kafka
func NewTaskQueue(kafkaClient *kafka.KafkaClient, logger *zap.Logger) TaskQueue {
	return &kafkaTaskQueue{
		kafkaClient: kafkaClient,
		logger:      logger,
	}
}

// Enqueue adds a task to the Kafka queue
func (q *kafkaTaskQueue) Enqueue(ctx context.Context, task *domain.Task) error {
	if task == nil {
		return fmt.Errorf("task cannot be nil")
	}
	
	// Serialize task to JSON
	taskData, err := json.Marshal(task)
	if err != nil {
		q.logger.Error("Failed to marshal task",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to marshal task: %w", err)
	}
	
	// Use task ID as key for partitioning
	key := []byte(task.ID)
	
	// Publish to Kafka
	if err := q.kafkaClient.Publish(ctx, key, taskData); err != nil {
		q.logger.Error("Failed to enqueue task",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to enqueue task: %w", err)
	}
	
	q.logger.Info("Task enqueued successfully",
		zap.String("task_id", task.ID),
		zap.String("template_id", task.TemplateID),
		zap.String("user_id", task.UserID),
	)
	
	return nil
}

// Dequeue retrieves and processes tasks from the Kafka queue
func (q *kafkaTaskQueue) Dequeue(ctx context.Context, handler TaskHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}
	
	// Create a Kafka consumer
	reader := q.kafkaClient.NewConsumer(TaskQueueConsumerGroup, []string{TaskQueueTopic})
	defer reader.Close()
	
	q.logger.Info("Starting task queue consumer",
		zap.String("topic", TaskQueueTopic),
		zap.String("consumer_group", TaskQueueConsumerGroup),
	)
	
	// Process messages
	messageHandler := func(data []byte) error {
		// Deserialize task
		var task domain.Task
		if err := json.Unmarshal(data, &task); err != nil {
			q.logger.Error("Failed to unmarshal task",
				zap.Error(err),
			)
			return fmt.Errorf("failed to unmarshal task: %w", err)
		}
		
		q.logger.Debug("Task dequeued",
			zap.String("task_id", task.ID),
			zap.String("template_id", task.TemplateID),
		)
		
		// Process task using handler
		if err := handler(ctx, &task); err != nil {
			q.logger.Error("Failed to process task",
				zap.String("task_id", task.ID),
				zap.Error(err),
			)
			return fmt.Errorf("failed to process task: %w", err)
		}
		
		q.logger.Info("Task processed successfully",
			zap.String("task_id", task.ID),
		)
		
		return nil
	}
	
	// Start consuming messages
	return q.kafkaClient.ConsumeMessages(ctx, reader, messageHandler)
}

// Close closes the task queue
func (q *kafkaTaskQueue) Close() error {
	q.logger.Info("Closing task queue")
	return q.kafkaClient.Close()
}
