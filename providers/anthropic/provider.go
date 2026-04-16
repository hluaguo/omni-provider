package anthropic

import (
	"context"
	"io"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/example/omni-provider/errors"
	"github.com/example/omni-provider/types"
)

const providerName = "anthropic"

// Provider implements the LLMProvider interface for Anthropic
type Provider struct {
	client anthropic.Client
	config Config
}

// Config represents Anthropic-specific configuration
type Config struct {
	types.ProviderConfig
}

// New creates a new Anthropic provider
func New(cfg Config) *Provider {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}

	return &Provider{
		client: anthropic.NewClient(opts...),
		config: cfg,
	}
}

// Chat implements the LLMProvider interface
func (p *Provider) Chat(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (*types.ChatResponse, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	// Convert messages to Anthropic format
	anthropicMessages := make([]anthropic.MessageParam, 0, len(messages))
	var systemBlocks []anthropic.TextBlockParam

	for _, msg := range messages {
		if msg.Role == types.RoleSystem {
			// Anthropic handles system messages separately
			systemBlocks = append(systemBlocks, anthropic.TextBlockParam{
				Type: "text",
				Text: msg.StringContent(),
			})
		} else {
			anthropicMessages = append(anthropicMessages, toAnthropicMessage(msg))
		}
	}

	// Build request
	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	req := anthropic.MessageNewParams{
		Model:     model,
		Messages:  anthropicMessages,
		MaxTokens: int64(getMaxTokens(opts)),
	}

	if len(systemBlocks) > 0 {
		req.System = systemBlocks
	}

	if opts.Temperature != nil {
		req.Temperature = param.NewOpt(float64(*opts.Temperature))
	}
	if opts.TopP != nil {
		req.TopP = param.NewOpt(float64(*opts.TopP))
	}

	resp, err := p.client.Messages.New(ctx, req)
	if err != nil {
		return nil, mapAnthropicError(err)
	}

	// Extract content from response
	content := ""
	for _, block := range resp.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	return &types.ChatResponse{
		Message: types.Message{
			Role:    types.RoleAssistant,
			Content: content,
		},
		Usage: types.Usage{
			PromptTokens:     int(resp.Usage.InputTokens),
			CompletionTokens: int(resp.Usage.OutputTokens),
			TotalTokens:      int(resp.Usage.InputTokens + resp.Usage.OutputTokens),
		},
		Raw: resp,
	}, nil
}

// Stream implements the LLMProvider interface
func (p *Provider) Stream(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (<-chan types.StreamChunk, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	// Convert messages to Anthropic format
	anthropicMessages := make([]anthropic.MessageParam, 0, len(messages))
	var systemBlocks []anthropic.TextBlockParam

	for _, msg := range messages {
		if msg.Role == types.RoleSystem {
			systemBlocks = append(systemBlocks, anthropic.TextBlockParam{
				Type: "text",
				Text: msg.StringContent(),
			})
		} else {
			anthropicMessages = append(anthropicMessages, toAnthropicMessage(msg))
		}
	}

	// Build request
	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	req := anthropic.MessageNewParams{
		Model:     model,
		Messages:  anthropicMessages,
		MaxTokens: int64(getMaxTokens(opts)),
	}

	if len(systemBlocks) > 0 {
		req.System = systemBlocks
	}

	if opts.Temperature != nil {
		req.Temperature = param.NewOpt(float64(*opts.Temperature))
	}

	stream := p.client.Messages.NewStreaming(ctx, req)

	ch := make(chan types.StreamChunk)
	go func() {
		defer close(ch)

		for stream.Next() {
			event := stream.Current()

			// Handle content block delta events - check if Text field is set
			if event.Delta.Text != "" {
				chunk := types.StreamChunk{
					Delta: event.Delta.Text,
					Raw:   event,
				}
				select {
				case ch <- chunk:
				case <-ctx.Done():
					return
				}
			}
		}

		if err := stream.Err(); err != nil && err != io.EOF {
			// Error handling
		}
	}()

	return ch, nil
}

// AsOpenAI returns nil (not an OpenAI client)
func (p *Provider) AsOpenAI() (interface{}, bool) {
	return nil, false
}

// AsAnthropic returns the native Anthropic client
func (p *Provider) AsAnthropic() (interface{}, bool) {
	return p.client, true
}

// AsGoogle returns nil (not a Google client)
func (p *Provider) AsGoogle() (interface{}, bool) {
	return nil, false
}

// Helper functions

func toAnthropicMessage(msg types.Message) anthropic.MessageParam {
	content := msg.StringContent()

	switch msg.Role {
	case types.RoleUser:
		return anthropic.MessageParam{
			Role: "user",
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(content),
			},
		}
	case types.RoleAssistant:
		return anthropic.MessageParam{
			Role: "assistant",
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(content),
			},
		}
	default:
		return anthropic.MessageParam{
			Role: "user",
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(content),
			},
		}
	}
}

func getModel(opts *types.ChatOptions) (string, error) {
	if opts != nil && opts.Model != "" {
		return opts.Model, nil
	}
	return "", errors.New(providerName, "missing_model", "model is required")
}

func getMaxTokens(opts *types.ChatOptions) int {
	if opts != nil && opts.MaxTokens != nil {
		return *opts.MaxTokens
	}
	return 1024 // Default max tokens
}

func mapAnthropicError(err error) error {
	if err == nil {
		return nil
	}

	// Try to extract error details from the error string
	errStr := err.Error()

	// Check for specific error patterns
	if contains(errStr, "rate_limit") {
		return &errors.RateLimitError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "rate_limit_exceeded",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if contains(errStr, "authentication") || contains(errStr, "invalid_api_key") {
		return &errors.AuthenticationError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "authentication_error",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if contains(errStr, "not_found") {
		return &errors.NotFoundError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "not_found",
				Message:  errStr,
				Cause:    err,
			},
		}
	}

	return errors.Wrap(providerName, "unknown", err)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr, 0))
}

func containsAt(s, substr string, start int) bool {
	if start >= len(s) {
		return false
	}
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
