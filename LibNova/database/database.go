package database

import (
	"fmt"
	"time"

	"lms/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens a connection to a PostgreSQL database using the supplied configuration.
func Connect(dbConfig config.DatabaseConfig) (*gorm.DB, error) {
	// Check that the required database settings are provided.
	if dbConfig.Host == "" || dbConfig.Port == "" ||
		dbConfig.User == "" || dbConfig.Name == "" {
		return nil, fmt.Errorf("database configuration is incomplete for database: %s", dbConfig.Name)
	}

	// Build the PostgreSQL connection string from individual configuration values.
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Name,
		dbConfig.SSLMode,
	)

	// Open the PostgreSQL connection using GORM.
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database %s: %w", dbConfig.Name, err)
	}

	// Get the underlying SQL database connection.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get SQL database connection: %w", err)
	}

	// Configure the connection pool for better connection management.
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	// Verify that PostgreSQL is reachable.
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("database %s is not reachable: %w", dbConfig.Name, err)
	}

	return db, nil
}

// Close safely closes the underlying SQL database connection.
func Close(db *gorm.DB) error {
	// Do nothing when the database connection is nil.
	if db == nil {
		return nil
	}

	// Get the underlying SQL database connection.
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL database connection: %w", err)
	}

	// Close the database connection.
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	return nil
}
