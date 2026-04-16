package types

import (
	"testing"
)

func TestMessage_StringContent(t *testing.T) {
	tests := []struct {
		name     string
		message  Message
		expected string
	}{
		{
			name: "string content",
			message: Message{
				Role:    RoleUser,
				Content: "Hello",
			},
			expected: "Hello",
		},
		{
			name: "non-string content",
			message: Message{
				Role:    RoleUser,
				Content: []ContentPart{TextContent{Text: "Hello"}},
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.message.StringContent()
			if got != tt.expected {
				t.Errorf("StringContent() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestRole_Constants(t *testing.T) {
	if RoleSystem != "system" {
		t.Errorf("RoleSystem = %v, want %v", RoleSystem, "system")
	}
	if RoleUser != "user" {
		t.Errorf("RoleUser = %v, want %v", RoleUser, "user")
	}
	if RoleAssistant != "assistant" {
		t.Errorf("RoleAssistant = %v, want %v", RoleAssistant, "assistant")
	}
	if RoleTool != "tool" {
		t.Errorf("RoleTool = %v, want %v", RoleTool, "tool")
	}
}
