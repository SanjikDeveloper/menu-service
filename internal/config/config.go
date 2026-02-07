package config

import (
	"os"
	"strconv"
	"time"
)

// Config - application configuration
type Config struct {
	// Server
	ServerPort string

	// MongoDB
	MongoURI      string
	MongoDatabase string
	MongoMaxPool  uint64
	MongoMinPool  uint64

	// RabbitMQ
	RabbitMQURL string

	// Google Sheets
	GoogleSheetsCredentialsPath string

	// Timeouts
	MongoTimeout    time.Duration
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
}

// Load gets configuration from environment variables
func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),

		MongoURI:      getEnv("MONGO_URI", "mongodb://root:example@mongodb:27017"),
		MongoDatabase: getEnv("MONGO_DB", "menu_parser"),
		MongoMaxPool:  getEnvAsUint64("MONGO_MAX_POOL", 100),
		MongoMinPool:  getEnvAsUint64("MONGO_MIN_POOL", 10),

		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://admin:admin@rabbitmq:5672/"),

		GoogleSheetsCredentialsPath: getEnv("GOOGLE_SHEETS_CREDENTIALS", ""),

		MongoTimeout:    getEnvAsDuration("MONGO_TIMEOUT", 10*time.Second),
		RequestTimeout:  getEnvAsDuration("REQUEST_TIMEOUT", 30*time.Second),
		ShutdownTimeout: getEnvAsDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsUint64(key string, defaultValue uint64) uint64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseUint(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
