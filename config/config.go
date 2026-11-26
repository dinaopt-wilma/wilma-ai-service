package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

type ProviderType string

const (
	ProviderOpenAI ProviderType = "openai"
	ProviderOllama ProviderType = "ollama"
)

type Config struct {
	RabbitMQURL      string
	RabbitMQQueue    string
	ProviderType     ProviderType
	ProviderAPIKey   string
	ProviderBaseURL  string
	ProviderModel    string
	ReconnectDelayMS int
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		log.Printf("Error loading .env file")
	}

	cfg := &Config{
		RabbitMQURL:      getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitMQQueue:    getEnv("RABBITMQ_QUEUE", "ai_prompts"),
		ProviderType:     ProviderType(getEnv("PROVIDER_TYPE", "openai")),
		ProviderAPIKey:   getEnv("PROVIDER_API_KEY", ""),
		ProviderBaseURL:  getEnv("PROVIDER_BASE_URL", ""),
		ProviderModel:    getEnv("PROVIDER_MODEL", "gpt-5.6-terra"),
		ReconnectDelayMS: getEnvInt("RECONNECT_DELAY_MS", 5000),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.RabbitMQURL == "" {
		return fmt.Errorf("RABBITMQ_URL is required")
	}
	if c.RabbitMQQueue == "" {
		return fmt.Errorf("RABBITMQ_QUEUE is required")
	}

	validProviders := map[ProviderType]bool{
		ProviderOpenAI: true,
		ProviderOllama: true,
	}
	if !validProviders[c.ProviderType] {
		return fmt.Errorf("invalid PROVIDER_TYPE: %s", c.ProviderType)
	}

	if c.ProviderType != ProviderOllama && c.ProviderAPIKey == "" {
		return fmt.Errorf("PROVIDER_API_KEY is required for %s", c.ProviderType)
	}

	return nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}

	result, err := strconv.Atoi(val)
	if err != nil {
		log.Printf("Warning: invalid integer value for %s: %q, using default %d", key, val, defaultVal)
		return defaultVal
	}

	return result
}
