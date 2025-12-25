package accessibility

import (
	"go.uber.org/dig"

	"github.com/moasq/go-b2b-starter/pkg/logger"
	"github.com/moasq/go-b2b-starter/pkg/speech/domain"
)

// Provider is the dependency injection provider for accessibility module.
type Provider struct {
	container *dig.Container
}

// NewProvider creates a new accessibility provider.
func NewProvider(container *dig.Container) *Provider {
	return &Provider{container: container}
}

// RegisterDependencies registers all accessibility module dependencies.
func (p *Provider) RegisterDependencies() error {
	// Register accessibility handler
	if err := p.container.Provide(func(
		speechService domain.SpeechService,
		log logger.Logger,
	) *Handler {
		return NewHandler(speechService, log)
	}); err != nil {
		return err
	}

	// Register accessibility routes
	if err := p.container.Provide(func(handler *Handler) *Routes {
		return NewRoutes(handler)
	}); err != nil {
		return err
	}

	return nil
}
