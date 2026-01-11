package kafka

import (
	"context"
	"fflames-server/config"
	"fflames-server/logger"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

var (
	Writer *kafka.Writer
	// Reader can be initialized for specific topics as needed
)

// Initialize sets up the Kafka writer
func Initialize() error {
	if !config.AppConfig.KafkaEnabled {
		logger.Info("Kafka is disabled, skipping initialization")
		return nil
	}

	Writer = &kafka.Writer{
		Addr:         kafka.TCP(config.AppConfig.KafkaBrokers...),
		Balancer:     &kafka.LeastBytes{},
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
	}

	// Test connection by checking if brokers are reachable
	conn, err := kafka.DialContext(context.Background(), "tcp", config.AppConfig.KafkaBrokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka: %w", err)
	}
	defer conn.Close()

	logger.Info("Kafka connection established successfully")
	return nil
}

// Close closes the Kafka writer
func Close() error {
	if Writer == nil {
		return nil
	}

	if err := Writer.Close(); err != nil {
		return fmt.Errorf("failed to close Kafka writer: %w", err)
	}

	logger.Info("Kafka writer closed")
	return nil
}

// GetWriter returns the Kafka writer instance
func GetWriter() *kafka.Writer {
	return Writer
}

// NewReader creates a new Kafka reader for a specific topic
func NewReader(topic string, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  config.AppConfig.KafkaBrokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
}
