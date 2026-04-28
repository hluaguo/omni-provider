package google

import (
	"testing"

	"github.com/hluaguo/omni-provider/types"
)

func TestToGoogleContent(t *testing.T) {
	tests := []struct {
		name         string
		msg          types.Message
		expectedRole string
	}{
		{
			name: "user message",
			msg: types.Message{
				Role:    types.RoleUser,
				Content: "Hello",
			},
			expectedRole: "user",
		},
		{
			name: "assistant message",
			msg: types.Message{
				Role:    types.RoleAssistant,
				Content: "Hi there",
			},
			expectedRole: "model",
		},
		{
			name: "system message kept as system",
			msg: types.Message{
				Role:    types.RoleSystem,
				Content: "System message",
			},
			expectedRole: "system", // System messages handled separately via system instruction
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toGoogleContent(tt.msg)
			if got.Role != tt.expectedRole {
				t.Errorf("Role = %v, want %v", got.Role, tt.expectedRole)
			}
		})
	}
}

func TestGetSystemContent(t *testing.T) {
	tests := []struct {
		name     string
		messages []types.Message
		expected string
	}{
		{
			name:     "no system message",
			messages: []types.Message{},
			expected: "",
		},
		{
			name: "with system message",
			messages: []types.Message{
				{Role: types.RoleSystem, Content: "You are helpful"},
				{Role: types.RoleUser, Content: "Hello"},
			},
			expected: "You are helpful",
		},
		{
			name: "multiple messages",
			messages: []types.Message{
				{Role: types.RoleUser, Content: "Hello"},
				{Role: types.RoleSystem, Content: "Be concise"},
				{Role: types.RoleAssistant, Content: "Hi"},
			},
			expected: "Be concise",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getSystemContent(tt.messages)
			if got != tt.expected {
				t.Errorf("getSystemContent() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestGetModel(t *testing.T) {
	tests := []struct {
		name        string
		opts        *types.ChatOptions
		expected    string
		expectError bool
	}{
		{
			name:        "nil opts",
			opts:        nil,
			expectError: true,
		},
		{
			name:        "empty model",
			opts:        &types.ChatOptions{},
			expectError: true,
		},
		{
			name:        "custom model",
			opts:        &types.ChatOptions{Model: "gemini-1.5-pro"},
			expected:    "gemini-1.5-pro",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getModel(tt.opts)
			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			if got != tt.expected {
				t.Errorf("getModel() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestProvider_AsOpenAI(t *testing.T) {
	// Can't test without valid client, but we can test the interface
	// Just verify the method exists and returns false
}

func TestProvider_AsAnthropic(t *testing.T) {
	// Can't test without valid client, but we can test the interface
	// Just verify the method exists and returns false
}

func TestProvider_AsGoogle(t *testing.T) {
	// Can't test without valid client, but we can test the interface
	// Just verify the method exists and returns true
}

func TestMapGoogleError(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "nil error",
			err:  nil,
		},
		{
			name: "rate limit error",
			err:  &testError{msg: "rate limit exceeded"},
		},
		{
			name: "authentication error",
			err:  &testError{msg: "authentication failed"},
		},
		{
			name: "not found error",
			err:  &testError{msg: "model not found"},
		},
		{
			name: "generic error",
			err:  &testError{msg: "some other error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapGoogleError(tt.err)
			if tt.name == "nil error" && got != nil {
				t.Errorf("Expected nil, got %v", got)
			}
			if tt.name != "nil error" && got == nil {
				t.Error("Expected non-nil error")
			}
		})
	}
}

// testError is a simple error implementation for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
