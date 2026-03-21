package hinow_ai

import (
	"context"
	"net/http"
	"net/url"
)

// ModelsService handles model operations
type ModelsService struct {
	client *Client
}

// ModelCost represents the cost configuration for a model
type ModelCost struct {
	ValueType string `json:"value_type"`
	Total     string `json:"total,omitempty"`
	Input     string `json:"input,omitempty"`
	Output    string `json:"output,omitempty"`
}

// Model represents a model
type Model struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Categories      []string  `json:"categories"`
	PopularityScore int       `json:"popularity_score"`
	Cost            *ModelCost `json:"cost,omitempty"`
	ContextWindow   int       `json:"context_window,omitempty"`
	MaxOutputTokens int       `json:"max_output_tokens,omitempty"`
}

// ModelsResponse represents a list of models
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// Voice represents a voice for TTS
type Voice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language,omitempty"`
	Gender   string `json:"gender,omitempty"`
}

// ListOptions represents options for listing models
type ListOptions struct {
	Category string
}

// List lists available models
func (s *ModelsService) List(ctx context.Context, opts *ListOptions) (*ModelsResponse, error) {
	path := "/v1/models"

	if opts != nil && opts.Category != "" {
		path += "?category=" + url.QueryEscape(opts.Category)
	}

	var rawResp struct {
		Object string `json:"object"`
		Data   []struct {
			InputName       string    `json:"inputName"`
			Name            string    `json:"name"`
			Categorys       []string  `json:"categorys"`
			PopularityScore int       `json:"popularityScore"`
			Cost            *ModelCost `json:"cost,omitempty"`
			ContextWindow   int       `json:"context_window,omitempty"`
			MaxOutputTokens int       `json:"max_output_tokens,omitempty"`
		} `json:"data"`
		Models []struct {
			InputName       string    `json:"inputName"`
			Name            string    `json:"name"`
			Categorys       []string  `json:"categorys"`
			PopularityScore int       `json:"popularityScore"`
			Cost            *ModelCost `json:"cost,omitempty"`
			ContextWindow   int       `json:"context_window,omitempty"`
			MaxOutputTokens int       `json:"max_output_tokens,omitempty"`
		} `json:"models"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &rawResp); err != nil {
		return nil, err
	}

	// Use data or models field
	source := rawResp.Data
	if len(source) == 0 {
		source = rawResp.Models
	}

	resp := &ModelsResponse{
		Object: "list",
		Data:   make([]Model, len(source)),
	}

	for i, m := range source {
		resp.Data[i] = Model{
			ID:              m.InputName,
			Name:            m.Name,
			Categories:      m.Categorys,
			PopularityScore: m.PopularityScore,
			Cost:            m.Cost,
			ContextWindow:   m.ContextWindow,
			MaxOutputTokens: m.MaxOutputTokens,
		}
	}

	return resp, nil
}

// Retrieve gets details for a specific model
func (s *ModelsService) Retrieve(ctx context.Context, modelID string) (*Model, error) {
	path := "/v1/models/" + url.PathEscape(modelID)

	var rawResp struct {
		InputName       string    `json:"inputName"`
		Name            string    `json:"name"`
		Categorys       []string  `json:"categorys"`
		PopularityScore int       `json:"popularityScore"`
		Cost            *ModelCost `json:"cost,omitempty"`
		ContextWindow   int       `json:"context_window,omitempty"`
		MaxOutputTokens int       `json:"max_output_tokens,omitempty"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &rawResp); err != nil {
		return nil, err
	}

	return &Model{
		ID:              rawResp.InputName,
		Name:            rawResp.Name,
		Categories:      rawResp.Categorys,
		PopularityScore: rawResp.PopularityScore,
		Cost:            rawResp.Cost,
		ContextWindow:   rawResp.ContextWindow,
		MaxOutputTokens: rawResp.MaxOutputTokens,
	}, nil
}

// Voices gets available voices for a TTS model
func (s *ModelsService) Voices(ctx context.Context, modelID string) ([]Voice, error) {
	path := "/v1/models/" + url.PathEscape(modelID) + "/voices"

	var rawResp struct {
		Voices []Voice `json:"voices"`
		Data   []Voice `json:"data"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &rawResp); err != nil {
		return nil, err
	}

	voices := rawResp.Voices
	if len(voices) == 0 {
		voices = rawResp.Data
	}

	return voices, nil
}

// Languages gets supported languages for a model
func (s *ModelsService) Languages(ctx context.Context, modelID string) ([]string, error) {
	path := "/v1/models/" + url.PathEscape(modelID) + "/languages"

	var rawResp struct {
		Languages []string `json:"languages"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &rawResp); err != nil {
		return nil, err
	}

	return rawResp.Languages, nil
}
