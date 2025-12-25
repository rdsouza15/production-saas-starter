package accessibility

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/moasq/go-b2b-starter/pkg/api/response"
	"github.com/moasq/go-b2b-starter/pkg/auth"
	"github.com/moasq/go-b2b-starter/pkg/logger"
	speechdomain "github.com/moasq/go-b2b-starter/pkg/speech/domain"
)

// Handler provides accessibility features including speech-to-text and intent recognition.
type Handler struct {
	speechService speechdomain.SpeechService
	logger        logger.Logger
}

// NewHandler creates a new accessibility handler.
func NewHandler(
	speechService speechdomain.SpeechService,
	log logger.Logger,
) *Handler {
	return &Handler{
		speechService: speechService,
		logger:        log,
	}
}

// TranscribeSpeech transcribes audio to text and provides intent suggestions.
// @Summary Transcribe speech to text
// @Description Converts audio input to text transcript and suggests user intents based on the content.
// @Tags accessibility
// @Accept json
// @Produce json
// @Param request body speechdomain.TranscriptionRequest true "Audio and language settings"
// @Success 200 {object} map[string]any "Transcription and intent analysis results"
// @Failure 400 {object} map[string]any "Invalid request"
// @Failure 500 {object} map[string]any "Transcription or intent analysis failed"
// @Router /accessibility/transcribe [post]
func (h *Handler) TranscribeSpeech(c *gin.Context) {
	// Note: This endpoint is public for accessibility purposes.
	// Authentication can be added later if needed.

	var req speechdomain.TranscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid transcription request", map[string]any{
			"error": err.Error(),
		})
		response.Error(c, http.StatusBadRequest, "invalid request payload", err)
		return
	}

	// Validate request
	if strings.TrimSpace(req.AudioBase64) == "" {
		response.Error(c, http.StatusBadRequest, "audio_base64 is required", nil)
		return
	}

	// Set default language
	if strings.TrimSpace(req.Language) == "" {
		req.Language = "en-US"
	}

	ctx := c.Request.Context()

	// Step 1: Transcribe audio
	transcript, confidence, err := h.speechService.TranscribeAudio(
		ctx,
		req.AudioBase64,
		req.AudioMimeType,
		req.Language,
	)
	if err != nil {
		h.logger.Error("speech transcription failed", map[string]any{
			"error":     err.Error(),
			"mime_type": req.AudioMimeType,
		})
		response.Error(c, http.StatusInternalServerError, "transcription failed", err)
		return
	}

	h.logger.Info("transcription completed successfully", map[string]any{
		"confidence":  confidence,
		"text_length": len(transcript),
	})

	// Step 2: Generate intent suggestions (simplified version for now)
	// In production, this would call LLM + RAG
	intents := h.generateIntentSuggestions(transcript)

	response.Success(c, http.StatusOK, gin.H{
		"transcript":  transcript,
		"confidence":  confidence,
		"language":    req.Language,
		"intents":     intents,
		"duration_ms": 0, // Could calculate from audio if available
	})
}

// generateIntentSuggestions creates intent suggestions from transcript.
// In production, this would use LLM + RAG for more accurate results.
func (h *Handler) generateIntentSuggestions(transcript string) []speechdomain.IntentSuggestion {
	// Simple keyword-based suggestions (replace with LLM in production)
	lowerTranscript := strings.ToLower(transcript)

	suggestions := []speechdomain.IntentSuggestion{}

	// Pattern matching for common intents
	if strings.Contains(lowerTranscript, "meeting") || strings.Contains(lowerTranscript, "appointment") {
		suggestions = append(suggestions, speechdomain.IntentSuggestion{
			Intent:      "schedule_meeting",
			Confidence:  0.85,
			Description: "User wants to schedule a meeting or appointment",
		})
	}

	if strings.Contains(lowerTranscript, "document") || strings.Contains(lowerTranscript, "file") {
		suggestions = append(suggestions, speechdomain.IntentSuggestion{
			Intent:      "manage_document",
			Confidence:  0.80,
			Description: "User wants to upload or access a document",
		})
	}

	if strings.Contains(lowerTranscript, "help") || strings.Contains(lowerTranscript, "support") {
		suggestions = append(suggestions, speechdomain.IntentSuggestion{
			Intent:      "request_help",
			Confidence:  0.90,
			Description: "User is requesting assistance",
		})
	}

	// If no patterns matched, create a generic intent
	if len(suggestions) == 0 {
		suggestions = append(suggestions, speechdomain.IntentSuggestion{
			Intent:      "general_query",
			Confidence:  0.6,
			Description: "User is making a general inquiry",
		})
	}

	return suggestions
}

// AnalyzeIntentWithRAG analyzes user intent using RAG context.
// This endpoint would be called after transcription to get refined intent analysis.
// @Summary Analyze intent with RAG context
// @Description Provides intent analysis using RAG-retrieved documents for context.
// @Tags accessibility
// @Accept json
// @Produce json
// @Param request body speechdomain.IntentRequest true "Transcript and optional RAG context"
// @Success 200 {object} speechdomain.IntentResponse "Intent analysis results"
// @Failure 400 {object} map[string]any "Invalid request"
// @Failure 500 {object} map[string]any "Intent analysis failed"
// @Router /accessibility/analyze-intent [post]
func (h *Handler) AnalyzeIntentWithRAG(c *gin.Context) {
	reqCtx := auth.GetRequestContext(c)
	if reqCtx == nil {
		response.Error(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var req speechdomain.IntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request payload", err)
		return
	}

	// In production, this would:
	// 1. Embed the transcript
	// 2. Search RAG documents for context
	// 3. Call LLM with transcript + context to get refined intent
	// 4. Return structured intent response

	// For now, return a placeholder response
	resp := speechdomain.IntentResponse{
		PrimaryIntent: &speechdomain.IntentSuggestion{
			Intent:      "placeholder",
			Confidence:  0.5,
			Description: "RAG-based intent analysis not yet implemented",
		},
		RequiresClarification: true,
		ClarifyingQuestions: []string{
			"Could you rephrase that?",
			"What would you like to do?",
		},
	}

	response.Success(c, http.StatusOK, resp)
}

// HealthCheck returns the health status of speech service.
// @Summary Health check for speech service
// @Description Verifies that the speech service is operational.
// @Tags accessibility
// @Produce json
// @Success 200 {object} map[string]any "Service status"
// @Router /accessibility/health [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	status := "healthy"
	statusCode := http.StatusOK

	if h.speechService == nil {
		status = "degraded"
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, gin.H{
		"status":  status,
		"service": "accessibility",
	})
}
