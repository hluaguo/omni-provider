# Omni-Provider

A unified, provider-agnostic LLM client for Go with zero agent abstractions. Bring your own orchestration.

[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org)

## Overview

This library provides a single, consistent interface to multiple LLM providers (OpenAI, Anthropic, Google Gemini) without imposing any agent framework, workflow engine, or opinionated patterns. You get raw access to the underlying APIs through a unified interface.

**Philosophy:**
- ✅ No agent abstractions
- ✅ No hidden magic
- ✅ Uniform API across providers
- ✅ You control everything

## Installation

```bash
go get github.com/example/omni-provider
```

## Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    omniprovider "github.com/example/omni-provider"
)

func main() {
    ctx := context.Background()
    
    // Create a provider
    provider, err := omniprovider.SimpleCreateWithContext(
        ctx,
        omniprovider.ProviderOpenAI,
        os.Getenv("OPENAI_API_KEY"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Send a message
    resp, err := provider.Chat(ctx, []omniprovider.Message{
        {Role: omniprovider.RoleSystem, Content: "You are helpful."},
        {Role: omniprovider.RoleUser, Content: "Hello!"},
    }, nil)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(resp.Message.StringContent())
}
```

### Streaming

```go
chunks, err := provider.Stream(ctx, messages, nil)
if err != nil {
    log.Fatal(err)
}

for chunk := range chunks {
    fmt.Print(chunk.Delta)
}
```

### Multi-Provider

```go
openai, _ := omniprovider.SimpleCreateWithContext(ctx, omniprovider.ProviderOpenAI, openaiKey)
anthropic, _ := omniprovider.SimpleCreateWithContext(ctx, omniprovider.ProviderAnthropic, anthropicKey)

// Same API, different providers
resp1, _ := openai.Chat(ctx, messages, nil)
resp2, _ := anthropic.Chat(ctx, messages, nil)
```

## Supported Providers

| Provider | Import Path | Authentication |
|----------|-------------|----------------|
| OpenAI | `omniprovider.ProviderOpenAI` | API Key |
| Anthropic | `omniprovider.ProviderAnthropic` | API Key |
| Google Gemini | `omniprovider.ProviderGoogle` | API Key or Vertex AI |

## Core Interface

All providers implement:

```go
type LLMProvider interface {
    // Chat sends messages and returns a complete response
    Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*ChatResponse, error)
    
    // Stream sends messages and returns a channel of response chunks
    Stream(ctx context.Context, messages []Message, opts *ChatOptions) (<-chan StreamChunk, error)
    
    // Type-safe native access
    AsOpenAI() (interface{}, bool)
    AsAnthropic() (interface{}, bool)
    AsGoogle() (interface{}, bool)
}
```

## Message Format

Universal message format across all providers:

```go
type Message struct {
    Role      Role         // system, user, assistant, tool
    Content   interface{}  // string or []ContentPart
    ToolCalls []ToolCall   // For assistant messages
    ToolCallID string      // For tool role messages
}
```

## Configuration Options

```go
type ChatOptions struct {
    Model          string
    Temperature    *float32
    MaxTokens      *int
    TopP           *float32
    Stop           []string
    Tools          []Tool
    ToolChoice     interface{}
    Extra          map[string]interface{} // Provider-specific options
}
```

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
case *errors.NotFoundError:
    // Handle model not found
    log.Fatal("Model not available")
}
```

## Native Client Access

When you need provider-specific features:

```go
// Escape hatch to native SDK
if openaiClient, ok := provider.AsOpenAI(); ok {
    client := openaiClient.(*openai.Client)
    // Use native SDK methods
}
```

## Factory Pattern

For applications using multiple providers:

```go
factory := omniprovider.NewFactory()

// Register configurations
factory.RegisterOpenAI(omniprovider.OpenAIConfig{
    ProviderConfig: omniprovider.ProviderConfig{APIKey: openaiKey},
})
factory.RegisterAnthropic(omniprovider.AnthropicConfig{
    ProviderConfig: omniprovider.ProviderConfig{APIKey: anthropicKey},
})

// Create providers dynamically
provider, err := factory.CreateWithContext(ctx, omniprovider.ProviderOpenAI)
```

## Examples

See the `examples/` directory:

- `examples/basic/` - Simple chat completion
- `examples/streaming/` - Streaming responses
- `examples/multi-provider/` - Concurrent multi-provider queries

## What This Library Does NOT Do

- ❌ Define agent classes or behaviors
- ❌ Provide memory/storage implementations
- ❌ Implement tool-calling frameworks
- ❌ Manage conversation state
- ❌ Handle retry logic or fallbacks
- ❌ Provide prompt templates

## What This Library DOES

- ✅ Normalizes message formats
- ✅ Unifies streaming interfaces
- ✅ Maps provider-specific errors
- ✅ Exposes native clients for full access
- ✅ Handles authentication/configuration
- ✅ Minimal overhead (thin wrapper)

## License

MIT
