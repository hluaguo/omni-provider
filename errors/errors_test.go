package errors

import (
	"errors"
	"testing"
)

func TestProviderError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *ProviderError
		expected string
	}{
		{
			name: "without cause",
			err: &ProviderError{
				Provider: "openai",
				Code:     "test",
				Message:  "test error",
			},
			expected: "openai: test error",
		},
		{
			name: "with cause",
			err: &ProviderError{
				Provider: "openai",
				Code:     "test",
				Message:  "test error",
				Cause:    errors.New("original error"),
			},
			expected: "openai: test error: original error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.expected {
				t.Errorf("Error() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsRateLimitError(t *testing.T) {
	if !IsRateLimitError(&RateLimitError{}) {
		t.Error("IsRateLimitError should return true for RateLimitError")
	}
	if IsRateLimitError(&ProviderError{}) {
		t.Error("IsRateLimitError should return false for ProviderError")
	}
}

func TestIsAuthenticationError(t *testing.T) {
	if !IsAuthenticationError(&AuthenticationError{}) {
		t.Error("IsAuthenticationError should return true for AuthenticationError")
	}
	if IsAuthenticationError(&ProviderError{}) {
		t.Error("IsAuthenticationError should return false for ProviderError")
	}
}

func TestIsNotFoundError(t *testing.T) {
	if !IsNotFoundError(&NotFoundError{}) {
		t.Error("IsNotFoundError should return true for NotFoundError")
	}
	if IsNotFoundError(&ProviderError{}) {
		t.Error("IsNotFoundError should return false for ProviderError")
	}
}

func TestNew(t *testing.T) {
	err := New("test-provider", "test-code", "test message")
	if err.Provider != "test-provider" {
		t.Errorf("Provider = %v, want %v", err.Provider, "test-provider")
	}
	if err.Code != "test-code" {
		t.Errorf("Code = %v, want %v", err.Code, "test-code")
	}
	if err.Message != "test message" {
		t.Errorf("Message = %v, want %v", err.Message, "test message")
	}
}

func TestWrap(t *testing.T) {
	original := errors.New("original error")
	err := Wrap("test-provider", "test-code", original)

	if err.Provider != "test-provider" {
		t.Errorf("Provider = %v, want %v", err.Provider, "test-provider")
	}
	if err.Code != "test-code" {
		t.Errorf("Code = %v, want %v", err.Code, "test-code")
	}
	if err.Cause != original {
		t.Error("Cause should be the original error")
	}
}
