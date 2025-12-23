package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ABBaseURL       string
	ABClientID      string
	ABClientSecret  string
	ServiceURL      string
	EventHandlerURL string
	InsecureSkipTLS bool
}

func LoadConfig() (*Config, error) {
	// Optional: load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	insecureSkipTLS := strings.ToLower(os.Getenv("INSECURE_SKIP_TLS"))
	eventHandlerURL := os.Getenv("EVENT_HANDLER_URL")
	if eventHandlerURL == "" {
		eventHandlerURL = "localhost:6565"
	}
	cfg := &Config{
		ABBaseURL:       os.Getenv("AB_BASE_URL"),
		ABClientID:      os.Getenv("AB_CLIENT_ID"),
		ABClientSecret:  os.Getenv("AB_CLIENT_SECRET"),
		ServiceURL:      os.Getenv("SERVICE_URL"),
		EventHandlerURL: eventHandlerURL,
		InsecureSkipTLS: insecureSkipTLS == "true" || insecureSkipTLS == "1",
	}

	if cfg.ABBaseURL == "" {
		return nil, fmt.Errorf("AB_BASE_URL is required")
	}
	if cfg.ABClientID == "" {
		return nil, fmt.Errorf("AB_CLIENT_ID is required")
	}
	if cfg.ABClientSecret == "" {
		return nil, fmt.Errorf("AB_CLIENT_SECRET is required")
	}
	if cfg.ServiceURL == "" {
		return nil, fmt.Errorf("SERVICE_URL is required")
	}

	return cfg, nil
}
