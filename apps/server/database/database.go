package database

import (
	"context"
	"fflames-server/config"
	"fflames-server/logger"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

var (
	DB      *gorm.DB
	PgxPool *pgxpool.Pool
)

// Initialize sets up the database connection using GORM and pgx pool
func Initialize() error {
	if config.AppConfig.DatabaseURL == "" {
		logger.Warn("DATABASE_URL not set, skipping database initialization")
		return nil
	}

	var err error

	// Initialize GORM connection
	gormConfig := &gorm.Config{}
	if config.AppConfig.IsDevelopment() {
		gormConfig.Logger = gormLogger.Default.LogMode(gormLogger.Info)
	} else {
		gormConfig.Logger = gormLogger.Default.LogMode(gormLogger.Error)
	}

	DB, err = gorm.Open(postgres.Open(config.AppConfig.DatabaseURL), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database with GORM: %w", err)
	}

	// Get underlying SQL database to configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// Initialize pgx pool for raw queries
	PgxPool, err = pgxpool.New(context.Background(), config.AppConfig.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to create pgx pool: %w", err)
	}

	// Test pgx connection
	if err := PgxPool.Ping(context.Background()); err != nil {
		return fmt.Errorf("failed to ping database with pgx: %w", err)
	}

	logger.Info("Database connections established successfully (GORM + pgx)")
	return nil
}

// Close closes the database connections
func Close() error {
	var errs []error

	// Close pgx pool
	if PgxPool != nil {
		PgxPool.Close()
		logger.Info("pgx pool closed")
	}

	// Close GORM connection
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to get database instance: %w", err))
		} else {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("failed to close database connection: %w", err))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing database connections: %v", errs)
	}

	logger.Info("Database connections closed")
	return nil
}

// Migrate runs database migrations for the given models
func Migrate(models ...interface{}) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	if err := DB.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	logger.Info("Database migration completed successfully")
	return nil
}

// GetDB returns the GORM database instance
func GetDB() *gorm.DB {
	return DB
}

// GetPgxPool returns the pgx connection pool for raw SQL queries
func GetPgxPool() *pgxpool.Pool {
	return PgxPool
}
