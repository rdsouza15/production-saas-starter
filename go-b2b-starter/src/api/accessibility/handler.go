package accessibility

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	cognitiveservices "github.com/moasq/go-b2b-starter/app/example_cognitive/app/services"
	cognitivedomain "github.com/moasq/go-b2b-starter/app/example_cognitive/domain"
	"github.com/moasq/go-b2b-starter/pkg/api/response"
	"github.com/moasq/go-b2b-starter/pkg/auth"
	llmdomain "github.com/moasq/go-b2b-starter/pkg/llm/domain"
	"github.com/moasq/go-b2b-starter/pkg/logger"
	speechdomain "github.com/moasq/go-b2b-starter/pkg/speech/domain"
)

// Handler provides accessibility features including speech-to-text and intent recognition.
type Handler struct {
	speechService    speechdomain.SpeechService
	ragService       cognitiveservices.RAGService
	embeddingService cognitiveservices.EmbeddingService
	llmService       llmdomain.LLMService
	logger           logger.Logger
}

// NewHandler creates a new accessibility handler.
func NewHandler(
	speechService speechdomain.SpeechService,
	ragService cognitiveservices.RAGService,
	embeddingService cognitiveservices.EmbeddingService,
	llmService llmdomain.LLMService,
	log logger.Logger,
) *Handler {
	return &Handler{
		speechService:    speechService,
		ragService:       ragService,
		embeddingService: embeddingService,
		llmService:       llmService,
		logger:           log,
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

	// Step 2: Analyze intent with LLM (and optionally RAG if user is authenticated)
	// Try to get request context for RAG, but continue without it if not available
	var ragContext string
	reqCtx := auth.GetRequestContext(c)

	h.logger.Info("RAG context check", map[string]any{
		"reqCtx_nil": reqCtx == nil,
		"user_id": func() string {
			if reqCtx != nil && reqCtx.Identity != nil {
				return reqCtx.Identity.UserID
			} else {
				return "nil"
			}
		}(),
		"org_id": func() string {
			if reqCtx != nil {
				return fmt.Sprintf("%d", reqCtx.OrganizationID)
			} else {
				return "nil"
			}
		}(),
	})

	if reqCtx != nil {
		// User is authenticated, try to use RAG for enhanced intent analysis
		h.logger.Info("attempting RAG search", map[string]any{
			"user_id":    reqCtx.Identity.UserID,
			"account_id": reqCtx.AccountID,
			"org_id":     reqCtx.OrganizationID,
			"transcript": transcript,
		})

		similarDocs, err := h.embeddingService.SearchSimilarDocuments(
			ctx,
			reqCtx.OrganizationID,
			transcript,
			3, // maxDocs
		)
		if err != nil {
			h.logger.Error("failed to search documents for RAG context", map[string]any{
				"error":  err.Error(),
				"org_id": reqCtx.OrganizationID,
			})
		} else if len(similarDocs) > 0 {
			ragContext = buildContextFromSimilarDocuments(similarDocs)
			h.logger.Info("retrieved documents for transcription context", map[string]any{
				"document_count": len(similarDocs),
			})
		} else {
			h.logger.Info("RAG search returned no documents", map[string]any{
				"org_id": reqCtx.OrganizationID,
			})
		}
	} else {
		h.logger.Info("no authenticated user context - skipping RAG search", nil)
	}

	// Use LLM to analyze intent with context
	intentAnalysis, err := h.analyzeIntentWithLLM(ctx, transcript, ragContext)
	if err != nil {
		h.logger.Error("failed to analyze intent during transcription", map[string]any{
			"error": err.Error(),
		})
		// Fall back to keyword-based suggestions
		intents := h.generateIntentSuggestions(transcript)
		response.Success(c, http.StatusOK, gin.H{
			"transcript":  transcript,
			"confidence":  confidence,
			"language":    req.Language,
			"intents":     intents,
			"duration_ms": 0,
		})
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"transcript":             transcript,
		"confidence":             confidence,
		"language":               req.Language,
		"intents":                intentAnalysis.SuggestedIntents,
		"primary_intent":         intentAnalysis.PrimaryIntent,
		"rag_context":            intentAnalysis.RAGContext,
		"requires_clarification": intentAnalysis.RequiresClarification,
		"clarifying_questions":   intentAnalysis.ClarifyingQuestions,
		"duration_ms":            0, // Could calculate from audio if available
	})
}

// generateIntentSuggestions creates intent suggestions from transcript.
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

	ctx := c.Request.Context()

	// Log the request
	h.logger.Info("analyzing intent with RAG", map[string]any{
		"org_id":        reqCtx.OrganizationID,
		"transcript":    req.Transcript,
		"use_rag":       req.UseRAG,
		"max_documents": req.MaxDocuments,
	})

	// Default max documents if not specified
	maxDocs := int32(req.MaxDocuments)
	if maxDocs == 0 {
		maxDocs = 3
	}

	// Build RAG context
	ragContext := ""
	if req.UseRAG {
		// Search for similar documents using embedding service
		similarDocs, err := h.embeddingService.SearchSimilarDocuments(
			ctx,
			reqCtx.OrganizationID,
			req.Transcript,
			maxDocs,
		)
		if err != nil {
			h.logger.Error("failed to search documents", map[string]any{
				"error":  err.Error(),
				"org_id": reqCtx.OrganizationID,
			})
			// Continue without RAG context on search error
		} else if len(similarDocs) > 0 {
			// Build context from retrieved documents
			ragContext = buildContextFromSimilarDocuments(similarDocs)
			h.logger.Info("retrieved documents for context", map[string]any{
				"document_count": len(similarDocs),
			})
		}
	}

	// Use LLM to analyze intent with context
	intentAnalysis, err := h.analyzeIntentWithLLM(ctx, req.Transcript, ragContext)
	if err != nil {
		h.logger.Error("failed to analyze intent with LLM", map[string]any{
			"error": err.Error(),
		})
		// Fall back to keyword-based analysis
		intents := h.generateIntentSuggestions(req.Transcript)
		resp := speechdomain.IntentResponse{
			PrimaryIntent:         &intents[0],
			SuggestedIntents:      intents,
			RequiresClarification: len(intents) > 1,
			ClarifyingQuestions:   []string{},
		}
		response.Success(c, http.StatusOK, resp)
		return
	}

	response.Success(c, http.StatusOK, intentAnalysis)
}

// analyzeIntentWithLLM uses the LLM to analyze intent from transcript with RAG context
func (h *Handler) analyzeIntentWithLLM(ctx context.Context, transcript, ragContext string) (*speechdomain.IntentResponse, error) {
	// Build prompt with transcript and optional RAG context
	prompt := "You are an accessibility assistant helping users with speech impairments communicate effectively.\n"
	prompt += "Analyze the user's spoken message and determine their primary intent.\n"
	prompt += "Be concise and focus on the main action the user wants to take.\n\n"
	prompt += "User's message: " + transcript

	if ragContext != "" {
		prompt += "\n\nRelevant context from documents:\n" + ragContext
	}

	// Call LLM for intent analysis
	llmResponse, err := h.llmService.Complete(ctx, llmdomain.CompletionRequest{
		Prompt: prompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to call LLM: %w", err)
	}

	// Generate keyword-based suggestions as fallback
	keywordSuggestions := h.generateIntentSuggestions(transcript)

	// Parse LLM response into IntentResponse
	intentResp := &speechdomain.IntentResponse{
		PrimaryIntent: &speechdomain.IntentSuggestion{
			Intent:      "user_request",
			Confidence:  0.85,
			Description: llmResponse.Text,
		},
		SuggestedIntents:      keywordSuggestions,
		RequiresClarification: false,
		ClarifyingQuestions:   []string{},
		RAGContext:            ragContext,
	}

	return intentResp, nil
}

// buildContextFromSimilarDocuments creates a text context from retrieved documents
func buildContextFromSimilarDocuments(documents []*cognitivedomain.SimilarDocument) string {
	if len(documents) == 0 {
		return ""
	}

	context := "Related documents:\n"
	for i, doc := range documents {
		if i >= 3 { // Limit to top 3 documents
			break
		}
		context += fmt.Sprintf("\n[Document %d] (Relevance: %.0f%%)\n%s\n",
			i+1,
			doc.SimilarityScore*100,
			truncateText(doc.ContentPreview, 500),
		)
	}
	return context
}

// truncateText truncates text to a maximum length
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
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
