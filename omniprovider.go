// Package omniprovider provides a unified interface to multiple LLM providers
// (OpenAI, Anthropic, Google Gemini) without imposing any agent framework
// or opinionated patterns.
//
// Basic usage:
//
//	provider := omniprovider.New(omniprovider.Config{
//	    Provider: "openai",
//	    APIKey:   os.Getenv("OPENAI_API_KEY"),
//	})
//
//	resp, err := provider.Chat(ctx, []types.Message{
//	    {Role: types.RoleUser, Content: "Hello!"},
//	}, nil)
//
// Streaming usage:
//
//	chunks, err := provider.Stream(ctx, messages, nil)
//	for chunk := range chunks {
//	    fmt.Print(chunk.Delta)
//	}
//
// Native client access:
//
//	if openaiClient, ok := provider.AsOpenAI(); ok {
//	    // Use native OpenAI client for provider-specific features
//	}
package omniprovider

import (
	"github.com/hluaguo/omni-provider/providers/anthropic"
	"github.com/hluaguo/omni-provider/providers/google"
	"github.com/hluaguo/omni-provider/providers/openai"
	"github.com/hluaguo/omni-provider/types"
)

// Re-export types for convenience
type (
	Message        = types.Message
	Role           = types.Role
	ContentPart    = types.ContentPart
	TextContent    = types.TextContent
	ImageContent   = types.ImageContent
	ToolCall       = types.ToolCall
	Tool           = types.Tool
	ChatResponse   = types.ChatResponse
	ChatOptions    = types.ChatOptions
	Usage          = types.Usage
	StreamChunk    = types.StreamChunk
	ProviderConfig = types.ProviderConfig
)

// Re-export role constants
const (
	RoleSystem    = types.RoleSystem
	RoleUser      = types.RoleUser
	RoleAssistant = types.RoleAssistant
	RoleTool      = types.RoleTool
)

// Re-export finish reason constants
const (
	FinishReasonStop          = types.FinishReasonStop
	FinishReasonLength        = types.FinishReasonLength
	FinishReasonToolCalls     = types.FinishReasonToolCalls
	FinishReasonContentFilter = types.FinishReasonContentFilter
)

// Re-export provider configs
type (
	OpenAIConfig    = openai.Config
	AnthropicConfig = anthropic.Config
	GoogleConfig    = google.Config
)
