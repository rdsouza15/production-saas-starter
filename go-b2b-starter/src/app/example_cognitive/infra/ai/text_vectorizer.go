package ai

import (
	"context"
	"os"

	"github.com/moasq/go-b2b-starter/app/example_cognitive/domain"
	llmdomain "github.com/moasq/go-b2b-starter/pkg/llm/domain"
)

// Default OpenAI embedding model. Can be overridden with `EMBEDDING_MODEL` env var
// const defaultEmbeddingModel = "text-embedding-3-small"
const defaultEmbeddingModel = "gemini-embedding-001"

type textVectorizer struct {
	llmClient llmdomain.LLMClient
	model     string
}

func NewTextVectorizer(llmClient llmdomain.LLMClient) domain.TextVectorizer {
	// Allow overriding the embedding model via env var so Gemini or other providers can be used
	model := os.Getenv("EMBEDDING_MODEL")
	if model == "" {
		model = defaultEmbeddingModel
	}

	return &textVectorizer{llmClient: llmClient, model: model}
}

func (v *textVectorizer) Vectorize(ctx context.Context, text string) ([]float64, error) {
	return v.llmClient.GenerateEmbedding(ctx, text, v.model)
}
