package kafka

import (
	"context"
	"fmt"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/config"
	"github.com/segmentio/kafka-go"
)

// KafkaClient wraps Kafka producer and consumer
type KafkaClient struct {
	writer *kafka.Writer
	config config.KafkaConfig
}

// NewKafkaClient creates a new Kafka client
func NewKafkaClient(cfg config.KafkaConfig) (*KafkaClient, error) {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Topic:    cfg.Topic,
		Balancer: &kafka.LeastBytes{},
	}

	return &KafkaClient{
		writer: writer,
		config: cfg,
	}, nil
}

// Close closes the Kafka client
func (k *KafkaClient) Close() error {
	if k.writer != nil {
		return k.writer.Close()
	}
	return nil
}

// Publish publishes a message to Kafka
func (k *KafkaClient) Publish(ctx context.Context, key, value []byte) error {
	msg := kafka.Message{
		Key:   key,
		Value: value,
	}

	if err := k.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// NewConsumer creates a new Kafka consumer
func (k *KafkaClient) NewConsumer(groupID string, topics []string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: k.config.Brokers,
		GroupID: groupID,
		Topic:   topics[0],
	})
}

// ConsumeMessages consumes messages from Kafka
func (k *KafkaClient) ConsumeMessages(ctx context.Context, reader *kafka.Reader, handler func([]byte) error) error {
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return fmt.Errorf("failed to fetch message: %w", err)
		}

		if err := handler(msg.Value); err != nil {
			return fmt.Errorf("failed to handle message: %w", err)
		}

		if err := reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("failed to commit message: %w", err)
		}
	}
}
