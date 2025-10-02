package main

import (
	"context"
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/ai-service/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/ai-service/service"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/ai-service/service/providers"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func displayBanner() {
	banner := `
    _    ___       ____                  _          
   / \  |_ _|     / ___|  ___ _ ____   _(_) ___ ___ 
  / _ \  | |_____\___ \ / _ \ '__\ \ / / |/ __/ _ \
 / ___ \ | |_____|___) |  __/ |   \ V /| | (_|  __/
/_/   \_\___|    |____/ \___|_|    \_/ |_|\___\___|

`
	fmt.Print(banner)
}

func main() {
	displayBanner()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	provider := createProvider(cfg)

	rabbitMQ := service.NewRabbitMQService(
		cfg.RabbitMQURL,
		cfg.RabbitMQQueue,
		cfg.ReconnectDelayMS,
		provider,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutdown signal received")
		cancel()
	}()

	log.Printf("Starting AI service with provider: %s", cfg.ProviderType)

	if err := rabbitMQ.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("Service error: %v", err)
	}

	_ = rabbitMQ.Close()
	log.Println("Service stopped")
}

func createProvider(cfg *config.Config) service.LLMProvider {
	switch cfg.ProviderType {
	case config.ProviderOpenAI:
		return providers.NewOpenAIProvider(cfg.ProviderAPIKey, cfg.ProviderBaseURL, cfg.ProviderModel)
	case config.ProviderOllama:
		return providers.NewOllamaProvider(cfg.ProviderBaseURL, cfg.ProviderModel)
	case config.ProviderGemini:
		return providers.NewGeminiProvider(cfg.ProviderAPIKey, cfg.ProviderModel)
	case config.ProviderAnthropic:
		return providers.NewAnthropicProvider(cfg.ProviderAPIKey, cfg.ProviderModel)
	default:
		log.Fatalf("Unknown provider type: %s", cfg.ProviderType)
		return nil
	}
}
