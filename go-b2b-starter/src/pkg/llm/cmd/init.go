package cmd

import (
	"os"

	"go.uber.org/dig"

	"github.com/moasq/go-b2b-starter/pkg/llm/domain"
	"github.com/moasq/go-b2b-starter/pkg/llm/infra"
	loggerDomain "github.com/moasq/go-b2b-starter/pkg/logger/domain"
)

func Init(container *dig.Container) error {
	// Register LLMClient based on LLM_PROVIDER environment variable
	// Defaults to openai if not specified for backward compatibility
	if err := container.Provide(func(logger loggerDomain.Logger) (domain.LLMClient, error) {
		provider := os.Getenv("LLM_PROVIDER")
		if provider == "" {
			provider = "openai"
		}

		switch provider {
		case "gemini":
			config := infra.NewGeminiConfig()
			return infra.NewGeminiClient(config, logger)
		case "openai":
			fallthrough
		default:
			config := infra.NewLLMConfig()
			return infra.NewOpenAIClient(config, logger)
		}
	}); err != nil {
		return err
	}

	// Also register LLMService for backward compatibility
	return container.Provide(func(client domain.LLMClient) domain.LLMService {
		return client
	})
}