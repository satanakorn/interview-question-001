package config

import (
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type App struct {
	Port        string
	CorsOrigins []string
	CorsMethods []string
	CorsHeaders []string
}

func LoadApp() (App, error) {
	port, err := requireEnv("PORT")
	if err != nil {
		return App{}, err
	}

	corsOrigins, err := splitEnv("CORS_ALLOW_ORIGINS")
	if err != nil {
		return App{}, err
	}

	corsMethods, err := splitEnv("CORS_ALLOW_METHODS")
	if err != nil {
		return App{}, err
	}

	corsHeaders, err := splitEnv("CORS_ALLOW_HEADERS")
	if err != nil {
		return App{}, err
	}

	return App{
		Port:        port,
		CorsOrigins: corsOrigins,
		CorsMethods: corsMethods,
		CorsHeaders: corsHeaders,
	}, nil
}

func ConnectDatabase() (*gorm.DB, error) {
	host, err := requireEnv("DB_HOST")
	if err != nil {
		return nil, err
	}

	port, err := requireEnv("DB_PORT")
	if err != nil {
		return nil, err
	}

	user, err := requireEnv("DB_USER")
	if err != nil {
		return nil, err
	}

	password, err := requireEnv("DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	databaseName, err := requireEnv("DB_NAME")
	if err != nil {
		return nil, err
	}

	sslMode, err := requireEnv("DB_SSLMODE")
	if err != nil {
		return nil, err
	}

	timezone, err := requireEnv("DB_TIMEZONE")
	if err != nil {
		return nil, err
	}

	connectionString := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, password, databaseName, port, sslMode, timezone,
	)

	return gorm.Open(postgres.Open(connectionString), &gorm.Config{})
}

func requireEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("missing env: %s", key)
	}
	return value, nil
}

func splitEnv(key string) ([]string, error) {
	value, err := requireEnv(key)
	if err != nil {
		return nil, err
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("missing env: %s", key)
	}

	return result, nil
}
