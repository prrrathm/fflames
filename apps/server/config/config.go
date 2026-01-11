package config

import (
	"bufio"
	"fflames-server/logger"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port               string
	Host               string
	Env                string
	StaticDir          string
	TemplatesDir       string
	CORSEnabled        bool
	CORSAllowedOrigins string

	// Database
	DatabaseURL string

	// Redis
	RedisURL      string
	RedisPassword string

	// Kafka
	KafkaBrokers []string
	KafkaEnabled bool

	// RabbitMQ
	RabbitMQURL     string
	RabbitMQEnabled bool

	// Typesense
	TypesenseHost    string
	TypesensePort    string
	TypesenseAPIKey  string
	TypesenseEnabled bool
}

var AppConfig *Config

func init() {
	AppConfig = &Config{
		Port:               "8080",
		Host:               "localhost",
		Env:                "development",
		StaticDir:          "../client/static",
		TemplatesDir:       "../client/templates",
		CORSEnabled:        true,
		CORSAllowedOrigins: "*",
		DatabaseURL:        "",
		RedisURL:           "localhost:6379",
		RedisPassword:      "",
		KafkaBrokers:       []string{"localhost:9092"},
		KafkaEnabled:       false,
		RabbitMQURL:        "amqp://guest:guest@localhost:5672/",
		RabbitMQEnabled:    false,
		TypesenseHost:      "localhost",
		TypesensePort:      "8108",
		TypesenseAPIKey:    "",
		TypesenseEnabled:   false,
	}
}

func Load(envFile string) error {
	file, err := os.Open(envFile)
	if err != nil {
		logger.Warn("Could not open env file, using default config", "file", envFile, "error", err)
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Set config values
		switch key {
		case "PORT":
			AppConfig.Port = value
		case "HOST":
			AppConfig.Host = value
		case "ENV":
			AppConfig.Env = value
		case "STATIC_DIR":
			AppConfig.StaticDir = value
		case "TEMPLATES_DIR":
			AppConfig.TemplatesDir = value
		case "CORS_ENABLED":
			AppConfig.CORSEnabled = value == "true"
		case "CORS_ALLOWED_ORIGINS":
			AppConfig.CORSAllowedOrigins = value
		case "DATABASE_URL":
			AppConfig.DatabaseURL = value
		case "REDIS_URL":
			AppConfig.RedisURL = value
		case "REDIS_PASSWORD":
			AppConfig.RedisPassword = value
		case "KAFKA_BROKERS":
			AppConfig.KafkaBrokers = strings.Split(value, ",")
		case "KAFKA_ENABLED":
			AppConfig.KafkaEnabled = value == "true"
		case "RABBITMQ_URL":
			AppConfig.RabbitMQURL = value
		case "RABBITMQ_ENABLED":
			AppConfig.RabbitMQEnabled = value == "true"
		case "TYPESENSE_HOST":
			AppConfig.TypesenseHost = value
		case "TYPESENSE_PORT":
			AppConfig.TypesensePort = value
		case "TYPESENSE_API_KEY":
			AppConfig.TypesenseAPIKey = value
		case "TYPESENSE_ENABLED":
			AppConfig.TypesenseEnabled = value == "true"
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading %s: %w", envFile, err)
	}

	logger.Info("Configuration loaded", "file", envFile)
	return nil
}

func (c *Config) GetAddress() string {
	return c.Host + ":" + c.Port
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}
