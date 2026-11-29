package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// DatabaseConfig contains PostgreSQL connection settings.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// ServiceConfig contains the ports of all five applications.
type ServiceConfig struct {
	BookPort      string
	MemberPort    string
	BorrowingPort string
	AuthPort      string
	GatewayPort   string
}

// ConsulConfig contains service discovery settings.
type ConsulConfig struct {
	Address string
}

// HTTPConfig contains shared HTTP client and resilience settings.
type HTTPConfig struct {
	TimeoutSeconds int
	MaxRetries     int
	BreakerLimit   int
}

// JWTConfig contains JWT security settings.
type JWTConfig struct {
	Secret          string
	ExpirationHours int
}

// AdminConfig contains the predefined Admin login settings.
type AdminConfig struct {
	Username string
	Password string
}

// Config contains the complete application configuration.
type Config struct {
	BookDB      DatabaseConfig
	MemberDB    DatabaseConfig
	BorrowingDB DatabaseConfig

	Services ServiceConfig
	Consul   ConsulConfig
	HTTP     HTTPConfig
	JWT      JWTConfig

	Admin AdminConfig
}

// Load reads application settings from environment variables.
func Load() (*Config, error) {
	// Load the .env file when it exists.
	// External environment variables can also be used.
	_ = godotenv.Load()

	config := &Config{
		// Book database configuration.
		BookDB: DatabaseConfig{
			Host:     getEnv("BOOK_DB_HOST", "localhost"),
			Port:     getEnv("BOOK_DB_PORT", "5432"),
			User:     getEnv("BOOK_DB_USER", ""),
			Password: getEnv("BOOK_DB_PASSWORD", ""),
			Name:     getEnv("BOOK_DB_NAME", ""),
			SSLMode:  getEnv("BOOK_DB_SSLMODE", "disable"),
		},

		// Member database configuration.
		// Member profiles and member login credentials use this database.
		MemberDB: DatabaseConfig{
			Host:     getEnv("MEMBER_DB_HOST", "localhost"),
			Port:     getEnv("MEMBER_DB_PORT", "5432"),
			User:     getEnv("MEMBER_DB_USER", ""),
			Password: getEnv("MEMBER_DB_PASSWORD", ""),
			Name:     getEnv("MEMBER_DB_NAME", ""),
			SSLMode:  getEnv("MEMBER_DB_SSLMODE", "disable"),
		},

		// Borrowing database configuration.
		BorrowingDB: DatabaseConfig{
			Host:     getEnv("BORROWING_DB_HOST", "localhost"),
			Port:     getEnv("BORROWING_DB_PORT", "5432"),
			User:     getEnv("BORROWING_DB_USER", ""),
			Password: getEnv("BORROWING_DB_PASSWORD", ""),
			Name:     getEnv("BORROWING_DB_NAME", ""),
			SSLMode:  getEnv("BORROWING_DB_SSLMODE", "disable"),
		},

		// Application service ports.
		Services: ServiceConfig{
			BookPort:      getEnv("BOOK_SERVICE_PORT", "8081"),
			MemberPort:    getEnv("MEMBER_SERVICE_PORT", "8082"),
			BorrowingPort: getEnv("BORROWING_SERVICE_PORT", "8083"),
			AuthPort:      getEnv("AUTH_SERVICE_PORT", "8084"),
			GatewayPort:   getEnv("GATEWAY_PORT", "8080"),
		},

		// Consul service discovery configuration.
		Consul: ConsulConfig{
			Address: getEnv("CONSUL_ADDRESS", ""),
		},

		// Shared HTTP client configuration.
		HTTP: HTTPConfig{
			TimeoutSeconds: getIntEnv("HTTP_TIMEOUT_SECONDS", 5),
			MaxRetries:     getIntEnv("HTTP_MAX_RETRIES", 3),
			BreakerLimit:   getIntEnv("CIRCUIT_BREAKER_LIMIT", 5),
		},

		// JWT configuration.
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", ""),
			ExpirationHours: getIntEnv("JWT_EXPIRATION_HOURS", 1),
		},

		// Predefined Admin credentials.
		Admin: AdminConfig{
			Username: getEnv("ADMIN_USERNAME", "admin"),
			Password: getEnv("ADMIN_PASSWORD", ""),
		},
	}

	return config, nil
}

// getEnv returns an environment variable or its default value.
func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}

// getIntEnv returns an integer environment variable or its default value.
func getIntEnv(key string, defaultValue int) int {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return number
}
