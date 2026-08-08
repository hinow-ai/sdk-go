// Package hinow_ai is the official Go SDK for the HINOW AI API.
//
// The API speaks the OpenAI protocol, so the shape of these calls is the one
// you already know:
//
//	client := hinow_ai.NewClient("") // empty reads HINOW_API_KEY
//
//	answer, err := client.Chat.Completions().Create(ctx, &hinow_ai.ChatCompletionRequest{
//	    Model:    "hinow/himax",
//	    Messages: []hinow_ai.Message{{Role: "user", Content: "Olá!"}},
//	})
//	if err != nil {
//	    return err
//	}
//	fmt.Println(answer.Choices[0].Message.Text())
package hinow_ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultBaseURL    = "https://api.hinow.ai"
	DefaultTimeout    = 120 * time.Second
	DefaultMaxRetries = 2
	Version           = "2.0.0"
)

// Client is the HINOW API client. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int

	// Chat handles conversation, streaming, function calling and JSON mode.
	Chat *ChatService
	// Images generates pictures.
	Images *ImagesService
	// Audio does text to speech and speech to text.
	Audio *AudioService
	// Video generates video.
	Video *VideoService
	// Embeddings turns text into vectors.
	Embeddings *EmbeddingsService
	// Models is the catalogue.
	Models *ModelsService
	// Tools does web search and website contact extraction.
	Tools *ToolsService
	// Files uploads documents.
	Files *FilesService
	// VectorStores holds searchable knowledge, in the OpenAI shape.
	VectorStores *VectorStoresService
	// Rag searches your own documents.
	Rag *RagService
	// Beta runs agents on the server.
	Beta *BetaService
}

// ClientOption configures the client.
type ClientOption func(*Client)

// WithBaseURL points the client at another host.
func WithBaseURL(rawURL string) ClientOption {
	return func(c *Client) { c.baseURL = strings.TrimRight(rawURL, "/") }
}

// WithTimeout sets how long to wait for a response.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) { c.httpClient.Timeout = timeout }
}

// WithHTTPClient hands the SDK your own *http.Client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithMaxRetries sets how many times to retry rate limits and 5xx.
func WithMaxRetries(n int) ClientOption {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		c.maxRetries = n
	}
}

// NewClient builds a client. Pass an empty key to read HINOW_API_KEY.
func NewClient(apiKey string, opts ...ClientOption) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("HINOW_API_KEY")
	}

	baseURL := os.Getenv("HINOW_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	c := &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: DefaultTimeout},
		maxRetries: DefaultMaxRetries,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Chat = &ChatService{client: c}
	c.Images = &ImagesService{client: c}
	c.Audio = &AudioService{client: c}
	c.Video = &VideoService{client: c}
	c.Embeddings = &EmbeddingsService{client: c}
	c.Models = &ModelsService{client: c}
	c.Tools = newToolsService(c)
	c.Files = &FilesService{client: c}
	c.VectorStores = newVectorStoresService(c)
	c.Rag = newRagService(c)
	c.Beta = newBetaService(c)

	return c
}

// Balance is the credit left on the account.
type Balance struct {
	// Balance is in US dollars.
	Balance      float64 `json:"balance"`
	AccountID    string  `json:"account_id"`
	ProjectID    string  `json:"project_id,omitempty"`
	RootOwnersID string  `json:"root_owners_id,omitempty"`
}

// BalanceResponse is the old name for Balance, kept so 1.x code still compiles.
type BalanceResponse = Balance

// GetBalance returns the credit left on the account.
func (c *Client) GetBalance(ctx context.Context) (*Balance, error) {
	// The endpoint answers {"data": {...}, "success": true}. Reading it as a
	// flat object — which is what the SDK used to do — left Balance at zero.
	var envelope struct {
		Data *Balance `json:"data"`
	}

	if err := c.request(ctx, http.MethodGet, "/v1/balance", nil, &envelope); err != nil {
		return nil, err
	}

	if envelope.Data == nil {
		return nil, fmt.Errorf("hinow: the balance response carried no data")
	}

	return envelope.Data, nil
}

// request sends a JSON request and decodes the answer into result.
func (c *Client) request(ctx context.Context, method, path string, body, result interface{}) error {
	var payload []byte

	if body != nil {
		if raw, ok := body.(json.RawMessage); ok {
			payload = raw
		} else {
			encoded, err := json.Marshal(body)
			if err != nil {
				return fmt.Errorf("hinow: could not encode the request: %w", err)
			}
			payload = encoded
		}
	}

	var bodyFor func() (io.Reader, string, error)
	if payload != nil {
		bodyFor = func() (io.Reader, string, error) {
			return bytes.NewReader(payload), "application/json", nil
		}
	}

	resp, err := c.do(ctx, method, path, bodyFor)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("hinow: could not read the response: %w", err)
	}

	// Any 2xx is a success: creating answers 201 and starting a tool job
	// answers 202. Checking for 200 alone turned those into errors.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, respBody)
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("hinow: could not read the response: %w", err)
		}
	}

	return nil
}

// requestMultipart uploads a form. The body is rebuilt per attempt, because a
// consumed reader cannot be replayed on a retry.
func (c *Client) requestMultipart(
	ctx context.Context,
	path string,
	fields map[string]string,
	fileField, fileName string,
	fileContent []byte,
	result interface{},
) error {
	resp, err := c.do(ctx, http.MethodPost, path, func() (io.Reader, string, error) {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)

		for key, value := range fields {
			if err := writer.WriteField(key, value); err != nil {
				return nil, "", err
			}
		}

		if fileField != "" {
			part, err := writer.CreateFormFile(fileField, fileName)
			if err != nil {
				return nil, "", err
			}
			if _, err := part.Write(fileContent); err != nil {
				return nil, "", err
			}
		}

		if err := writer.Close(); err != nil {
			return nil, "", err
		}

		return &buf, writer.FormDataContentType(), nil
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("hinow: could not read the response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, respBody)
	}

	if result != nil && len(respBody) > 0 {
		return json.Unmarshal(respBody, result)
	}

	return nil
}

// requestRaw returns the response bytes instead of decoded JSON.
func (c *Client) requestRaw(ctx context.Context, path string) ([]byte, error) {
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("hinow: could not read the response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, respBody)
	}

	return respBody, nil
}

// do sends the request, retrying rate limits and 5xx. The caller closes the
// returned body.
func (c *Client) do(
	ctx context.Context,
	method, path string,
	bodyFor func() (io.Reader, string, error),
) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		var (
			reader      io.Reader
			contentType string
			err         error
		)

		if bodyFor != nil {
			reader, contentType, err = bodyFor()
			if err != nil {
				return nil, fmt.Errorf("hinow: could not build the request: %w", err)
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
		if err != nil {
			return nil, fmt.Errorf("hinow: could not build the request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "hinow-go/"+Version)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if attempt < c.maxRetries && ctx.Err() == nil {
				if waitErr := pause(ctx, attempt+1, ""); waitErr == nil {
					continue
				}
			}
			return nil, &ConnectionError{Err: err}
		}

		if (resp.StatusCode == 429 || resp.StatusCode >= 500) && attempt < c.maxRetries {
			retryAfter := resp.Header.Get("Retry-After")
			resp.Body.Close()
			if waitErr := pause(ctx, attempt+1, retryAfter); waitErr == nil {
				continue
			}
			return nil, &ConnectionError{Err: ctx.Err()}
		}

		return resp, nil
	}
}

// pause backs off, honouring Retry-After when the API sends one.
func pause(ctx context.Context, attempt int, retryAfter string) error {
	seconds := 0.5 * math.Pow(2, float64(attempt-1))
	if retryAfter != "" {
		if parsed, err := strconv.ParseFloat(retryAfter, 64); err == nil {
			seconds = parsed
		}
	}
	if seconds > 20 {
		seconds = 20
	}

	timer := time.NewTimer(time.Duration(seconds * float64(time.Second)))
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// encodePath escapes each segment on its own. Model ids carry a namespace —
// "hinow/himax" — and escaping the slash makes the API answer 404.
func encodePath(value string) string {
	parts := strings.Split(value, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

// query builds a query string, skipping empty values.
func query(values map[string]string) string {
	params := url.Values{}
	for key, value := range values {
		if value != "" {
			params.Set(key, value)
		}
	}
	if len(params) == 0 {
		return ""
	}
	return "?" + params.Encode()
}
