package rabbitmq

import (
	"fflames-server/config"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	Connection *amqp.Connection
	Channel    *amqp.Channel
)

// Initialize sets up the RabbitMQ connection and channel
func Initialize() error {
	if !config.AppConfig.RabbitMQEnabled {
		log.Println("RabbitMQ is disabled, skipping initialization")
		return nil
	}

	var err error
	Connection, err = amqp.Dial(config.AppConfig.RabbitMQURL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	Channel, err = Connection.Channel()
	if err != nil {
		return fmt.Errorf("failed to open RabbitMQ channel: %w", err)
	}

	log.Println("RabbitMQ connection established successfully")
	return nil
}

// Close closes the RabbitMQ connection and channel
func Close() error {
	var errs []error

	if Channel != nil {
		if err := Channel.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close RabbitMQ channel: %w", err))
		}
	}

	if Connection != nil {
		if err := Connection.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close RabbitMQ connection: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing RabbitMQ: %v", errs)
	}

	log.Println("RabbitMQ connection closed")
	return nil
}

// GetConnection returns the RabbitMQ connection instance
func GetConnection() *amqp.Connection {
	return Connection
}

// GetChannel returns the RabbitMQ channel instance
func GetChannel() *amqp.Channel {
	return Channel
}

// DeclareQueue declares a queue with the given name
func DeclareQueue(name string) (amqp.Queue, error) {
	if Channel == nil {
		return amqp.Queue{}, fmt.Errorf("RabbitMQ channel not initialized")
	}

	return Channel.QueueDeclare(
		name,  // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
}
