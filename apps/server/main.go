package main

import (
	"fflames-server/config"
	"fflames-server/database"
	"fflames-server/logger"
	"fflames-server/middlewares"
	"fflames-server/routes"
	"fflames-server/services/kafka"
	"fflames-server/services/rabbitmq"
	"fflames-server/services/redis"
	"fflames-server/services/typesense"
	"fflames-server/utils/geo"
	"fflames-server/views"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Initialize colored logger
	logger.Initialize()

	// Display banner
	banner := "\n" +
		"(    (    (              *        (     \n" +
		" )\\ ) )\\ ) )\\ )   (     (  `       )\\ )  \n" +
		"(()/((()/((()/(   )\\    )\\))(  (  (()/(  \n" +
		" /(_))/(_))/(_)|(((_)( ((_)()(\\ )\\  /(_)) \n" +
		"(_))_(_))_(_))  )\\ _ )\\(_()((_|(_)(_))   \n" +
		"| |_ | |_ | |   (_)_\\(_)  \\/  | __/ __|  \n" +
		"| __|| __|| |__  / _ \\ | |\\/| | _|\\__ \\  \n" +
		"|_|  |_|  |____|/_/ \\_\\|_|  |_|___|___|  \n"
	logger.Banner(banner)

	// Load configuration from .env file
	if err := config.Load(".env"); err != nil {
		logger.Error("Error loading config", "error", err)
	}

	logger.Info("Environment", "env", config.AppConfig.Env)
	logger.Info("Static directory", "path", config.AppConfig.StaticDir)
	logger.Info("Templates directory", "path", config.AppConfig.TemplatesDir)

	// Initialize GeoIP database (optional - for session geolocation)
	if config.AppConfig.GeoIPEnabled {
		if err := geo.Init(config.AppConfig.GeoIPDBPath); err != nil {
			logger.Warn("Failed to initialize GeoIP database - geolocation will be disabled", "error", err)
		} else {
			logger.Info("GeoIP database loaded", "path", config.AppConfig.GeoIPDBPath)
			defer geo.Close()
		}
	}

	// Initialize database
	if err := database.Initialize(); err != nil {
		logger.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := database.Close(); err != nil {
			logger.Error("Error closing database", "error", err)
		}
	}()

	// Run database migrations (Session and AccessLogs are in Typesense)
	// NOTE: AutoMigrate is disabled - use manual migrations instead (make migrate-up)
	// if err := database.Migrate(
	// 	&models.User{},
	// 	&models.Content{},
	// 	&models.ContentGroup{},
	// ); err != nil {
	// 	log.Fatalf("Failed to run database migrations: %v", err)
	// }

	// Initialize Redis
	if err := redis.Initialize(); err != nil {
		logger.Error("Failed to initialize Redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redis.Close(); err != nil {
			logger.Error("Error closing Redis", "error", err)
		}
	}()

	// Initialize Typesense
	if err := typesense.Initialize(); err != nil {
		logger.Error("Failed to initialize Typesense", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := typesense.Close(); err != nil {
			logger.Error("Error closing Typesense", "error", err)
		}
	}()

	// Initialize Kafka
	if err := kafka.Initialize(); err != nil {
		logger.Error("Failed to initialize Kafka", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := kafka.Close(); err != nil {
			logger.Error("Error closing Kafka", "error", err)
		}
	}()

	// Initialize RabbitMQ
	if err := rabbitmq.Initialize(); err != nil {
		logger.Error("Failed to initialize RabbitMQ", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := rabbitmq.Close(); err != nil {
			logger.Error("Error closing RabbitMQ", "error", err)
		}
	}()

	// Initialize templates
	if err := views.InitTemplates(); err != nil {
		logger.Error("Error loading templates", "error", err)
		os.Exit(1)
	}

	// Create a new HTTP multiplexer
	mux := http.NewServeMux()

	// Setup all application routes
	routes.SetupRoutes(mux)

	// Apply global middlewares
	handler := middlewares.Recovery(
		middlewares.CORS(
			middlewares.Logger(mux),
		),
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
		logger.Info("Server starting", "address", "http://"+address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	<-stop
	logger.Info("Shutting down server gracefully...")
}
