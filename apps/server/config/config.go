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

	// Storage/Bucket Configuration
	BucketMode           string // "local" or "gcp"
	GCPProjectID         string
	GCPBucketName        string
	GCPCredentialsFile   string
	LocalBucketPath      string // Path to local bucket directory
	VideoChunkDurationMs int    // Duration of each video chunk in milliseconds
	VideoVerbose         bool   // Enable verbose ffmpeg and video processing logs

	// GeoIP Configuration
	GeoIPEnabled bool
	GeoIPDBPath  string // Path to GeoLite2-City.mmdb file
}

var AppConfig *Config

func init() {
	AppConfig = &Config{
		Port:                 "8080",
		Host:                 "localhost",
		Env:                  "development",
		StaticDir:            "../client/static",
		TemplatesDir:         "../client/templates",
		CORSEnabled:          true,
		CORSAllowedOrigins:   "*",
		DatabaseURL:          "",
		RedisURL:             "localhost:6379",
		RedisPassword:        "",
		KafkaBrokers:         []string{"localhost:9092"},
		KafkaEnabled:         false,
		RabbitMQURL:          "amqp://guest:guest@localhost:5672/",
		RabbitMQEnabled:      false,
		TypesenseHost:        "localhost",
		TypesensePort:        "8108",
		TypesenseAPIKey:      "",
		TypesenseEnabled:     false,
		BucketMode:           "local",
		GCPProjectID:         "",
		GCPBucketName:        "fflames-video-chunks",
		GCPCredentialsFile:   "",
		LocalBucketPath:      "./bucket",
		VideoChunkDurationMs: 4000,  // 4 seconds per chunk
		VideoVerbose:         false, // Disable verbose ffmpeg logs by default
		GeoIPEnabled:         false,
		GeoIPDBPath:          "./GeoLite2-City.mmdb",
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

		// Remove inline comments (e.g., "value # comment")
		if idx := strings.Index(value, "#"); idx != -1 {
			value = strings.TrimSpace(value[:idx])
		}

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
		case "BUCKET_MODE":
			AppConfig.BucketMode = value
		case "GCP_PROJECT_ID":
			AppConfig.GCPProjectID = value
		case "GCP_BUCKET_NAME":
			AppConfig.GCPBucketName = value
		case "GCP_CREDENTIALS_FILE":
			AppConfig.GCPCredentialsFile = value
		case "LOCAL_BUCKET_PATH":
			AppConfig.LocalBucketPath = value
		case "VIDEO_CHUNK_DURATION_MS":
			if val := value; val != "" {
				var duration int
				fmt.Sscanf(val, "%d", &duration)
				if duration > 0 {
					AppConfig.VideoChunkDurationMs = duration
				}
			}
		case "VIDEO_VERBOSE":
			AppConfig.VideoVerbose = value == "true"
		case "GEOIP_ENABLED":
			AppConfig.GeoIPEnabled = value == "true"
		case "GEOIP_DB_PATH":
			AppConfig.GeoIPDBPath = value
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
