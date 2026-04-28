# Omni Provider

One Go interface for OpenAI, Anthropic, and Google Gemini.

Small on purpose. No agents, memory, retries, prompt templates, workflow engine, or hidden orchestration. It normalizes the parts that are useful to share and leaves the rest to the native SDKs.

## Install

```bash
go get github.com/hluaguo/omni-provider
```

## Use

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	omni "github.com/hluaguo/omni-provider"
)

func main() {
	ctx := context.Background()

	provider, err := omni.SimpleCreateWithContext(
		ctx,
		omni.ProviderOpenAI,
		os.Getenv("OPENAI_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := provider.Chat(ctx, []omni.Message{
		{Role: omni.RoleUser, Content: "Say one useful thing."},
	}, &omni.ChatOptions{Model: "gpt-4o-mini"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(resp.Message.StringContent())
}
```

## Stream

```go
chunks, err := provider.Stream(ctx, messages, &omni.ChatOptions{Model: "gpt-4o-mini"})
if err != nil {
	log.Fatal(err)
}

for chunk := range chunks {
	if chunk.Err != nil {
		log.Fatal(chunk.Err)
	}
	fmt.Print(chunk.Delta)
}
```

## Providers

```go
openai, _ := omni.SimpleCreateWithContext(ctx, omni.ProviderOpenAI, openaiKey)
anthropic, _ := omni.SimpleCreateWithContext(ctx, omni.ProviderAnthropic, anthropicKey)
google, _ := omni.SimpleCreateWithContext(ctx, omni.ProviderGoogle, googleKey)
```

All implement:

```go
type LLMProvider interface {
	Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*ChatResponse, error)
	Stream(ctx context.Context, messages []Message, opts *ChatOptions) (<-chan StreamChunk, error)

	AsOpenAI() (interface{}, bool)
	AsAnthropic() (interface{}, bool)
	AsGoogle() (interface{}, bool)
}
```

## Shape

```go
type Message struct {
	Role       Role
	Content    interface{} // string or []ContentPart
	ToolCalls  []ToolCall
	ToolCallID string
}

type ChatOptions struct {
	Model       string
	Temperature *float32
	MaxTokens   *int
	TopP        *float32
	Stop        []string
	Tools       []Tool
	ToolChoice  interface{}
	Extra       map[string]interface{}
}
```

## Escape Hatch

```go
if client, ok := provider.AsOpenAI(); ok {
	_ = client // native OpenAI SDK client
}
```

## Design

- One tiny interface.
- Provider-native clients remain available.
- Tool use is data, not a framework.
- Conversation state belongs to your application.
- Examples show calls, not architecture.

## Test

```bash
go test ./...
```

## License

MIT
