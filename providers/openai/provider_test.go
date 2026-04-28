package openai

import (
	"testing"

	"github.com/hluaguo/omni-provider/types"
	"github.com/openai/openai-go"
)

func TestToOpenAIMessage(t *testing.T) {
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
			name: "system message",
			msg: types.Message{
				Role:    types.RoleSystem,
				Content: "You are helpful",
			},
			expectedRole: "system",
		},
		{
			name: "tool message",
			msg: types.Message{
				Role:       types.RoleTool,
				Content:    "Tool result",
				ToolCallID: "call_123",
			},
			expectedRole: "tool",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toOpenAIMessage(tt.msg)
			// Check that we got a valid union type
			if got.OfUser == nil && got.OfAssistant == nil && got.OfSystem == nil && got.OfTool == nil {
				t.Error("Expected a valid message type to be set")
			}
		})
	}
}

func TestToOpenAIToolCalls(t *testing.T) {
	calls := []types.ToolCall{
		{
			ID:   "call_1",
			Type: "function",
			Function: types.ToolCallFunction{
				Name:      "get_weather",
				Arguments: `{"location": "NYC"}`,
			},
		},
		{
			ID:   "call_2",
			Type: "function",
			Function: types.ToolCallFunction{
				Name:      "get_time",
				Arguments: `{}`,
			},
		},
	}

	got := toOpenAIToolCalls(calls)

	if len(got) != 2 {
		t.Errorf("len(got) = %v, want 2", len(got))
	}

	if got[0].ID != "call_1" {
		t.Errorf("got[0].ID = %v, want call_1", got[0].ID)
	}
	if got[0].Function.Name != "get_weather" {
		t.Errorf("got[0].Function.Name = %v, want get_weather", got[0].Function.Name)
	}
}

func TestToOpenAIToolCalls_Nil(t *testing.T) {
	got := toOpenAIToolCalls(nil)
	if got != nil {
		t.Error("Expected nil for nil input")
	}
}

func TestFromOpenAIToolCalls(t *testing.T) {
	calls := []openai.ChatCompletionMessageToolCall{
		{
			ID:   "call_1",
			Type: "function",
			Function: openai.ChatCompletionMessageToolCallFunction{
				Name:      "get_weather",
				Arguments: `{"location": "NYC"}`,
			},
		},
	}

	got := fromOpenAIToolCalls(calls)

	if len(got) != 1 {
		t.Errorf("len(got) = %v, want 1", len(got))
	}

	if got[0].ID != "call_1" {
		t.Errorf("got[0].ID = %v, want call_1", got[0].ID)
	}
	if got[0].Function.Name != "get_weather" {
		t.Errorf("got[0].Function.Name = %v, want get_weather", got[0].Function.Name)
	}
}

func TestFromOpenAIToolCalls_Nil(t *testing.T) {
	got := fromOpenAIToolCalls(nil)
	if got != nil {
		t.Error("Expected nil for nil input")
	}
}

func TestToOpenAITools(t *testing.T) {
	tools := []types.Tool{
		{
			Type: "function",
			Function: types.ToolFunction{
				Name:        "get_weather",
				Description: "Get weather for a location",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]string{"type": "string"},
					},
				},
			},
		},
	}

	got := toOpenAITools(tools)

	if len(got) != 1 {
		t.Errorf("len(got) = %v, want 1", len(got))
	}

	if got[0].Function.Name != "get_weather" {
		t.Errorf("Function.Name = %v, want get_weather", got[0].Function.Name)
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
			opts:        &types.ChatOptions{Model: "gpt-4o"},
			expected:    "gpt-4o",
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
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsOpenAI()
	if !ok {
		t.Error("AsOpenAI() should return true")
	}
	// Just verify we got a client (can't compare structs with slices)
	_ = client
}

func TestProvider_AsAnthropic(t *testing.T) {
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsAnthropic()
	if ok {
		t.Error("AsAnthropic() should return false for OpenAI provider")
	}
	if client != nil {
		t.Error("AsAnthropic() should return nil for OpenAI provider")
	}
}

func TestProvider_AsGoogle(t *testing.T) {
	provider := New(Config{
		ProviderConfig: types.ProviderConfig{APIKey: "test-key"},
	})

	client, ok := provider.AsGoogle()
	if ok {
		t.Error("AsGoogle() should return false for OpenAI provider")
	}
	if client != nil {
		t.Error("AsGoogle() should return nil for OpenAI provider")
	}
}

func TestMapOpenAIError(t *testing.T) {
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
			got := mapOpenAIError(tt.err)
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

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		baseURL string
		org     string
	}{
		{
			name:   "basic",
			apiKey: "test-key",
		},
		{
			name:    "with base URL",
			apiKey:  "test-key",
			baseURL: "https://custom.openai.com",
		},
		{
			name:   "with org",
			apiKey: "test-key",
			org:    "test-org",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				ProviderConfig: types.ProviderConfig{
					APIKey:  tt.apiKey,
					BaseURL: tt.baseURL,
				},
				Organization: tt.org,
			}
			provider := New(cfg)
			if provider == nil {
				t.Error("New() returned nil")
			}
		})
	}
}
