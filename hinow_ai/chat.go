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

// ChatService handles chat completions.
type ChatService struct {
	client *Client
}

// Completions is here so client.Chat.Completions.Create reads the same as in
// the OpenAI SDKs.
func (s *ChatService) Completions() *ChatService { return s }

// Message is one turn of a conversation.
type Message struct {
	Role string `json:"role"`
	// Content is a string in the usual case. For images, set it to a
	// []ContentPart.
	Content    interface{} `json:"content"`
	Name       string      `json:"name,omitempty"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
}

// Text returns the message as plain text, whatever shape it arrived in.
// A decoded answer holds Content as an interface{}, so a type assertion to
// string works only sometimes; this always does.
func (m Message) Text() string {
	switch value := m.Content.(type) {
	case nil:
		return ""
	case string:
		return value
	case []interface{}:
		// Multimodal answers arrive as parts. Join the text ones.
		var builder strings.Builder
		for _, item := range value {
			part, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if text, ok := part["text"].(string); ok {
				builder.WriteString(text)
			}
		}
		return builder.String()
	default:
		return fmt.Sprintf("%v", value)
	}
}

// ContentPart is one piece of a multimodal message.
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL points at a picture the model should look at.
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// ToolCall is the model asking you to run one of your functions.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall names the function and carries its arguments as a JSON string.
type FunctionCall struct {
	Name string `json:"name"`
	// Arguments is a JSON object, as a string. Unmarshal it before use.
	Arguments string `json:"arguments"`
}

// Tool describes a function the model may decide to call.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction is the function itself. Description is what the model reads
// when deciding whether to call it, so write it for a reader.
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// NewTool is shorthand for declaring a function.
func NewTool(name, description string, parameters map[string]interface{}) Tool {
	return Tool{
		Type: "function",
		Function: ToolFunction{
			Name:        name,
			Description: description,
			Parameters:  parameters,
		},
	}
}

// ChatCompletionRequest is what you send.
//
// Every field travels at the root of the request, where the API reads it. Up
// to 1.0.0 this SDK packed Temperature, MaxTokens and TopP into a "parameters"
// object, with the numbers turned into strings; the API accepts that object
// and ignores it, so those settings quietly did nothing.
type ChatCompletionRequest struct {
	// Model carries a namespace: "hinow/himax", not "himax".
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`

	Temperature       *float64 `json:"temperature,omitempty"`
	MaxTokens         *int     `json:"max_tokens,omitempty"`
	TopP              *float64 `json:"top_p,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`
	Seed              *int     `json:"seed,omitempty"`
	Stop              []string `json:"stop,omitempty"`

	Tools      []Tool      `json:"tools,omitempty"`
	ToolChoice interface{} `json:"tool_choice,omitempty"`

	// ResponseFormat takes an object: &hinow_ai.ResponseFormat{Type: "json_object"}.
	ResponseFormat interface{} `json:"response_format,omitempty"`

	// Stream is managed by CreateStream. Leave it alone.
	Stream bool `json:"stream,omitempty"`
}

// ResponseFormat pins the answer to a shape. Use Type "json_object" for JSON.
type ResponseFormat struct {
	Type string `json:"type"`
}

// ChatCompletion is a full answer.
type ChatCompletion struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []ChatChoice         `json:"choices"`
	Usage   *ChatCompletionUsage `json:"usage,omitempty"`
}

// ChatChoice is one candidate answer.
type ChatChoice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// ChatCompletionUsage counts the tokens the call spent.
type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatCompletionChunk is one piece of a streamed answer.
type ChatCompletionChunk struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []ChatChunkChoice    `json:"choices"`
	Usage   *ChatCompletionUsage `json:"usage,omitempty"`
}

// ChatChunkChoice carries the fragment.
type ChatChunkChoice struct {
	Index int `json:"index"`
	// Delta is the new fragment, not the answer so far.
	Delta        ChunkDelta `json:"delta"`
	FinishReason string     `json:"finish_reason"`
}

// ChunkDelta is what changed in this chunk.
type ChunkDelta struct {
	Role      string     `json:"role,omitempty"`
	Content   string     `json:"content,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// Create asks a model for an answer.
func (s *ChatService) Create(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletion, error) {
	if err := validate(req); err != nil {
		return nil, err
	}

	body := *req
	body.Stream = false

	var result ChatCompletion
	if err := s.client.request(ctx, http.MethodPost, "/v1/chat/completions", &body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateStream delivers the answer piece by piece as the model writes.
//
//	chunks, errs := client.Chat.Completions().CreateStream(ctx, req)
//	for chunk := range chunks {
//	    fmt.Print(chunk.Choices[0].Delta.Content)
//	}
//	if err := <-errs; err != nil {
//	    return err
//	}
//
// Both channels close when the stream ends. Always read errs afterwards: a
// failure mid-stream shows up there and nowhere else.
func (s *ChatService) CreateStream(
	ctx context.Context,
	req *ChatCompletionRequest,
) (<-chan *ChatCompletionChunk, <-chan error) {
	chunks := make(chan *ChatCompletionChunk)
	errs := make(chan error, 1)

	go func() {
		defer close(chunks)
		defer close(errs)

		if err := validate(req); err != nil {
			errs <- err
			return
		}

		body := *req
		body.Stream = true

		payload, err := json.Marshal(&body)
		if err != nil {
			errs <- fmt.Errorf("hinow: could not encode the request: %w", err)
			return
		}

		httpReq, err := http.NewRequestWithContext(
			ctx, http.MethodPost, s.client.baseURL+"/v1/chat/completions", bytes.NewReader(payload))
		if err != nil {
			errs <- fmt.Errorf("hinow: could not build the request: %w", err)
			return
		}

		httpReq.Header.Set("Authorization", "Bearer "+s.client.apiKey)
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Accept", "text/event-stream")
		httpReq.Header.Set("User-Agent", "hinow-go/"+Version)

		resp, err := s.client.httpClient.Do(httpReq)
		if err != nil {
			errs <- &ConnectionError{Err: err}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			raw, _ := io.ReadAll(resp.Body)
			errs <- parseAPIError(resp.StatusCode, raw)
			return
		}

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					return
				}
				errs <- fmt.Errorf("hinow: the stream broke: %w", err)
				return
			}

			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			if !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" || data == "[DONE]" {
				continue
			}

			var chunk ChatCompletionChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			select {
			case chunks <- &chunk:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}
	}()

	return chunks, errs
}

func validate(req *ChatCompletionRequest) error {
	if req == nil || req.Model == "" {
		return fmt.Errorf("hinow: a chat completion needs a Model, e.g. \"hinow/himax\"")
	}
	if len(req.Messages) == 0 {
		return fmt.Errorf("hinow: a chat completion needs at least one message")
	}
	return nil
}

// Float is shorthand for a *float64 field.
func Float(v float64) *float64 { return &v }

// Int is shorthand for an *int field.
func Int(v int) *int { return &v }
