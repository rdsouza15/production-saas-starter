package cmd

import (
	"os"

	"go.uber.org/dig"

	"github.com/moasq/go-b2b-starter/pkg/logger"
	"github.com/moasq/go-b2b-starter/pkg/speech/domain"
	"github.com/moasq/go-b2b-starter/pkg/speech/infra"
)

// Init registers speech-related dependencies in the DI container.
func Init(container *dig.Container) error {
	// Register speech configuration
	if err := container.Provide(func() SpeechConfig {
		return LoadSpeechConfig()
	}); err != nil {
		return err
	}

	// Register Google Speech-to-Text client
	if err := container.Provide(func(cfg SpeechConfig, log logger.Logger) domain.SpeechService {
		if cfg.GoogleCloudAPIKey == "" {
			log.Warn("Google Cloud API key not configured for speech service", nil)
			return nil
		}
		return infra.NewGoogleSpeechClient(cfg.GoogleCloudAPIKey, log)
	}); err != nil {
		return err
	}

	return nil
}

// SpeechConfig holds configuration for speech services.
type SpeechConfig struct {
	GoogleCloudAPIKey string
	LanguageCode      string
	SampleRateHertz   int
}

// LoadSpeechConfig loads speech configuration from environment.
func LoadSpeechConfig() SpeechConfig {
	return SpeechConfig{
		GoogleCloudAPIKey: os.Getenv("GOOGLE_CLOUD_API_KEY"),
		LanguageCode:      getEnvOrDefault("SPEECH_LANGUAGE_CODE", "en-US"),
		SampleRateHertz:   16000,
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
