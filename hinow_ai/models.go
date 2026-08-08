package hinow_ai

import (
	"context"
	"encoding/json"
	"net/http"
)

// ModelsService is the model catalogue.
type ModelsService struct {
	client *Client
}

// ModelCost is what a model charges.
type ModelCost struct {
	// Type is the unit, e.g. "mtoken" for a price per million tokens.
	Type   string  `json:"type,omitempty"`
	Total  float64 `json:"total,omitempty"`
	Input  float64 `json:"input,omitempty"`
	Output float64 `json:"output,omitempty"`
}

// Model is one entry in the catalogue.
type Model struct {
	// ID carries a namespace, e.g. "hinow/himax".
	ID     string `json:"id"`
	Object string `json:"object,omitempty"`
	Name   string `json:"name,omitempty"`
	// Category says what the model does: text_to_text, text_to_image, and so on.
	Category []string `json:"category,omitempty"`
	Created  int64    `json:"created,omitempty"`
	OwnedBy  string   `json:"owned_by,omitempty"`
	// Endpoint is where this model is called.
	Endpoint string     `json:"endpoint,omitempty"`
	Cost     *ModelCost `json:"cost,omitempty"`
	// Parameters describes the options this model accepts, when the API sends
	// them. Only the single-model endpoint fills it.
	Parameters json.RawMessage `json:"parameters,omitempty"`
	Inputs     json.RawMessage `json:"inputs,omitempty"`
}

// ModelsResponse is the catalogue.
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// Voice is a voice available for text to speech.
type Voice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language,omitempty"`
	Gender   string `json:"gender,omitempty"`
}

// ListOptions narrows the catalogue.
type ListOptions struct {
	// Category filters by what a model does, e.g. "text_to_image".
	Category string
}

// List returns every model available to your key.
func (s *ModelsService) List(ctx context.Context, opts *ListOptions) (*ModelsResponse, error) {
	path := "/v1/models"
	if opts != nil && opts.Category != "" {
		path += query(map[string]string{"category": opts.Category})
	}

	var result ModelsResponse
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Retrieve reads one model, with its price and the options it accepts.
func (s *ModelsService) Retrieve(ctx context.Context, modelID string) (*Model, error) {
	// encodePath keeps the slash: escaping it makes the API answer 404.
	path := "/v1/models/" + encodePath(modelID)

	var result Model
	if err := s.client.request(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Voices lists the voices a text-to-speech model can use.
func (s *ModelsService) Voices(ctx context.Context, modelID string) ([]Voice, error) {
	path := "/v1/models/" + encodePath(modelID) + "/voices"

	var envelope struct {
		Voices []Voice `json:"voices"`
		Data   []Voice `json:"data"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &envelope); err != nil {
		return nil, err
	}

	if len(envelope.Voices) > 0 {
		return envelope.Voices, nil
	}

	return envelope.Data, nil
}

// Languages lists the languages a model supports.
func (s *ModelsService) Languages(ctx context.Context, modelID string) ([]string, error) {
	path := "/v1/models/" + encodePath(modelID) + "/languages"

	var envelope struct {
		Languages []string `json:"languages"`
	}

	if err := s.client.request(ctx, http.MethodGet, path, nil, &envelope); err != nil {
		return nil, err
	}

	return envelope.Languages, nil
}
