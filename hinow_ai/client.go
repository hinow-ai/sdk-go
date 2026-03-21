// Package hinow provides the official Go SDK for the HINOW AI Inference API.
//
// Usage:
//
//	client := hinow.NewClient("hi_xxx")
//	response, err := client.Chat.Completions.Create(ctx, &hinow.ChatCompletionRequest{
//	    Model: "google/gemma-3-27b-it",
//	    Messages: []hinow.Message{{Role: "user", Content: "Hello!"}},
//	})
package hinow_ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	DefaultBaseURL = "https://api.hinow.ai"
	DefaultTimeout = 120 * time.Second
	Version        = "0.1.0"
)

// Client is the HINOW API client
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// Resources
	Chat       *ChatService
	Images     *ImagesService
	Audio      *AudioService
	Video      *VideoService
	Embeddings *EmbeddingsService
	Models     *ModelsService
}

// ClientOption is a function that configures the client
type ClientOption func(*Client)

// WithBaseURL sets a custom base URL
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithTimeout sets a custom timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// NewClient creates a new HINOW client
func NewClient(apiKey string, opts ...ClientOption) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("HINOW_API_KEY")
	}

	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	// Initialize services
	c.Chat = &ChatService{client: c}
	c.Images = &ImagesService{client: c}
	c.Audio = &AudioService{client: c}
	c.Video = &VideoService{client: c}
	c.Embeddings = &EmbeddingsService{client: c}
	c.Models = &ModelsService{client: c}

	return c
}

// request makes an HTTP request to the API
func (c *Client) request(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "hinow-go/"+Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return parseAPIError(resp.StatusCode, respBody)
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// GetBalance returns the current account balance
func (c *Client) GetBalance(ctx context.Context) (*BalanceResponse, error) {
	var result BalanceResponse
	if err := c.request(ctx, http.MethodGet, "/v1/balance", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// BalanceResponse represents the account balance
type BalanceResponse struct {
	Balance     float64 `json:"balance"`
	RootOwnersID string `json:"root_owners_id"`
	AccountID    string `json:"account_id"`
	ProjectID    string `json:"project_id,omitempty"`
}
