package hinow_ai

import (
	"encoding/json"
	"fmt"
)

// APIError represents an error returned by the API
type APIError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
	Code       string `json:"code,omitempty"`
	Type       string `json:"type,omitempty"`
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("[%d] %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Message)
}

// AuthenticationError is returned when authentication fails
type AuthenticationError struct {
	*APIError
}

// RateLimitError is returned when rate limit is exceeded
type RateLimitError struct {
	*APIError
}

// InsufficientBalanceError is returned when account has insufficient balance
type InsufficientBalanceError struct {
	*APIError
}

// InvalidRequestError is returned when the request is invalid
type InvalidRequestError struct {
	*APIError
}

// parseAPIError parses an API error response
func parseAPIError(statusCode int, body []byte) error {
	var errResp struct {
		Error struct {
			Message string `json:"message"`
			Code    string `json:"code"`
			Type    string `json:"type"`
		} `json:"error"`
	}

	message := string(body)
	code := ""

	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.Message != "" {
		message = errResp.Error.Message
		code = errResp.Error.Code
	}

	apiErr := &APIError{
		StatusCode: statusCode,
		Message:    message,
		Code:       code,
	}

	switch statusCode {
	case 401:
		return &AuthenticationError{APIError: apiErr}
	case 402:
		return &InsufficientBalanceError{APIError: apiErr}
	case 429:
		return &RateLimitError{APIError: apiErr}
	case 400:
		return &InvalidRequestError{APIError: apiErr}
	default:
		return apiErr
	}
}

// IsAuthenticationError checks if the error is an authentication error
func IsAuthenticationError(err error) bool {
	_, ok := err.(*AuthenticationError)
	return ok
}

// IsRateLimitError checks if the error is a rate limit error
func IsRateLimitError(err error) bool {
	_, ok := err.(*RateLimitError)
	return ok
}

// IsInsufficientBalanceError checks if the error is an insufficient balance error
func IsInsufficientBalanceError(err error) bool {
	_, ok := err.(*InsufficientBalanceError)
	return ok
}

// IsInvalidRequestError checks if the error is an invalid request error
func IsInvalidRequestError(err error) bool {
	_, ok := err.(*InvalidRequestError)
	return ok
}
