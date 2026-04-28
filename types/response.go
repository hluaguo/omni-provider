package types

// Usage represents token usage for a request
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatResponse represents a normalized chat completion response
type ChatResponse struct {
	Message Message     `json:"message"`
	Usage   Usage       `json:"usage"`
	Raw     interface{} `json:"-"` // Provider-native response (escape hatch)
}

// StreamChunk represents a chunk of a streaming response
type StreamChunk struct {
	Delta        string      `json:"delta"`           // Text delta
	FinishReason string      `json:"finish_reason"`   // stop, length, etc.
	Usage        *Usage      `json:"usage,omitempty"` // Usage may be present in final chunk
	Err          error       `json:"-"`               // Non-nil when streaming failed
	Raw          interface{} `json:"-"`               // Provider-native chunk
}

// FinishReason constants
const (
	FinishReasonStop          = "stop"
	FinishReasonLength        = "length"
	FinishReasonToolCalls     = "tool_calls"
	FinishReasonContentFilter = "content_filter"
)
