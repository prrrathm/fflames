package main

import (
	"fflames-server/config"
	"fflames-server/database"
	"fflames-server/middlewares"
	"fflames-server/routes"
	"fflames-server/services/kafka"
	"fflames-server/services/rabbitmq"
	"fflames-server/services/redis"
	"fflames-server/views"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Load configuration from .env file
	if err := config.Load(".env"); err != nil {
		log.Printf("Error loading config: %v", err)
	}

	log.Printf("Environment: %s", config.AppConfig.Env)
	log.Printf("Static directory: %s", config.AppConfig.StaticDir)
	log.Printf("Templates directory: %s", config.AppConfig.TemplatesDir)

	// Initialize database
	if err := database.Initialize(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Initialize Redis
	if err := redis.Initialize(); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer func() {
		if err := redis.Close(); err != nil {
			log.Printf("Error closing Redis: %v", err)
		}
	}()

	// Initialize Kafka
	if err := kafka.Initialize(); err != nil {
		log.Fatalf("Failed to initialize Kafka: %v", err)
	}
	defer func() {
		if err := kafka.Close(); err != nil {
			log.Printf("Error closing Kafka: %v", err)
		}
	}()

	// Initialize RabbitMQ
	if err := rabbitmq.Initialize(); err != nil {
		log.Fatalf("Failed to initialize RabbitMQ: %v", err)
	}
	defer func() {
		if err := rabbitmq.Close(); err != nil {
			log.Printf("Error closing RabbitMQ: %v", err)
		}
	}()

	// Initialize templates
	if err := views.InitTemplates(); err != nil {
		log.Fatalf("Error loading templates: %v", err)
	}

	// Create a new HTTP multiplexer
	mux := http.NewServeMux()

	// Setup all application routes
	routes.SetupRoutes(mux)

	// Apply global middlewares
	handler := middlewares.Recovery(
		middlewares.CORS(mux),
	)

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start the server in a goroutine
	address := config.AppConfig.GetAddress()
	server := &http.Server{
		Addr:    ":" + config.AppConfig.Port,
		Handler: handler,
	}

	go func() {
		log.Printf("Server starting on http://%s", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-stop
	log.Println("Shutting down server gracefully...")
}
