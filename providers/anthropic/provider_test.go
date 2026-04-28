package anthropic

import (
	"testing"

	"github.com/hluaguo/omni-provider/types"
)

func TestToAnthropicMessage(t *testing.T) {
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
			expectedRole: "assistant",
		},
		{
			name: "default role",
			msg: types.Message{
				Role:    types.RoleSystem,
				Content: "System message",
			},
			expectedRole: "user", // System messages handled separately
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toAnthropicMessage(tt.msg)
			if string(got.Role) != tt.expectedRole {
				t.Errorf("Role = %v, want %v", got.Role, tt.expectedRole)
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
			opts:        &types.ChatOptions{Model: "claude-3-opus-20240229"},
			expected:    "claude-3-opus-20240229",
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

func TestGetMaxTokens(t *testing.T) {
	tests := []struct {
		name     string
		opts     *types.ChatOptions
		expected int
	}{
		{
			name:     "nil opts",
			opts:     nil,
			expected: 1024,
		},
		{
			name:     "default tokens",
			opts:     &types.ChatOptions{},
			expected: 1024,
		},
		{
			name:     "custom max tokens",
			opts:     &types.ChatOptions{MaxTokens: intPtr(2048)},
			expected: 2048,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getMaxTokens(tt.opts)
			if got != tt.expected {
				t.Errorf("getMaxTokens() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestProvider_AsOpenAI(t *testing.T) {
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsOpenAI()
	if ok {
		t.Error("AsOpenAI() should return false for Anthropic provider")
	}
	if client != nil {
		t.Error("AsOpenAI() should return nil for Anthropic provider")
	}
}

func TestProvider_AsAnthropic(t *testing.T) {
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsAnthropic()
	if !ok {
		t.Error("AsAnthropic() should return true")
	}
	if client == nil {
		t.Error("AsAnthropic() should return non-nil client")
	}
}

func TestProvider_AsGoogle(t *testing.T) {
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsGoogle()
	if ok {
		t.Error("AsGoogle() should return false for Anthropic provider")
	}
	if client != nil {
		t.Error("AsGoogle() should return nil for Anthropic provider")
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		s      string
		substr string
		want   bool
	}{
		{"hello world", "world", true},
		{"hello world", "foo", false},
		{"", "foo", false},
		{"foo", "", true},
		{"foobar", "foo", true},
		{"foobar", "bar", true},
	}

	for _, tt := range tests {
		got := contains(tt.s, tt.substr)
		if got != tt.want {
			t.Errorf("contains(%q, %q) = %v, want %v", tt.s, tt.substr, got, tt.want)
		}
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		baseURL string
	}{
		{
			name:   "basic",
			apiKey: "test-key",
		},
		{
			name:    "with base URL",
			apiKey:  "test-key",
			baseURL: "https://custom.anthropic.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				ProviderConfig: types.ProviderConfig{
					APIKey:  tt.apiKey,
					BaseURL: tt.baseURL,
				},
			}
			provider := New(cfg)
			if provider == nil {
				t.Error("New() returned nil")
			}
		})
	}
}

func TestMapAnthropicError(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "nil error",
			err:  nil,
		},
		{
			name: "generic error",
			err:  &testError{msg: "test error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapAnthropicError(tt.err)
			if tt.name == "nil error" && got != nil {
				t.Errorf("Expected nil, got %v", got)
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

func intPtr(i int) *int {
	return &i
}
