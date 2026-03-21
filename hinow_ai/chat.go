package hinow_ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ChatService handles chat completions
type ChatService struct {
	client *Client
}

// Message represents a chat message
type Message struct {
	Role       string      `json:"role"`
	Content    interface{} `json:"content"` // string or []ContentPart
	Name       string      `json:"name,omitempty"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
}

// ContentPart represents a content part in a message
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL represents an image URL in a message
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// ToolCall represents a tool call in a message
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool represents a tool available to the model
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction represents a function definition
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model             string      `json:"model"`
	Messages          []Message   `json:"messages"`
	Temperature       *float64    `json:"temperature,omitempty"`
	MaxTokens         *int        `json:"max_tokens,omitempty"`
	TopP              *float64    `json:"top_p,omitempty"`
	RepetitionPenalty *float64    `json:"repetition_penalty,omitempty"`
	Stream            bool        `json:"stream,omitempty"`
	Tools             []Tool      `json:"tools,omitempty"`
	ToolChoice        interface{} `json:"tool_choice,omitempty"`
	ResponseFormat    string      `json:"response_format,omitempty"`
}

// ChatCompletion represents a chat completion response
type ChatCompletion struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []ChatChoice         `json:"choices"`
	Usage   *ChatCompletionUsage `json:"usage,omitempty"`
}

// ChatChoice represents a choice in the completion
type ChatChoice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// ChatCompletionUsage represents token usage
type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatCompletionChunk represents a streaming chunk
type ChatCompletionChunk struct {
	ID      string            `json:"id"`
	Object  string            `json:"object"`
	Created int64             `json:"created"`
	Model   string            `json:"model"`
	Choices []ChatChunkChoice `json:"choices"`
}

// ChatChunkChoice represents a choice in a streaming chunk
type ChatChunkChoice struct {
	Index        int        `json:"index"`
	Delta        ChunkDelta `json:"delta"`
	FinishReason string     `json:"finish_reason"`
}

// ChunkDelta represents the delta content in a chunk
type ChunkDelta struct {
	Role      string     `json:"role,omitempty"`
	Content   string     `json:"content,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// buildRequestBody builds the request body following HINOW API pattern
func (s *ChatService) buildRequestBody(req *ChatCompletionRequest) map[string]interface{} {
	body := map[string]interface{}{
		"model":    req.Model,
		"messages": req.Messages,
	}

	if req.Stream {
		body["stream"] = req.Stream
	}

	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
	}

	if req.ToolChoice != nil {
		body["tool_choice"] = req.ToolChoice
	}

	// Build parameters object (HINOW API pattern)
	parameters := make(map[string]interface{})

	if req.Temperature != nil {
		parameters["temperature"] = fmt.Sprintf("%v", *req.Temperature)
	}
	if req.MaxTokens != nil {
		parameters["max_tokens"] = fmt.Sprintf("%d", *req.MaxTokens)
	}
	if req.TopP != nil {
		parameters["top_p"] = fmt.Sprintf("%v", *req.TopP)
	}
	if req.RepetitionPenalty != nil {
		parameters["repetition_penalty"] = fmt.Sprintf("%v", *req.RepetitionPenalty)
	}
	if req.ResponseFormat != "" {
		parameters["response_format"] = req.ResponseFormat
	}

	if len(parameters) > 0 {
		body["parameters"] = parameters
	}

	return body
}

// Create creates a chat completion
func (s *ChatService) Create(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletion, error) {
	body := s.buildRequestBody(req)

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	var result ChatCompletion
	if err := s.client.request(ctx, http.MethodPost, "/v1/chat/completions", json.RawMessage(jsonBody), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateStream creates a streaming chat completion
func (s *ChatService) CreateStream(ctx context.Context, req *ChatCompletionRequest) (<-chan *ChatCompletionChunk, <-chan error) {
	chunks := make(chan *ChatCompletionChunk)
	errs := make(chan error, 1)

	req.Stream = true
	body := s.buildRequestBody(req)

	go func() {
		defer close(chunks)
		defer close(errs)

		jsonBody, err := json.Marshal(body)
		if err != nil {
			errs <- fmt.Errorf("failed to marshal request: %w", err)
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.client.baseURL+"/v1/chat/completions", bytes.NewReader(jsonBody))
		if err != nil {
			errs <- fmt.Errorf("failed to create request: %w", err)
			return
		}

		httpReq.Header.Set("Authorization", "Bearer "+s.client.apiKey)
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Accept", "text/event-stream")
		httpReq.Header.Set("User-Agent", "hinow-go/"+Version)

		resp, err := s.client.httpClient.Do(httpReq)
		if err != nil {
			errs <- fmt.Errorf("request failed: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			errs <- parseAPIError(resp.StatusCode, body)
			return
		}

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					return
				}
				errs <- fmt.Errorf("failed to read stream: %w", err)
				return
			}

			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var chunk ChatCompletionChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			select {
			case chunks <- &chunk:
			case <-ctx.Done():
				return
			}
		}
	}()

	return chunks, errs
}
