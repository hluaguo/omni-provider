package types

// Role represents the role of a message sender
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ContentPart represents a part of message content (text or image)
type ContentPart interface {
	isContentPart()
}

// TextContent represents text content
type TextContent struct {
	Text string `json:"text"`
}

func (TextContent) isContentPart() {}

// ImageContent represents image content
type ImageContent struct {
	Source    string `json:"source"` // URL or base64 data
	MediaType string `json:"media_type,omitempty"`
}

func (ImageContent) isContentPart() {}

// ToolCall represents a tool call from the assistant
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function,omitempty"`
}

// ToolCallFunction represents function details in a tool call
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Message represents a unified message format across all providers
type Message struct {
	Role       Role        `json:"role"`
	Content    interface{} `json:"content"` // string or []ContentPart
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"` // For tool role messages
}

// StringContent returns content as string (helper)
func (m Message) StringContent() string {
	if s, ok := m.Content.(string); ok {
		return s
	}
	return ""
}

// ContentParts returns content as slice of ContentPart (helper)
func (m Message) ContentParts() []ContentPart {
	if parts, ok := m.Content.([]ContentPart); ok {
		return parts
	}
	return nil
}
