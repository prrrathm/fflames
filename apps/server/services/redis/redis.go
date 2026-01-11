package redis

import (
	"context"
	"fflames-server/config"
	"fflames-server/logger"
	"fmt"

	"github.com/go-redis/redis/v8"
)

var Client *redis.Client

// Initialize sets up the Redis client
func Initialize() error {
	Client = redis.NewClient(&redis.Options{
		Addr:     config.AppConfig.RedisURL,
		Password: config.AppConfig.RedisPassword,
		DB:       0, // use default DB
	})

	// Test connection
	ctx := context.Background()
	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Redis connection established successfully")
	return nil
}

// Close closes the Redis connection
func Close() error {
	if Client == nil {
		return nil
	}

	if err := Client.Close(); err != nil {
		return fmt.Errorf("failed to close Redis connection: %w", err)
	}

	logger.Info("Redis connection closed")
	return nil
}

// GetClient returns the Redis client instance
func GetClient() *redis.Client {
	return Client
}
