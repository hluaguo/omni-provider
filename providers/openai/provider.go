package openai

import (
	"context"
	"fmt"

	"github.com/example/omni-provider/errors"
	"github.com/example/omni-provider/types"
	oai "github.com/sashabaranov/go-openai"
)

func stringFromInterface(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

const providerName = "openai"

// Provider implements the LLMProvider interface for OpenAI
type Provider struct {
	client *oai.Client
	config Config
}

// Config represents OpenAI-specific configuration
type Config struct {
	types.ProviderConfig
	Organization string // Optional organization ID
}

// New creates a new OpenAI provider
func New(cfg Config) *Provider {
	clientConfig := oai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		clientConfig.BaseURL = cfg.BaseURL
	}
	if cfg.Organization != "" {
		clientConfig.OrgID = cfg.Organization
	}

	return &Provider{
		client: oai.NewClientWithConfig(clientConfig),
		config: cfg,
	}
}

// Chat implements the LLMProvider interface
func (p *Provider) Chat(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (*types.ChatResponse, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	oaiMessages := make([]oai.ChatCompletionMessage, len(messages))
	for i, msg := range messages {
		oaiMessages[i] = toOpenAIMessage(msg)
	}

	req := oai.ChatCompletionRequest{
		Model:    getModel(opts),
		Messages: oaiMessages,
	}

	if opts.Temperature != nil {
		req.Temperature = *opts.Temperature
	}
	if opts.MaxTokens != nil {
		req.MaxTokens = *opts.MaxTokens
	}
	if opts.TopP != nil {
		req.TopP = *opts.TopP
	}
	if len(opts.Stop) > 0 {
		req.Stop = opts.Stop
	}
	if len(opts.Tools) > 0 {
		req.Tools = toOpenAITools(opts.Tools)
	}

	resp, err := p.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, mapOpenAIError(err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New(providerName, "no_choices", "no choices in response")
	}

	choice := resp.Choices[0]
	return &types.ChatResponse{
		Message: types.Message{
			Role:      types.RoleAssistant,
			Content:   choice.Message.Content,
			ToolCalls: fromOpenAIToolCalls(choice.Message.ToolCalls),
		},
		Usage: types.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
		Raw: resp,
	}, nil
}

// Stream implements the LLMProvider interface
func (p *Provider) Stream(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (<-chan types.StreamChunk, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	oaiMessages := make([]oai.ChatCompletionMessage, len(messages))
	for i, msg := range messages {
		oaiMessages[i] = toOpenAIMessage(msg)
	}

	req := oai.ChatCompletionRequest{
		Model:    getModel(opts),
		Messages: oaiMessages,
		Stream:   true,
	}

	if opts.Temperature != nil {
		req.Temperature = *opts.Temperature
	}
	if opts.MaxTokens != nil {
		req.MaxTokens = *opts.MaxTokens
	}
	if opts.TopP != nil {
		req.TopP = *opts.TopP
	}

	stream, err := p.client.CreateChatCompletionStream(ctx, req)
	if err != nil {
		return nil, mapOpenAIError(err)
	}

	ch := make(chan types.StreamChunk)
	go func() {
		defer close(ch)
		defer stream.Close()

		for {
			resp, err := stream.Recv()
			if err != nil {
				return
			}

			if len(resp.Choices) > 0 {
				choice := resp.Choices[0]
				chunk := types.StreamChunk{
					Delta:        choice.Delta.Content,
					FinishReason: string(choice.FinishReason),
					Raw:          resp,
				}

				select {
				case ch <- chunk:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return ch, nil
}

// AsOpenAI returns the native OpenAI client
func (p *Provider) AsOpenAI() (interface{}, bool) {
	return p.client, true
}

// AsAnthropic returns nil (not an Anthropic client)
func (p *Provider) AsAnthropic() (interface{}, bool) {
	return nil, false
}

// AsGoogle returns nil (not a Google client)
func (p *Provider) AsGoogle() (interface{}, bool) {
	return nil, false
}

// Helper functions

func toOpenAIMessage(msg types.Message) oai.ChatCompletionMessage {
	return oai.ChatCompletionMessage{
		Role:       string(msg.Role),
		Content:    msg.StringContent(),
		ToolCalls:  toOpenAIToolCalls(msg.ToolCalls),
		ToolCallID: msg.ToolCallID,
	}
}

func toOpenAIToolCalls(calls []types.ToolCall) []oai.ToolCall {
	if calls == nil {
		return nil
	}
	result := make([]oai.ToolCall, len(calls))
	for i, call := range calls {
		result[i] = oai.ToolCall{
			ID:   call.ID,
			Type: oai.ToolType(call.Type),
			Function: oai.FunctionCall{
				Name:      call.Function.Name,
				Arguments: call.Function.Arguments,
			},
		}
	}
	return result
}

func fromOpenAIToolCalls(calls []oai.ToolCall) []types.ToolCall {
	if calls == nil {
		return nil
	}
	result := make([]types.ToolCall, len(calls))
	for i, call := range calls {
		result[i] = types.ToolCall{
			ID:   call.ID,
			Type: string(call.Type),
			Function: types.ToolCallFunction{
				Name:      call.Function.Name,
				Arguments: call.Function.Arguments,
			},
		}
	}
	return result
}

func toOpenAITools(tools []types.Tool) []oai.Tool {
	result := make([]oai.Tool, len(tools))
	for i, tool := range tools {
		result[i] = oai.Tool{
			Type: oai.ToolType(tool.Type),
			Function: &oai.FunctionDefinition{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			},
		}
	}
	return result
}

func getModel(opts *types.ChatOptions) string {
	if opts.Model != "" {
		return opts.Model
	}
	return oai.GPT4oMini // Default model
}

func mapOpenAIError(err error) error {
	if err == nil {
		return nil
	}

	// Try to extract APIError details
	if apiErr, ok := err.(*oai.APIError); ok {
		codeStr := stringFromInterface(apiErr.Code)
		switch codeStr {
		case "rate_limit_exceeded":
			return &errors.RateLimitError{
				ProviderError: errors.ProviderError{
					Provider: providerName,
					Code:     codeStr,
					Message:  apiErr.Message,
					Cause:    err,
				},
			}
		case "invalid_api_key", "authentication_error":
			return &errors.AuthenticationError{
				ProviderError: errors.ProviderError{
					Provider: providerName,
					Code:     codeStr,
					Message:  apiErr.Message,
					Cause:    err,
				},
			}
		case "model_not_found":
			return &errors.NotFoundError{
				ProviderError: errors.ProviderError{
					Provider: providerName,
					Code:     codeStr,
					Message:  apiErr.Message,
					Cause:    err,
				},
			}
		}
		return errors.Wrap(providerName, codeStr, err)
	}

	return errors.Wrap(providerName, "unknown", err)
}
