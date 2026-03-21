package hinow_ai

import (
	"context"
	"net/http"
)

// EmbeddingsService handles embeddings
type EmbeddingsService struct {
	client *Client
}

// EmbeddingsRequest represents an embeddings request
type EmbeddingsRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

// EmbeddingData represents a single embedding
type EmbeddingData struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float64 `json:"embedding"`
}

// EmbeddingsUsage represents token usage for embeddings
type EmbeddingsUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

// EmbeddingsResponse represents an embeddings response
type EmbeddingsResponse struct {
	Object string          `json:"object"`
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
	Usage  EmbeddingsUsage `json:"usage"`
}

// Create creates embeddings for text
func (s *EmbeddingsService) Create(ctx context.Context, req *EmbeddingsRequest) (*EmbeddingsResponse, error) {
	body := map[string]interface{}{
		"model": req.Model,
		"input": req.Input,
	}

	if req.EncodingFormat != "" {
		body["encoding_format"] = req.EncodingFormat
	}

	var result EmbeddingsResponse
	if err := s.client.request(ctx, http.MethodPost, "/v1/embeddings", body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFromString creates embeddings for a single string
func (s *EmbeddingsService) CreateFromString(ctx context.Context, model, input string) (*EmbeddingsResponse, error) {
	return s.Create(ctx, &EmbeddingsRequest{
		Model: model,
		Input: []string{input},
	})
}
