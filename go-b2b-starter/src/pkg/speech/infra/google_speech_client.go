package infra

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/moasq/go-b2b-starter/pkg/logger/domain"
	speechdomain "github.com/moasq/go-b2b-starter/pkg/speech/domain"
)

// GoogleSpeechClient implements speech transcription using Google Cloud Speech-to-Text API.
type GoogleSpeechClient struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	logger  domain.Logger
}

// GoogleSpeechRequest matches Google Cloud Speech-to-Text API request format.
type GoogleSpeechRequest struct {
	Config struct {
		Encoding        string `json:"encoding"`        // LINEAR16, FLAC, MULAW, AMR, WEBM_OPUS
		SampleRateHertz int    `json:"sampleRateHertz"` // 16000 for most audio
		LanguageCode    string `json:"languageCode"`    // en-US, etc.
	} `json:"config"`
	Audio struct {
		Content string `json:"content"` // base64 encoded audio
	} `json:"audio"`
}

// GoogleSpeechResponse matches Google Cloud Speech-to-Text API response format.
type GoogleSpeechResponse struct {
	Results []struct {
		Alternatives []struct {
			Transcript string  `json:"transcript"`
			Confidence float64 `json:"confidence"`
		} `json:"alternatives"`
	} `json:"results"`
}

// Ensure GoogleSpeechClient implements speechdomain.SpeechService.
var _ speechdomain.SpeechService = (*GoogleSpeechClient)(nil)

// NewGoogleSpeechClient creates a new Google Speech-to-Text client.
// apiKey: Google Cloud API key with Speech-to-Text enabled
// logger: logger instance for debug/error logging
func NewGoogleSpeechClient(apiKey string, logger domain.Logger) *GoogleSpeechClient {
	return &GoogleSpeechClient{
		apiKey:  apiKey,
		baseURL: "https://speech.googleapis.com/v1/speech:recognize",
		timeout: 30 * time.Second,
		logger:  logger,
	}
}

// TranscribeAudio converts base64-encoded audio to text using Google Cloud Speech-to-Text.
// Returns transcript, confidence score (0.0-1.0), and error.
func (g *GoogleSpeechClient) TranscribeAudio(ctx context.Context, audioBase64 string, mimeType string, language string) (string, float64, error) {
	if language == "" {
		language = "en-US"
	}

	// Determine encoding from mime type
	encoding := g.getEncodingForMimeType(mimeType)

	// Build request
	req := GoogleSpeechRequest{}
	req.Config.Encoding = encoding
	// Note: Only set sampleRateHertz if we're sure about it
	// For WebM/Opus, Google will auto-detect the sample rate
	// Setting it incorrectly can cause validation errors
	if encoding != "WEBM_OPUS" && encoding != "OGG_OPUS" {
		req.Config.SampleRateHertz = 16000
	}
	req.Config.LanguageCode = language
	req.Audio.Content = audioBase64

	reqBody, err := json.Marshal(req)
	if err != nil {
		g.logger.Error("Failed to marshal Google Speech request", domain.Fields{
			"error": err.Error(),
		})
		return "", 0, fmt.Errorf("failed to marshal request: %w", err)
	}

	g.logger.Debug("Calling Google Speech-to-Text API", domain.Fields{
		"encoding":       encoding,
		"language_code":  language,
		"content_length": len(audioBase64),
	})

	// Make API call
	httpReq, err := http.NewRequestWithContext(ctx, "POST", g.baseURL+"?key="+g.apiKey, bytes.NewReader(reqBody))
	if err != nil {
		g.logger.Error("Failed to create HTTP request", domain.Fields{
			"error": err.Error(),
		})
		return "", 0, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: g.timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		g.logger.Error("Google Speech API request failed", domain.Fields{
			"error": err.Error(),
		})
		return "", 0, fmt.Errorf("api request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		g.logger.Error("Google Speech API error response", domain.Fields{
			"status_code":  resp.StatusCode,
			"response":     string(body),
			"api_key_len":  len(g.apiKey),
			"request_body": string(reqBody),
		})
		return "", 0, fmt.Errorf("api error: status %d - %s", resp.StatusCode, string(body))
	}

	var speechResp GoogleSpeechResponse
	if err := json.NewDecoder(resp.Body).Decode(&speechResp); err != nil {
		g.logger.Error("Failed to decode Google Speech response", domain.Fields{
			"error": err.Error(),
		})
		return "", 0, fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract best result
	if len(speechResp.Results) == 0 || len(speechResp.Results[0].Alternatives) == 0 {
		g.logger.Warn("No transcription results from Google Speech API", domain.Fields{})
		return "", 0, fmt.Errorf("no transcription results")
	}

	best := speechResp.Results[0].Alternatives[0]
	g.logger.Info("Transcription completed successfully", domain.Fields{
		"transcript": best.Transcript,
		"confidence": best.Confidence,
		"language":   language,
	})

	return best.Transcript, best.Confidence, nil
}

// getEncodingForMimeType maps MIME types to Google Cloud Speech-to-Text encoding values.
func (g *GoogleSpeechClient) getEncodingForMimeType(mimeType string) string {
	switch mimeType {
	case "audio/webm", "audio/webm;codec=opus":
		return "WEBM_OPUS"
	case "audio/flac", "audio/x-flac":
		return "FLAC"
	case "audio/wav", "audio/x-wav":
		return "LINEAR16"
	case "audio/ogg", "audio/x-ogg":
		return "OGG_OPUS"
	case "audio/mpeg", "audio/mp3":
		// MP3 not directly supported; convert to LINEAR16 or FLAC
		return "LINEAR16"
	case "audio/amr", "audio/AMR":
		return "AMR"
	case "audio/amr-wb", "audio/AMR-WB":
		return "AMR_WB"
	case "audio/ulaw", "audio/x-ulaw":
		return "MULAW"
	default:
		// Default to LINEAR16 (most common)
		return "LINEAR16"
	}
}
