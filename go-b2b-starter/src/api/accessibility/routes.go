package accessibility

import (
	"github.com/gin-gonic/gin"

	serverDomain "github.com/moasq/go-b2b-starter/server/domain"
)

// Routes handles accessibility API route registration.
type Routes struct {
	handler *Handler
}

// NewRoutes creates a new Routes instance.
func NewRoutes(handler *Handler) *Routes {
	return &Routes{
		handler: handler,
	}
}

// RegisterRoutes registers all accessibility routes.
func (r *Routes) RegisterRoutes(router *gin.RouterGroup, resolver serverDomain.MiddlewareResolver) {
	accessibilityGroup := router.Group("/accessibility")

	// Health check - no auth required
	accessibilityGroup.GET("/health", r.handler.HealthCheck)

	// Public transcribe endpoint (transcription works for everyone, RAG only for authenticated users)
	accessibilityGroup.POST("/transcribe", r.handler.TranscribeSpeech)

	// Protected routes - require authentication and organization context
	protectedGroup := accessibilityGroup.Group("")
	protectedGroup.Use(
		resolver.Get("auth"),
		resolver.Get("org_context"),
	)
	{
		// Intent analysis with RAG
		protectedGroup.POST("/analyze-intent", r.handler.AnalyzeIntentWithRAG)
	}
}

// Routes returns a RouteRegistrar function compatible with the server interface.
func (r *Routes) Routes(router *gin.RouterGroup, resolver serverDomain.MiddlewareResolver) {
	r.RegisterRoutes(router, resolver)
}
