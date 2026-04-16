# Omni-Provider

A unified, provider-agnostic LLM client for Go with zero agent abstractions. Bring your own orchestration.

## Overview

This library provides a single, consistent interface to multiple LLM providers (OpenAI, Anthropic, Google, etc.) without imposing any agent framework, workflow engine, or opinionated patterns. You get raw access to the underlying APIs through a unified interface.

## Philosophy

- **No agent abstractions**: We don't provide agent classes, workflow runners, or tool-calling frameworks
- **No hidden magic**: Direct access to provider-native features and response formats
- **Uniform API**: Same method signatures across all providers
- **User controls everything**: You build your own orchestration, memory, and tool handling

## Project Structure

```
omni-provider/
├── providers/           # Provider implementations
│   ├── openai/         # OpenAI provider
│   ├── anthropic/      # Anthropic provider
│   ├── google/         # Google Gemini provider
│   └── provider.go     # LLMProvider interface
├── types/              # Shared type definitions
│   ├── message.go      # Message types (universal)
│   ├── response.go     # Response types
│   └── provider.go     # Provider configuration types
├── errors/             # Error classes
│   └── errors.go
├── factory.go          # Provider factory
├── omniprovider.go     # Main exports
└── examples/           # Usage examples
    ├── basic/
    ├── streaming/
    └── multi-provider/
```

## Core Concepts

### Provider Interface

All providers implement the same base interface:

```go
type LLMProvider interface {
    // Unified chat completion
    Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*ChatResponse, error)
    
    // Streaming support
    Stream(ctx context.Context, messages []Message, opts *ChatOptions) (<-chan StreamChunk, error)
    
    // Type-safe native access
    AsOpenAI() (interface{}, bool)
    AsAnthropic() (interface{}, bool)
    AsGoogle() (interface{}, bool)
}
```

### Message Format

Universal message format across all providers:

```go
type Message struct {
    Role      Role         // system, user, assistant, tool
    Content   interface{}  // string or []ContentPart
    ToolCalls []ToolCall   // For assistant messages
    ToolCallID string      // For tool role messages
}
```

### Response Format

Normalized response with provider-specific metadata:

```go
type ChatResponse struct {
    Message Message     // Assistant response
    Usage   Usage       // Token usage
    Raw     interface{} // Provider-native response (escape hatch)
}
```

## Usage Patterns

### Basic Usage

```go
import omniprovider "github.com/example/omni-provider"

provider := omniprovider.New(omniprovider.Config{
    Provider: "openai",
    APIKey:   os.Getenv("OPENAI_API_KEY"),
})

resp, err := provider.Chat(ctx, []omniprovider.Message{
    {Role: omniprovider.RoleSystem, Content: "You are helpful."},
    {Role: omniprovider.RoleUser, Content: "Hello!"},
}, nil)
```

### Multi-Provider

```go
openai := omniprovider.New(omniprovider.Config{
    Provider: "openai",
    APIKey:   openaiKey,
})
anthropic := omniprovider.New(omniprovider.Config{
    Provider: "anthropic",
    APIKey:   anthropicKey,
})

// Same API, different providers
resp1, _ := openai.Chat(ctx, messages, nil)
resp2, _ := anthropic.Chat(ctx, messages, nil)
```

### Streaming

```go
chunks, err := provider.Stream(ctx, messages, nil)
for chunk := range chunks {
    fmt.Print(chunk.Delta)
}
```

### Access Native Client

When you need provider-specific features:

```go
// Escape hatch to native SDK
if openaiClient, ok := provider.AsOpenAI(); ok {
    client := openaiClient.(*openai.Client)
    // Use native SDK methods
}
```

## Design Decisions

### Why No Agent Framework?

Most agent libraries impose their own:
- State management patterns
- Tool definition schemas
- Memory systems
- Workflow orchestration

This library intentionally avoids these. You know your use case better than we do.

### What This Library Does NOT Do

- ❌ Define agent classes or behaviors
- ❌ Provide memory/storage implementations
- ❌ Implement tool-calling frameworks
- ❌ Manage conversation state
- ❌ Handle retry logic or fallbacks
- ❌ Provide prompt templates

### What This Library DOES

- ✅ Normalizes message formats
- ✅ Unifies streaming interfaces
- ✅ Maps provider-specific errors
- ✅ Exposes native clients for full access
- ✅ Handles authentication/configuration
- ✅ Minimal overhead (thin wrapper)

## Adding New Providers

1. Create `providers/{name}/provider.go`
2. Implement `LLMProvider` interface
3. Add to `factory.go`
4. Export types in `omniprovider.go`

See existing providers for implementation patterns.

## Testing

Test against multiple providers:

```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./providers/openai
```

## Dependencies

Keep dependencies minimal:
- Only include official provider SDKs
- No heavy framework dependencies
- Users install only what they need

## Error Handling

All errors extend `ProviderError`:

```go
import "github.com/example/omni-provider/errors"

switch err.(type) {
case *errors.RateLimitError:
    // Handle rate limiting
    time.Sleep(time.Second * 10)
case *errors.AuthenticationError:
    // Handle auth failure
    log.Fatal("Invalid API key")
}
```
