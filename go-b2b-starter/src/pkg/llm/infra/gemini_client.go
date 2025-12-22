package infra

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/moasq/go-b2b-starter/pkg/llm/domain"
	loggerDomain "github.com/moasq/go-b2b-starter/pkg/logger/domain"
)

type GeminiConfig struct {
	APIKey      string
	Model       string
	MaxTokens   int
	Temperature float32
	TimeoutSec  int
	MaxRetries  int
	DebugMode   bool
}

func (c GeminiConfig) Validate() error {
	if c.APIKey == "" {
		return fmt.Errorf("API key is required")
	}
	if c.Model == "" {
		return fmt.Errorf("model is required")
	}
	return nil
}

type GeminiClient struct {
	config Config
	client *http.Client
	logger loggerDomain.Logger
}

// Gemini API request structures
type geminiRequest struct {
	Contents       []geminiContent `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
}

type generationConfig struct {
	MaxOutputTokens int     `json:"maxOutputTokens"`
	Temperature     float32 `json:"temperature"`
}

type geminiContent struct {
	Role  string        `json:"role"`
	Parts []geminiPart  `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

// Gemini API response structures
type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
	UsageMetadata usageMetadata  `json:"usageMetadata"`
	Error      *geminiError      `json:"error,omitempty"`
}

type geminiCandidate struct {
	Content       geminiContent `json:"content"`
	FinishReason  string        `json:"finishReason"`
	Index         int           `json:"index"`
}

type usageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

type geminiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Gemini streaming response structures
type geminiStreamResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
	UsageMetadata *usageMetadata `json:"usageMetadata,omitempty"`
}

func NewGeminiConfig() Config {
	maxTokens, _ := strconv.Atoi(getEnvOrDefault("GEMINI_MAX_TOKENS", "500"))
	temperature, _ := strconv.ParseFloat(getEnvOrDefault("GEMINI_TEMPERATURE", "0.7"), 32)
	timeoutSec, _ := strconv.Atoi(getEnvOrDefault("LLM_TIMEOUT_SEC", "60"))
	maxRetries, _ := strconv.Atoi(getEnvOrDefault("LLM_MAX_RETRIES", "2"))
	debugMode, _ := strconv.ParseBool(getEnvOrDefault("LLM_DEBUG_MODE", "false"))

	return Config{
		APIKey:      os.Getenv("GEMINI_API_KEY"),
		Model:       getEnvOrDefault("GEMINI_MODEL", "gemini-2.0-flash"),
		MaxTokens:   maxTokens,
		Temperature: float32(temperature),
		TimeoutSec:  timeoutSec,
		MaxRetries:  maxRetries,
		DebugMode:   debugMode,
	}
}

func NewGeminiClient(config Config, logger loggerDomain.Logger) (domain.LLMClient, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
	}

	client := &http.Client{
		Timeout:   0,
		Transport: transport,
	}

	return &GeminiClient{
		config: config,
		client: client,
		logger: logger,
	}, nil
}

// Complete implements LLMService.Complete for Gemini
func (gc *GeminiClient) Complete(ctx context.Context, request domain.CompletionRequest) (*domain.CompletionResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Create request payload
	maxTokens := gc.config.MaxTokens
	if request.MaxTokens != nil {
		maxTokens = *request.MaxTokens
	}

	temperature := gc.config.Temperature
	if request.Temperature != nil {
		temperature = *request.Temperature
	}

	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Role: "user",
				Parts: []geminiPart{
					{
						Text: request.Prompt,
					},
				},
			},
		},
		GenerationConfig: generationConfig{
			MaxOutputTokens: maxTokens,
			Temperature:     temperature,
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Call Gemini API
	apiURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		gc.config.Model, gc.config.APIKey)

	var lastErr error
	for attempt := 0; attempt <= gc.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			time.Sleep(backoff)
		}

		resp, err := gc.callGeminiAPI(ctx, apiURL, payloadBytes)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		if gc.config.DebugMode {
			gc.logger.Debug("Gemini API call failed", map[string]interface{}{
				"attempt": attempt + 1,
				"max_retries": gc.config.MaxRetries + 1,
				"error": err.Error(),
			})
		}
	}

	return nil, fmt.Errorf("all retry attempts failed: %w", lastErr)
}

// CompleteStream implements LLMService.CompleteStream for Gemini
func (gc *GeminiClient) CompleteStream(ctx context.Context, request domain.CompletionRequest, callback func(domain.StreamChunk) error) (*domain.CompletionResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	maxTokens := gc.config.MaxTokens
	if request.MaxTokens != nil {
		maxTokens = *request.MaxTokens
	}

	temperature := gc.config.Temperature
	if request.Temperature != nil {
		temperature = *request.Temperature
	}

	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Role: "user",
				Parts: []geminiPart{
					{
						Text: request.Prompt,
					},
				},
			},
		},
		GenerationConfig: generationConfig{
			MaxOutputTokens: maxTokens,
			Temperature:     temperature,
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	apiURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s",
		gc.config.Model, gc.config.APIKey)

	var lastErr error
	for attempt := 0; attempt <= gc.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			time.Sleep(backoff)
		}

		resp, err := gc.callGeminiStreamAPI(ctx, apiURL, payloadBytes, callback)
		if err == nil {
			return resp, nil
		}

		lastErr = err
		if gc.config.DebugMode {
			gc.logger.Debug("Gemini stream API call failed", map[string]interface{}{
				"attempt": attempt + 1,
				"max_retries": gc.config.MaxRetries + 1,
				"error": err.Error(),
			})
		}
	}

	return nil, fmt.Errorf("all stream retry attempts failed: %w", lastErr)
}

// GenerateEmbedding implements LLMClient.GenerateEmbedding for Gemini
func (gc *GeminiClient) GenerateEmbedding(ctx context.Context, text string, model string) ([]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Gemini embedding request structure
	type embeddingRequest struct {
		Model string `json:"model"`
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
	}

	type embeddingResponse struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}

	payload := embeddingRequest{
		Model: model,
	}
	payload.Content.Parts = []geminiPart{
		{
			Text: text,
		},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embedding request: %w", err)
	}

	apiURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent?key=%s",
		model, gc.config.APIKey)

	ctx, cancel := context.WithTimeout(ctx, time.Duration(gc.config.TimeoutSec)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error geminiError `json:"error"`
		}
		if err := json.Unmarshal(respBody, &errResp); err == nil {
			return nil, fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var embeddingResp embeddingResponse
	if err := json.Unmarshal(respBody, &embeddingResp); err != nil {
		return nil, fmt.Errorf("failed to parse embedding response: %w", err)
	}

	// Convert float32 to float64
	result := make([]float64, len(embeddingResp.Embedding.Values))
	for i, v := range embeddingResp.Embedding.Values {
		result[i] = float64(v)
	}

	return result, nil
}

func (gc *GeminiClient) callGeminiAPI(ctx context.Context, apiURL string, payloadBytes []byte) (*domain.CompletionResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(gc.config.TimeoutSec)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error geminiError `json:"error"`
		}
		if err := json.Unmarshal(respBody, &errResp); err == nil {
			return nil, fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates returned from Gemini API")
	}

	candidate := geminiResp.Candidates[0]
	if len(candidate.Content.Parts) == 0 {
		return nil, fmt.Errorf("no content parts in response")
	}

	responseText := candidate.Content.Parts[0].Text

	return &domain.CompletionResponse{
		Text:       responseText,
		TokensUsed: geminiResp.UsageMetadata.TotalTokenCount,
		Model:      gc.config.Model,
	}, nil
}

func (gc *GeminiClient) callGeminiStreamAPI(ctx context.Context, apiURL string, payloadBytes []byte, callback func(domain.StreamChunk) error) (*domain.CompletionResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(gc.config.TimeoutSec)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := gc.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	// Read SSE stream
	scanner := bufio.NewScanner(resp.Body)
	var totalTokens int
	var responseText strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines
		if line == "" {
			continue
		}

		// Parse SSE event
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")

			var streamResp geminiStreamResponse
			if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
				if gc.config.DebugMode {
					gc.logger.Debug("failed to parse stream chunk", map[string]interface{}{
						"error": err.Error(),
					})
				}
				continue
			}

			if len(streamResp.Candidates) > 0 {
				candidate := streamResp.Candidates[0]
				for _, part := range candidate.Content.Parts {
					if part.Text != "" {
						responseText.WriteString(part.Text)
						if err := callback(domain.StreamChunk{
							Content: part.Text,
							Done:    candidate.FinishReason == "STOP",
						}); err != nil {
							return nil, err
						}
					}
				}
			}

			if streamResp.UsageMetadata != nil {
				totalTokens = streamResp.UsageMetadata.TotalTokenCount
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("stream reading error: %w", err)
	}

	return &domain.CompletionResponse{
		Text:       responseText.String(),
		TokensUsed: totalTokens,
		Model:      gc.config.Model,
	}, nil
}
