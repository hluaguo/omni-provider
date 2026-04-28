package openai

import (
	"context"
	"fmt"
	"strings"

	"github.com/example/omni-provider/errors"
	"github.com/example/omni-provider/types"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
)

const providerName = "openai"

// Provider implements the LLMProvider interface for OpenAI
type Provider struct {
	client openai.Client
	config Config
}

// Config represents OpenAI-specific configuration
type Config struct {
	types.ProviderConfig
	Organization string // Optional organization ID
}

// New creates a new OpenAI provider
func New(cfg Config) *Provider {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	if cfg.Organization != "" {
		opts = append(opts, option.WithHeader("OpenAI-Organization", cfg.Organization))
	}

	return &Provider{
		client: openai.NewClient(opts...),
		config: cfg,
	}
}

// Chat implements the LLMProvider interface
func (p *Provider) Chat(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (*types.ChatResponse, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	oaiMessages := make([]openai.ChatCompletionMessageParamUnion, len(messages))
	for i, msg := range messages {
		oaiMessages[i] = toOpenAIMessage(msg)
	}

	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	req := newChatCompletionParams(model, oaiMessages, opts)

	resp, err := p.client.Chat.Completions.New(ctx, req)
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
			PromptTokens:     int(resp.Usage.PromptTokens),
			CompletionTokens: int(resp.Usage.CompletionTokens),
			TotalTokens:      int(resp.Usage.TotalTokens),
		},
		Raw: resp,
	}, nil
}

// Stream implements the LLMProvider interface
func (p *Provider) Stream(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (<-chan types.StreamChunk, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	oaiMessages := make([]openai.ChatCompletionMessageParamUnion, len(messages))
	for i, msg := range messages {
		oaiMessages[i] = toOpenAIMessage(msg)
	}

	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	req := newChatCompletionParams(model, oaiMessages, opts)

	stream := p.client.Chat.Completions.NewStreaming(ctx, req)

	ch := make(chan types.StreamChunk)
	go func() {
		defer close(ch)

		for stream.Next() {
			chunk := stream.Current()

			if len(chunk.Choices) > 0 {
				choice := chunk.Choices[0]
				streamChunk := types.StreamChunk{
					Delta:        choice.Delta.Content,
					FinishReason: string(choice.FinishReason),
					Raw:          chunk,
				}

				select {
				case ch <- streamChunk:
				case <-ctx.Done():
					return
				}
			}
		}

		if err := stream.Err(); err != nil {
			select {
			case ch <- types.StreamChunk{Err: mapOpenAIError(err)}:
			case <-ctx.Done():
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

func toOpenAIMessage(msg types.Message) openai.ChatCompletionMessageParamUnion {
	switch msg.Role {
	case types.RoleSystem:
		return openai.SystemMessage(toOpenAITextContent(msg.Content))
	case types.RoleUser:
		return toOpenAIUserMessage(msg.Content)
	case types.RoleAssistant:
		if len(msg.ToolCalls) == 0 {
			return openai.AssistantMessage(toOpenAITextContent(msg.Content))
		}
		return openai.ChatCompletionMessageParamUnion{
			OfAssistant: &openai.ChatCompletionAssistantMessageParam{
				Content: openai.ChatCompletionAssistantMessageParamContentUnion{
					OfString: param.NewOpt(toOpenAITextContent(msg.Content)),
				},
				ToolCalls: toOpenAIToolCalls(msg.ToolCalls),
			},
		}
	case types.RoleTool:
		return openai.ToolMessage(toOpenAITextContent(msg.Content), msg.ToolCallID)
	default:
		return toOpenAIUserMessage(msg.Content)
	}
}

func newChatCompletionParams(model string, messages []openai.ChatCompletionMessageParamUnion, opts *types.ChatOptions) openai.ChatCompletionNewParams {
	req := openai.ChatCompletionNewParams{
		Model:    model,
		Messages: messages,
	}

	if opts.Temperature != nil {
		req.Temperature = param.NewOpt(float64(*opts.Temperature))
	}
	if opts.MaxTokens != nil {
		req.MaxTokens = param.NewOpt(int64(*opts.MaxTokens))
	}
	if opts.TopP != nil {
		req.TopP = param.NewOpt(float64(*opts.TopP))
	}
	if len(opts.Stop) > 0 {
		req.Stop = openai.ChatCompletionNewParamsStopUnion{
			OfStringArray: opts.Stop,
		}
	}
	if len(opts.Tools) > 0 {
		req.Tools = toOpenAITools(opts.Tools)
	}
	if opts.ToolChoice != nil {
		req.ToolChoice = toOpenAIToolChoice(opts.ToolChoice)
	}

	return req
}

func toOpenAITextContent(content interface{}) string {
	switch c := content.(type) {
	case string:
		return c
	case []types.ContentPart:
		var b strings.Builder
		for _, part := range c {
			if text, ok := part.(types.TextContent); ok {
				b.WriteString(text.Text)
			}
		}
		return b.String()
	default:
		return ""
	}
}

func toOpenAIUserMessage(content interface{}) openai.ChatCompletionMessageParamUnion {
	parts, ok := toOpenAIUserContentParts(content)
	if ok {
		return openai.UserMessage(parts)
	}
	return openai.UserMessage(toOpenAITextContent(content))
}

func toOpenAIUserContentParts(content interface{}) ([]openai.ChatCompletionContentPartUnionParam, bool) {
	parts, ok := content.([]types.ContentPart)
	if !ok {
		return nil, false
	}

	result := make([]openai.ChatCompletionContentPartUnionParam, 0, len(parts))
	for _, part := range parts {
		switch p := part.(type) {
		case types.TextContent:
			result = append(result, openai.TextContentPart(p.Text))
		case types.ImageContent:
			result = append(result, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
				URL: imageSourceForOpenAI(p),
			}))
		}
	}
	return result, true
}

func imageSourceForOpenAI(image types.ImageContent) string {
	if image.MediaType == "" || strings.HasPrefix(image.Source, "http://") || strings.HasPrefix(image.Source, "https://") || strings.HasPrefix(image.Source, "data:") {
		return image.Source
	}
	return fmt.Sprintf("data:%s;base64,%s", image.MediaType, image.Source)
}

func toOpenAIToolCalls(calls []types.ToolCall) []openai.ChatCompletionMessageToolCallParam {
	if calls == nil {
		return nil
	}
	result := make([]openai.ChatCompletionMessageToolCallParam, len(calls))
	for i, call := range calls {
		result[i] = openai.ChatCompletionMessageToolCallParam{
			ID: call.ID,
			// Type is omitted, defaults to "function"
			Function: openai.ChatCompletionMessageToolCallFunctionParam{
				Name:      call.Function.Name,
				Arguments: call.Function.Arguments,
			},
		}
	}
	return result
}

func fromOpenAIToolCalls(calls []openai.ChatCompletionMessageToolCall) []types.ToolCall {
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

func toOpenAITools(tools []types.Tool) []openai.ChatCompletionToolParam {
	result := make([]openai.ChatCompletionToolParam, len(tools))
	for i, tool := range tools {
		result[i] = openai.ChatCompletionToolParam{
			// Type is omitted, defaults to "function"
			Function: openai.FunctionDefinitionParam{
				Name:        tool.Function.Name,
				Description: param.NewOpt(tool.Function.Description),
				Parameters:  tool.Function.Parameters,
			},
		}
	}
	return result
}

func toOpenAIToolChoice(choice interface{}) openai.ChatCompletionToolChoiceOptionUnionParam {
	switch c := choice.(type) {
	case string:
		return openai.ChatCompletionToolChoiceOptionUnionParam{OfAuto: param.NewOpt(c)}
	case types.ToolChoice:
		return openai.ChatCompletionToolChoiceOptionParamOfChatCompletionNamedToolChoice(openai.ChatCompletionNamedToolChoiceFunctionParam{
			Name: c.Function.Name,
		})
	case *types.ToolChoice:
		if c == nil {
			return openai.ChatCompletionToolChoiceOptionUnionParam{}
		}
		return openai.ChatCompletionToolChoiceOptionParamOfChatCompletionNamedToolChoice(openai.ChatCompletionNamedToolChoiceFunctionParam{
			Name: c.Function.Name,
		})
	default:
		return openai.ChatCompletionToolChoiceOptionUnionParam{}
	}
}

func getModel(opts *types.ChatOptions) (string, error) {
	if opts != nil && opts.Model != "" {
		return opts.Model, nil
	}
	return "", errors.New(providerName, "missing_model", "model is required")
}

func mapOpenAIError(err error) error {
	if err == nil {
		return nil
	}

	errStr := err.Error()

	// Check for specific error patterns
	if strings.Contains(errStr, "rate_limit") {
		return &errors.RateLimitError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "rate_limit_exceeded",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if strings.Contains(errStr, "authentication") || strings.Contains(errStr, "invalid_api_key") {
		return &errors.AuthenticationError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "authentication_error",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if strings.Contains(errStr, "not_found") || strings.Contains(errStr, "model") {
		return &errors.NotFoundError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "model_not_found",
				Message:  errStr,
				Cause:    err,
			},
		}
	}

	return errors.Wrap(providerName, "unknown", err)
}
