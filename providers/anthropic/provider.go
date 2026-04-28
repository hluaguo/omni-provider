package anthropic

import (
	"context"
	"encoding/json"
	"io"
	"strings"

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

	req := newMessageParams(model, anthropicMessages, systemBlocks, opts)

	resp, err := p.client.Messages.New(ctx, req)
	if err != nil {
		return nil, mapAnthropicError(err)
	}

	// Extract content from response
	content := ""
	var toolCalls []types.ToolCall
	for _, block := range resp.Content {
		if block.Type == "text" {
			content += block.Text
		}
		if block.Type == "tool_use" {
			toolCalls = append(toolCalls, types.ToolCall{
				ID:   block.ID,
				Type: "function",
				Function: types.ToolCallFunction{
					Name:      block.Name,
					Arguments: string(block.Input),
				},
			})
		}
	}

	return &types.ChatResponse{
		Message: types.Message{
			Role:      types.RoleAssistant,
			Content:   content,
			ToolCalls: toolCalls,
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

	req := newMessageParams(model, anthropicMessages, systemBlocks, opts)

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
			select {
			case ch <- types.StreamChunk{Err: mapAnthropicError(err)}:
			case <-ctx.Done():
			}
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
	switch msg.Role {
	case types.RoleUser:
		return anthropic.NewUserMessage(toAnthropicContentBlocks(msg)...)
	case types.RoleAssistant:
		return anthropic.NewAssistantMessage(toAnthropicContentBlocks(msg)...)
	case types.RoleTool:
		return anthropic.NewUserMessage(anthropic.NewToolResultBlock(msg.ToolCallID, msg.StringContent(), false))
	default:
		return anthropic.NewUserMessage(toAnthropicContentBlocks(msg)...)
	}
}

func newMessageParams(model string, messages []anthropic.MessageParam, systemBlocks []anthropic.TextBlockParam, opts *types.ChatOptions) anthropic.MessageNewParams {
	req := anthropic.MessageNewParams{
		Model:     model,
		Messages:  messages,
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
	if len(opts.Stop) > 0 {
		req.StopSequences = opts.Stop
	}
	if len(opts.Tools) > 0 {
		req.Tools = toAnthropicTools(opts.Tools)
	}
	if opts.ToolChoice != nil {
		req.ToolChoice = toAnthropicToolChoice(opts.ToolChoice)
	}

	return req
}

func toAnthropicContentBlocks(msg types.Message) []anthropic.ContentBlockParamUnion {
	blocks := contentToAnthropicBlocks(msg.Content)
	for _, call := range msg.ToolCalls {
		var input any = map[string]any{}
		if call.Function.Arguments != "" {
			if err := json.Unmarshal([]byte(call.Function.Arguments), &input); err != nil {
				input = call.Function.Arguments
			}
		}
		blocks = append(blocks, anthropic.NewToolUseBlock(call.ID, input, call.Function.Name))
	}
	if len(blocks) == 0 {
		return []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock("")}
	}
	return blocks
}

func contentToAnthropicBlocks(content interface{}) []anthropic.ContentBlockParamUnion {
	switch c := content.(type) {
	case string:
		return []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(c)}
	case []types.ContentPart:
		blocks := make([]anthropic.ContentBlockParamUnion, 0, len(c))
		for _, part := range c {
			switch p := part.(type) {
			case types.TextContent:
				blocks = append(blocks, anthropic.NewTextBlock(p.Text))
			case types.ImageContent:
				blocks = append(blocks, toAnthropicImageBlock(p))
			}
		}
		return blocks
	default:
		return nil
	}
}

func toAnthropicImageBlock(image types.ImageContent) anthropic.ContentBlockParamUnion {
	if strings.HasPrefix(image.Source, "http://") || strings.HasPrefix(image.Source, "https://") {
		return anthropic.NewImageBlock(anthropic.URLImageSourceParam{URL: image.Source})
	}
	data := image.Source
	if strings.HasPrefix(data, "data:") {
		if comma := strings.Index(data, ","); comma >= 0 {
			data = data[comma+1:]
		}
	}
	return anthropic.NewImageBlockBase64(image.MediaType, data)
}

func toAnthropicTools(tools []types.Tool) []anthropic.ToolUnionParam {
	result := make([]anthropic.ToolUnionParam, len(tools))
	for i, tool := range tools {
		result[i] = anthropic.ToolUnionParamOfTool(toAnthropicInputSchema(tool.Function.Parameters), tool.Function.Name)
		if result[i].OfTool != nil && tool.Function.Description != "" {
			result[i].OfTool.Description = param.NewOpt(tool.Function.Description)
		}
	}
	return result
}

func toAnthropicInputSchema(parameters map[string]interface{}) anthropic.ToolInputSchemaParam {
	schema := anthropic.ToolInputSchemaParam{}
	if props, ok := parameters["properties"]; ok {
		schema.Properties = props
	}
	if required, ok := parameters["required"].([]string); ok {
		schema.Required = required
	} else if required, ok := parameters["required"].([]interface{}); ok {
		schema.Required = make([]string, 0, len(required))
		for _, item := range required {
			if s, ok := item.(string); ok {
				schema.Required = append(schema.Required, s)
			}
		}
	}
	schema.ExtraFields = make(map[string]any)
	for key, value := range parameters {
		if key != "type" && key != "properties" && key != "required" {
			schema.ExtraFields[key] = value
		}
	}
	if len(schema.ExtraFields) == 0 {
		schema.ExtraFields = nil
	}
	return schema
}

func toAnthropicToolChoice(choice interface{}) anthropic.ToolChoiceUnionParam {
	switch c := choice.(type) {
	case string:
		switch c {
		case "auto":
			return anthropic.ToolChoiceUnionParam{OfAuto: &anthropic.ToolChoiceAutoParam{}}
		case "any", "required":
			return anthropic.ToolChoiceUnionParam{OfAny: &anthropic.ToolChoiceAnyParam{}}
		case "none":
			none := anthropic.NewToolChoiceNoneParam()
			return anthropic.ToolChoiceUnionParam{OfNone: &none}
		default:
			return anthropic.ToolChoiceUnionParam{}
		}
	case types.ToolChoice:
		return anthropic.ToolChoiceParamOfTool(c.Function.Name)
	case *types.ToolChoice:
		if c == nil {
			return anthropic.ToolChoiceUnionParam{}
		}
		return anthropic.ToolChoiceParamOfTool(c.Function.Name)
	default:
		return anthropic.ToolChoiceUnionParam{}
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
