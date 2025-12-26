package domain

import "context"

// SpeechService provides speech-to-text transcription capabilities.
type SpeechService interface {
	// TranscribeAudio converts audio bytes to text transcript.
	// Returns transcript, confidence score (0.0-1.0), and error.
	TranscribeAudio(ctx context.Context, audioBase64 string, mimeType string, language string) (string, float64, error)
}

// TranscriptionRequest represents a speech transcription request.
type TranscriptionRequest struct {
	AudioBase64   string `json:"audio_base64" binding:"required"`
	AudioMimeType string `json:"audio_mime_type" binding:"required"`
	Language      string `json:"language"` // optional, default "en-US"
}

// TranscriptionResponse represents the result of speech transcription.
type TranscriptionResponse struct {
	Transcript       string  `json:"transcript"`
	Confidence       float64 `json:"confidence"`
	DetectedLanguage string  `json:"detected_language,omitempty"`
	Duration         int     `json:"duration_ms,omitempty"`
}

// IntentRequest represents a request to identify user intent from transcript.
type IntentRequest struct {
	Transcript   string `json:"transcript" binding:"required"`
	UseRAG       bool   `json:"use_rag,omitempty"`       // whether to use RAG for context
	MaxDocuments int    `json:"max_documents,omitempty"` // max docs to retrieve (default: 3)
}

// IntentSuggestion represents a possible interpretation of user intent.
type IntentSuggestion struct {
	Intent       string                 `json:"intent"`
	Confidence   float64                `json:"confidence"`
	Description  string                 `json:"description,omitempty"`
	ActionURL    string                 `json:"action_url,omitempty"`
	ActionParams map[string]interface{} `json:"action_params,omitempty"`
}

// IntentResponse represents the result of intent analysis.
type IntentResponse struct {
	PrimaryIntent         *IntentSuggestion  `json:"primary_intent"`
	SuggestedIntents      []IntentSuggestion `json:"suggested_intents,omitempty"`
	ClarifyingQuestions   []string           `json:"clarifying_questions,omitempty"`
	RequiresClarification bool               `json:"requires_clarification"`
	RAGContext            string             `json:"rag_context,omitempty"` // context used for analysis
}
