package errors

import "fmt"

// ProviderError is the base error type for all provider errors
type ProviderError struct {
	Provider string
	Code     string
	Message  string
	Cause    error
}

func (e *ProviderError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Provider, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Provider, e.Message)
}

func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// RateLimitError is returned when rate limit is exceeded
type RateLimitError struct {
	ProviderError
	RetryAfter int // Seconds to wait before retry
}

// AuthenticationError is returned when API key is invalid or missing
type AuthenticationError struct {
	ProviderError
}

// NotFoundError is returned when model or resource is not found
type NotFoundError struct {
	ProviderError
}

// ValidationError is returned when request is invalid
type ValidationError struct {
	ProviderError
}

// TimeoutError is returned when request times out
type TimeoutError struct {
	ProviderError
}

// New creates a new ProviderError
func New(provider, code, message string) *ProviderError {
	return &ProviderError{
		Provider: provider,
		Code:     code,
		Message:  message,
	}
}

// Wrap wraps an existing error
func Wrap(provider, code string, err error) *ProviderError {
	return &ProviderError{
		Provider: provider,
		Code:     code,
		Message:  err.Error(),
		Cause:    err,
	}
}

// IsRateLimitError checks if error is a rate limit error
func IsRateLimitError(err error) bool {
	_, ok := err.(*RateLimitError)
	return ok
}

// IsAuthenticationError checks if error is an authentication error
func IsAuthenticationError(err error) bool {
	_, ok := err.(*AuthenticationError)
	return ok
}

// IsNotFoundError checks if error is a not found error
func IsNotFoundError(err error) bool {
	_, ok := err.(*NotFoundError)
	return ok
}
