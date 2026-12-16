package configs

import (
	"fmt"
	"os"
)

type Config struct {
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	WebPort     string
	GRPCPort    string
	GraphQLPort string
}

func Load() Config {
	return Config{
		DBHost:      env("DB_HOST", "localhost"),
		DBPort:      env("DB_PORT", "5432"),
		DBUser:      env("DB_USER", "orders"),
		DBPassword:  env("DB_PASSWORD", "orders"),
		DBName:      env("DB_NAME", "orders"),
		WebPort:     env("WEB_PORT", "8000"),
		GRPCPort:    env("GRPC_PORT", "50051"),
		GraphQLPort: env("GRAPHQL_PORT", "8080"),
	}
}

func (c Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
