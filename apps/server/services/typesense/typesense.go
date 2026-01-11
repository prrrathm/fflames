package typesense

import (
	"context"
	"fflames-server/config"
	"fflames-server/logger"
	"fmt"

	"github.com/typesense/typesense-go/typesense"
	"github.com/typesense/typesense-go/typesense/api"
	"github.com/typesense/typesense-go/typesense/api/pointer"
)

var Client *typesense.Client

// Initialize sets up the Typesense client and creates collections
func Initialize() error {
	if !config.AppConfig.TypesenseEnabled {
		logger.Info("Typesense is disabled, skipping initialization")
		return nil
	}

	if config.AppConfig.TypesenseAPIKey == "" {
		return fmt.Errorf("TYPESENSE_API_KEY is required when Typesense is enabled")
	}

	Client = typesense.NewClient(
		typesense.WithServer(fmt.Sprintf("http://%s:%s", config.AppConfig.TypesenseHost, config.AppConfig.TypesensePort)),
		typesense.WithAPIKey(config.AppConfig.TypesenseAPIKey),
	)

	// Create collections for Session and AccessLogs
	if err := createCollections(); err != nil {
		return fmt.Errorf("failed to create Typesense collections: %w", err)
	}

	logger.Info("Typesense connection established successfully")
	return nil
}

// createCollections creates the Session and AccessLogs collections
func createCollections() error {
	ctx := context.Background()

	// Create Session collection
	sessionSchema := &api.CollectionSchema{
		Name: "sessions",
		Fields: []api.Field{
			{
				Name: "session_id",
				Type: "string",
			},
			{
				Name: "cookie_id",
				Type: "string",
			},
			{
				Name:     "user_agent",
				Type:     "string",
				Optional: pointer.True(),
			},
			{
				Name: "created_at",
				Type: "int64",
			},
			{
				Name: "updated_at",
				Type: "int64",
			},
		},
		DefaultSortingField: pointer.String("created_at"),
	}

	if _, err := Client.Collections().Create(ctx, sessionSchema); err != nil {
		// Collection might already exist, log and continue
		logger.Warn("Session collection creation", "error", err)
	} else {
		logger.Info("Session collection created successfully")
	}

	// Create AccessLogs collection
	accessLogsSchema := &api.CollectionSchema{
		Name: "access_logs",
		Fields: []api.Field{
			{
				Name: "content_id",
				Type: "int64",
			},
			{
				Name: "accessor_user_id",
				Type: "int64",
			},
			{
				Name:     "req_data",
				Type:     "string",
				Optional: pointer.True(),
			},
			{
				Name:     "res_data",
				Type:     "string",
				Optional: pointer.True(),
			},
			{
				Name: "created_at",
				Type: "int64",
			},
		},
		DefaultSortingField: pointer.String("created_at"),
	}

	if _, err := Client.Collections().Create(ctx, accessLogsSchema); err != nil {
		// Collection might already exist, log and continue
		logger.Warn("AccessLogs collection creation", "error", err)
	} else {
		logger.Info("AccessLogs collection created successfully")
	}

	return nil
}

// Close is a placeholder for consistency with other services
func Close() error {
	if Client == nil {
		return nil
	}

	logger.Info("Typesense client closed")
	return nil
}

// GetClient returns the Typesense client instance
func GetClient() *typesense.Client {
	return Client
}
