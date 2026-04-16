package types

import "context"

// ChatOptions represents options for chat completion
type ChatOptions struct {
	Model       string                 `json:"model,omitempty"`
	Temperature *float32               `json:"temperature,omitempty"`
	MaxTokens   *int                   `json:"max_tokens,omitempty"`
	TopP        *float32               `json:"top_p,omitempty"`
	Stop        []string               `json:"stop,omitempty"`
	Tools       []Tool                 `json:"tools,omitempty"`
	ToolChoice  interface{}            `json:"tool_choice,omitempty"` // "auto", "none", or ToolChoice
	Extra       map[string]interface{} `json:"-"`                     // Provider-specific options
}

// Tool represents a tool that can be called by the model
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function,omitempty"`
}

// ToolFunction represents a function tool definition
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// ToolChoice represents a specific tool to call
type ToolChoice struct {
	Type     string             `json:"type"`
	Function ToolChoiceFunction `json:"function,omitempty"`
}

// ToolChoiceFunction represents which function to call
type ToolChoiceFunction struct {
	Name string `json:"name"`
}

// ProviderConfig represents base configuration for any provider
type ProviderConfig struct {
	APIKey     string `json:"api_key,omitempty"`
	BaseURL    string `json:"base_url,omitempty"`    // For custom endpoints
	APIVersion string `json:"api_version,omitempty"` // For Azure, etc.
}

// LLMProvider defines the interface all providers must implement
type LLMProvider interface {
	// Chat sends messages and returns a complete response
	Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*ChatResponse, error)

	// Stream sends messages and returns a channel of response chunks
	Stream(ctx context.Context, messages []Message, opts *ChatOptions) (<-chan StreamChunk, error)

	// Type-safe native access methods
	AsOpenAI() (interface{}, bool)
	AsAnthropic() (interface{}, bool)
	AsGoogle() (interface{}, bool)
}
