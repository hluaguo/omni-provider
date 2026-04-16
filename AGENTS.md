# Omni-Provider

A unified, provider-agnostic LLM client with zero agent abstractions. Bring your own orchestration.

## Overview

This library provides a single, consistent interface to multiple LLM providers (OpenAI, Anthropic, Google, etc.) without imposing any agent framework, workflow engine, or opinionated patterns. You get raw access to the underlying APIs through a unified interface.

## Philosophy

- **No agent abstractions**: We don't provide agent classes, workflow runners, or tool-calling frameworks
- **No hidden magic**: Direct access to provider-native features and response formats
- **Uniform API**: Same method signatures across all providers
- **User controls everything**: You build your own orchestration, memory, and tool handling

## Project Structure

```
src/
├── providers/           # Provider implementations
│   ├── base.ts         # Abstract provider interface
│   ├── openai.ts       # OpenAI provider
│   ├── anthropic.ts    # Anthropic provider
│   ├── google.ts       # Google Gemini provider
│   └── ...
├── types/              # Shared type definitions
│   ├── message.ts      # Message types (universal)
│   ├── response.ts     # Response types
│   └── provider.ts     # Provider configuration types
├── errors/             # Error classes
└── index.ts            # Main exports
```

## Core Concepts

### Provider Interface

All providers implement the same base interface:

```typescript
interface LLMProvider {
  // Unified chat completion
  chat(messages: Message[], options?: ChatOptions): Promise<ChatResponse>;
  
  // Streaming support
  stream(messages: Message[], options?: ChatOptions): AsyncIterable<StreamChunk>;
  
  // Provider-native access (escape hatch)
  native: NativeClient;
}
```

### Message Format

Universal message format across all providers:

```typescript
type Message = 
  | { role: 'system'; content: string }
  | { role: 'user'; content: string | ContentPart[] }
  | { role: 'assistant'; content: string | ContentPart[]; toolCalls?: ToolCall[] }
  | { role: 'tool'; toolCallId: string; content: string };
```

### Response Format

Normalized response with provider-specific metadata:

```typescript
interface ChatResponse {
  message: Message;
  usage: { promptTokens: number; completionTokens: number };
  raw: unknown; // Provider-native response (escape hatch)
}
```

## Usage Patterns

### Basic Usage

```typescript
import { createProvider } from 'omni-provider';

const provider = createProvider('openai', { apiKey: '...' });

const response = await provider.chat([
  { role: 'system', content: 'You are helpful.' },
  { role: 'user', content: 'Hello!' }
]);
```

### Multi-Provider

```typescript
const openai = createProvider('openai', { apiKey: '...' });
const anthropic = createProvider('anthropic', { apiKey: '...' });

// Same API, different providers
const [o, a] = await Promise.all([
  openai.chat([{ role: 'user', content: 'Hi' }]),
  anthropic.chat([{ role: 'user', content: 'Hi' }])
]);
```

### Streaming

```typescript
for await (const chunk of provider.stream(messages)) {
  process.stdout.write(chunk.delta);
}
```

### Access Native Client

When you need provider-specific features:

```typescript
// Escape hatch to native SDK
const openaiClient = provider.native;
const response = await openaiClient.beta.chat.completions.parse({...});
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

1. Create `src/providers/{name}.ts`
2. Implement `LLMProvider` interface
3. Add to `createProvider()` factory
4. Export types in `src/index.ts`

See existing providers for implementation patterns.

## Testing

Test against multiple providers:

```bash
# Run tests against all configured providers
npm test:providers

# Test specific provider
PROVIDER=openai npm test
```

## Dependencies

Keep dependencies minimal:
- Only include official provider SDKs as optional peer dependencies
- No heavy framework dependencies
- Users install only what they need

## Error Handling

All errors extend `ProviderError`:

```typescript
import { ProviderError, RateLimitError, AuthenticationError } from 'omni-provider';

try {
  await provider.chat(messages);
} catch (err) {
  if (err instanceof RateLimitError) {
    // Handle rate limiting
  }
}
```
