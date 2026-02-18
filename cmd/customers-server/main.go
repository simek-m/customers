package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/simek-m/customers/internal/customers"
	"github.com/simek-m/customers/internal/httpapi"
	"github.com/simek-m/customers/internal/storage"
	"github.com/simek-m/customers/internal/storage/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	// PortDefault is the default port for the HTTP API.
	PortDefault = "8080"
	// DBHostDefault is the default host for DB.
	DBHostDefault = "localhost"
	// DBPortDefault is the default port for DB.
	DBPortDefault = "3306"
	// DBUserDefault is the default DB user.
	DBUserDefault = "customers"
	// DBPassDefault is the default DB password.
	// NOTE: This is just for the convenience of this
	// simple example and is a terrible practice otherwise.
	DBPassDefault = "customers"
	// DBNameDefault is the default database name.
	DBNameDefault = "customers"
)

// Config holds the customers-server configuration.
type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
}

// LoadCfgFromEnv reads configuration from environment variables with defaults.
func LoadCfgFromEnv() *Config {
	return &Config{
		Port:       getEnvOrDefault("CUSTOMERS_PORT", PortDefault),
		DBHost:     getEnvOrDefault("DB_HOST", DBHostDefault),
		DBPort:     getEnvOrDefault("DB_PORT", DBPortDefault),
		DBName:     getEnvOrDefault("DB_NAME", DBNameDefault),
		DBUser:     getEnvOrDefault("DB_USER", DBUserDefault),
		DBPassword: getEnvOrDefault("DB_PASSWORD", DBPassDefault),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// handleSignals returns a context and its cancel function.
// The context is canceled on SIGINT, SIGTERM, or SIGQUIT signals.
func handleSignals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
}

func main() {
	// Configure structured logger to write to stderr.
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration from the environment.
	cfg := LoadCfgFromEnv()

	// Connect to the database.
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		panic(err)
	}
	if err := db.AutoMigrate(&model.Customer{}); err != nil {
		slog.Error("failed to migrate database", "error", err)
		panic(err)
	}

	// Initialize the DAL.
	store := storage.New(db)

	// Initialize customers service.
	svc := customers.NewService(store)

	// Handle graceful shutdown.
	ctx, cancel := handleSignals()
	defer cancel()

	// Start server and block until `ctx` canceled.
	api := httpapi.New(cfg.Port, svc)
	if err := api.ServeHTTP(ctx); err != nil {
		slog.Error("error", "error", err)
	}
}
