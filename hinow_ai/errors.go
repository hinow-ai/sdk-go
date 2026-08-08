package hinow_ai

import (
	"encoding/json"
	"errors"
	"fmt"
)

// APIError is what the API said when it refused a request. Every error kind
// below embeds it, so errors.As gets you the status and the message.
type APIError struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message"`
	Code       string `json:"code,omitempty"`
	Type       string `json:"type,omitempty"`
	Body       string `json:"-"`
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("[%d] %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Message)
}

// AuthenticationError is a 401: the key is missing, malformed or revoked.
// Retrying will not help. A valid key starts with "hi_".
type AuthenticationError struct{ *APIError }

// PermissionError is a 403: the key is valid but not allowed to do this,
// usually a model or endpoint the plan does not include.
type PermissionError struct{ *APIError }

// NotFoundError is a 404. On a model the usual cause is a missing namespace:
// it is "hinow/himax", not "himax".
type NotFoundError struct{ *APIError }

// InvalidRequestError is a 400 or 422: a required field is missing or a value
// is out of range. The message names the field.
type InvalidRequestError struct{ *APIError }

// RateLimitError is a 429: too many requests, or the account ran out of
// credit. The client already retried; seeing this means the retries failed too.
type RateLimitError struct{ *APIError }

// InsufficientBalanceError is a 402.
type InsufficientBalanceError struct{ *APIError }

// ServerError is a 5xx: the failure is on the API side. Worth retrying later.
type ServerError struct{ *APIError }

// ConnectionError means the request never got an answer: DNS, TLS, a dropped
// socket or a timeout. Nothing reached the API, so nothing was charged.
type ConnectionError struct{ Err error }

func (e *ConnectionError) Error() string {
	return "could not reach the HINOW API: " + e.Err.Error()
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// parseAPIError turns an error response into the matching error type.
func parseAPIError(statusCode int, body []byte) error {
	var envelope struct {
		Error struct {
			Message string          `json:"message"`
			Detail  string          `json:"detail"`
			Code    json.RawMessage `json:"code"`
			Type    string          `json:"type"`
		} `json:"error"`
		Message string `json:"message"`
		Detail  string `json:"detail"`
	}

	message := string(body)
	code := ""
	errType := ""

	if err := json.Unmarshal(body, &envelope); err == nil {
		switch {
		case envelope.Error.Message != "":
			message = envelope.Error.Message
		case envelope.Error.Detail != "":
			message = envelope.Error.Detail
		case envelope.Message != "":
			message = envelope.Message
		case envelope.Detail != "":
			message = envelope.Detail
		}

		errType = envelope.Error.Type

		if len(envelope.Error.Code) > 0 {
			// The code arrives as a string most of the time and as a number
			// now and then; keep whichever it was.
			if json.Unmarshal(envelope.Error.Code, &code) != nil {
				code = string(envelope.Error.Code)
			}
		}
	}

	if message == "" {
		message = fmt.Sprintf("HTTP %d", statusCode)
	}

	apiErr := &APIError{
		StatusCode: statusCode,
		Message:    message,
		Code:       code,
		Type:       errType,
		Body:       string(body),
	}

	switch {
	case statusCode == 401:
		return &AuthenticationError{APIError: apiErr}
	case statusCode == 402:
		return &InsufficientBalanceError{APIError: apiErr}
	case statusCode == 403:
		return &PermissionError{APIError: apiErr}
	case statusCode == 404:
		return &NotFoundError{APIError: apiErr}
	case statusCode == 429:
		return &RateLimitError{APIError: apiErr}
	case statusCode == 400 || statusCode == 422:
		return &InvalidRequestError{APIError: apiErr}
	case statusCode >= 500:
		return &ServerError{APIError: apiErr}
	default:
		return apiErr
	}
}

// IsAuthenticationError reports whether err is a 401.
func IsAuthenticationError(err error) bool {
	var target *AuthenticationError
	return errors.As(err, &target)
}

// IsPermissionError reports whether err is a 403.
func IsPermissionError(err error) bool {
	var target *PermissionError
	return errors.As(err, &target)
}

// IsNotFoundError reports whether err is a 404.
func IsNotFoundError(err error) bool {
	var target *NotFoundError
	return errors.As(err, &target)
}

// IsRateLimitError reports whether err is a 429.
func IsRateLimitError(err error) bool {
	var target *RateLimitError
	return errors.As(err, &target)
}

// IsInsufficientBalanceError reports whether err is a 402.
func IsInsufficientBalanceError(err error) bool {
	var target *InsufficientBalanceError
	return errors.As(err, &target)
}

// IsInvalidRequestError reports whether err is a 400 or 422.
func IsInvalidRequestError(err error) bool {
	var target *InvalidRequestError
	return errors.As(err, &target)
}

// IsServerError reports whether err is a 5xx.
func IsServerError(err error) bool {
	var target *ServerError
	return errors.As(err, &target)
}

// IsConnectionError reports whether the request never reached the API.
func IsConnectionError(err error) bool {
	var target *ConnectionError
	return errors.As(err, &target)
}
