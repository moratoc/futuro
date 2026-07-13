package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL     string
	ServerPort      int
	APIKey          string
	LogLevel        string
	OTLPEndpoint    string
	AMLBlockedNames []string
	WebhookEndpoint string
	WebhookSecret   string
	DemoMode        bool
}

func Load() (*Config, error) {
	port, err := strconv.Atoi(getEnv("SERVER_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("SERVER_PORT inválido: %w", err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL é obrigatório")
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("API_KEY é obrigatório")
	}

	return &Config{
		DatabaseURL:     dbURL,
		ServerPort:      port,
		APIKey:          apiKey,
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		OTLPEndpoint:    getEnv("OTLP_ENDPOINT", ""),
		WebhookEndpoint: getEnv("WEBHOOK_ENDPOINT", ""),
		WebhookSecret:   getEnv("WEBHOOK_SECRET", ""),
		DemoMode:        getEnv("DEMO_MODE", "false") == "true",
		AMLBlockedNames: []string{
			// Lista seed de nomes bloqueados para o stub AML
			"JOHN SANCTIONS DOE",
			"TERROR FINANCING CORP",
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
