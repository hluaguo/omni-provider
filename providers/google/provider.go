package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/example/omni-provider/errors"
	"github.com/example/omni-provider/types"
	"google.golang.org/genai"
)

const providerName = "google"

// Provider implements the LLMProvider interface for Google Gemini
type Provider struct {
	client *genai.Client
	config Config
}

// Config represents Google-specific configuration
type Config struct {
	types.ProviderConfig
	ProjectID string // Optional for API key auth
	Location  string // Optional for Vertex AI
}

// New creates a new Google Gemini provider
func New(ctx context.Context, cfg Config) (*Provider, error) {
	clientConfig := &genai.ClientConfig{
		APIKey: cfg.APIKey,
	}
	if cfg.ProjectID != "" {
		clientConfig.Project = cfg.ProjectID
	}
	if cfg.Location != "" {
		clientConfig.Location = cfg.Location
	}

	client, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		return nil, errors.Wrap(providerName, "client_creation_failed", err)
	}

	return &Provider{
		client: client,
		config: cfg,
	}, nil
}

// Chat implements the LLMProvider interface
func (p *Provider) Chat(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (*types.ChatResponse, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	// Convert messages to Google format
	contents := make([]*genai.Content, 0, len(messages))
	for _, msg := range messages {
		if msg.Role != types.RoleSystem { // System handled via system instruction
			contents = append(contents, toGoogleContent(msg))
		}
	}

	config := newGenerateContentConfig(messages, opts)

	resp, err := p.client.Models.GenerateContent(ctx, model, contents, config)
	if err != nil {
		return nil, mapGoogleError(err)
	}

	// Extract content from response
	content := ""
	var toolCalls []types.ToolCall
	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			if part.Text != "" {
				content += part.Text
			}
			if part.FunctionCall != nil {
				args, _ := json.Marshal(part.FunctionCall.Args)
				toolCalls = append(toolCalls, types.ToolCall{
					ID:   part.FunctionCall.ID,
					Type: "function",
					Function: types.ToolCallFunction{
						Name:      part.FunctionCall.Name,
						Arguments: string(args),
					},
				})
			}
		}
	}

	// Extract usage
	usage := types.Usage{}
	if resp.UsageMetadata != nil {
		usage.PromptTokens = int(resp.UsageMetadata.PromptTokenCount)
		usage.CompletionTokens = int(resp.UsageMetadata.CandidatesTokenCount)
		usage.TotalTokens = int(resp.UsageMetadata.TotalTokenCount)
	}

	return &types.ChatResponse{
		Message: types.Message{
			Role:      types.RoleAssistant,
			Content:   content,
			ToolCalls: toolCalls,
		},
		Usage: usage,
		Raw:   resp,
	}, nil
}

// Stream implements the LLMProvider interface
func (p *Provider) Stream(ctx context.Context, messages []types.Message, opts *types.ChatOptions) (<-chan types.StreamChunk, error) {
	if opts == nil {
		opts = &types.ChatOptions{}
	}

	model, err := getModel(opts)
	if err != nil {
		return nil, err
	}

	// Convert messages to Google format
	contents := make([]*genai.Content, 0, len(messages))
	for _, msg := range messages {
		if msg.Role != types.RoleSystem {
			contents = append(contents, toGoogleContent(msg))
		}
	}

	config := newGenerateContentConfig(messages, opts)

	ch := make(chan types.StreamChunk)
	go func() {
		defer close(ch)

		for resp, err := range p.client.Models.GenerateContentStream(ctx, model, contents, config) {
			if err != nil {
				select {
				case ch <- types.StreamChunk{Err: mapGoogleError(err)}:
				case <-ctx.Done():
				}
				return
			}

			// Extract text from response
			text := ""
			if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
				for _, part := range resp.Candidates[0].Content.Parts {
					if part.Text != "" {
						text += part.Text
					}
				}
			}

			if text != "" {
				chunk := types.StreamChunk{
					Delta: text,
					Raw:   resp,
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

// AsOpenAI returns nil (not an OpenAI client)
func (p *Provider) AsOpenAI() (interface{}, bool) {
	return nil, false
}

// AsAnthropic returns nil (not an Anthropic client)
func (p *Provider) AsAnthropic() (interface{}, bool) {
	return nil, false
}

// AsGoogle returns the native Google client
func (p *Provider) AsGoogle() (interface{}, bool) {
	return p.client, true
}

// Helper functions

func toGoogleContent(msg types.Message) *genai.Content {
	role := string(msg.Role)
	// Google uses "user" and "model" roles
	if msg.Role == types.RoleAssistant {
		role = "model"
	}
	if msg.Role == types.RoleTool {
		role = "user"
	}

	return &genai.Content{
		Role:  role,
		Parts: toGoogleParts(msg),
	}
}

func getSystemContent(messages []types.Message) string {
	var b strings.Builder
	for _, msg := range messages {
		if msg.Role == types.RoleSystem {
			if b.Len() > 0 {
				b.WriteString("\n")
			}
			b.WriteString(msg.StringContent())
		}
	}
	return b.String()
}

func newGenerateContentConfig(messages []types.Message, opts *types.ChatOptions) *genai.GenerateContentConfig {
	config := &genai.GenerateContentConfig{}
	if opts.Temperature != nil {
		temp := float32(*opts.Temperature)
		config.Temperature = &temp
	}
	if opts.MaxTokens != nil {
		config.MaxOutputTokens = int32(*opts.MaxTokens)
	}
	if opts.TopP != nil {
		topP := float32(*opts.TopP)
		config.TopP = &topP
	}
	if len(opts.Stop) > 0 {
		config.StopSequences = opts.Stop
	}
	if len(opts.Tools) > 0 {
		config.Tools = toGoogleTools(opts.Tools)
	}
	if opts.ToolChoice != nil {
		config.ToolConfig = toGoogleToolConfig(opts.ToolChoice)
	}

	systemContent := getSystemContent(messages)
	if systemContent != "" {
		config.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{genai.NewPartFromText(systemContent)},
		}
	}

	return config
}

func toGoogleParts(msg types.Message) []*genai.Part {
	if msg.Role == types.RoleTool {
		return []*genai.Part{toGoogleFunctionResponsePart(msg)}
	}

	parts := contentToGoogleParts(msg.Content)
	for _, call := range msg.ToolCalls {
		args := map[string]any{}
		if call.Function.Arguments != "" {
			_ = json.Unmarshal([]byte(call.Function.Arguments), &args)
		}
		part := genai.NewPartFromFunctionCall(call.Function.Name, args)
		if part.FunctionCall != nil {
			part.FunctionCall.ID = call.ID
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return []*genai.Part{genai.NewPartFromText("")}
	}
	return parts
}

func contentToGoogleParts(content interface{}) []*genai.Part {
	switch c := content.(type) {
	case string:
		return []*genai.Part{genai.NewPartFromText(c)}
	case []types.ContentPart:
		parts := make([]*genai.Part, 0, len(c))
		for _, part := range c {
			switch p := part.(type) {
			case types.TextContent:
				parts = append(parts, genai.NewPartFromText(p.Text))
			case types.ImageContent:
				parts = append(parts, toGoogleImagePart(p))
			}
		}
		return parts
	default:
		return nil
	}
}

func toGoogleImagePart(image types.ImageContent) *genai.Part {
	if strings.HasPrefix(image.Source, "http://") || strings.HasPrefix(image.Source, "https://") {
		return genai.NewPartFromURI(image.Source, image.MediaType)
	}
	data := image.Source
	if strings.HasPrefix(data, "data:") {
		if comma := strings.Index(data, ","); comma >= 0 {
			data = data[comma+1:]
		}
	}
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		decoded = []byte(data)
	}
	return genai.NewPartFromBytes(decoded, image.MediaType)
}

func toGoogleFunctionResponsePart(msg types.Message) *genai.Part {
	response := map[string]any{"output": msg.StringContent()}
	var parsed any
	if err := json.Unmarshal([]byte(msg.StringContent()), &parsed); err == nil {
		if object, ok := parsed.(map[string]any); ok {
			response = object
		}
	}
	part := genai.NewPartFromFunctionResponse(msg.ToolCallID, response)
	if part.FunctionResponse != nil {
		part.FunctionResponse.ID = msg.ToolCallID
	}
	return part
}

func toGoogleTools(tools []types.Tool) []*genai.Tool {
	declarations := make([]*genai.FunctionDeclaration, 0, len(tools))
	for _, tool := range tools {
		declarations = append(declarations, &genai.FunctionDeclaration{
			Name:                 tool.Function.Name,
			Description:          tool.Function.Description,
			ParametersJsonSchema: tool.Function.Parameters,
		})
	}
	return []*genai.Tool{{FunctionDeclarations: declarations}}
}

func toGoogleToolConfig(choice interface{}) *genai.ToolConfig {
	cfg := &genai.ToolConfig{FunctionCallingConfig: &genai.FunctionCallingConfig{}}
	switch c := choice.(type) {
	case string:
		switch c {
		case "auto":
			cfg.FunctionCallingConfig.Mode = genai.FunctionCallingConfigModeAuto
		case "none":
			cfg.FunctionCallingConfig.Mode = genai.FunctionCallingConfigModeNone
		case "any", "required":
			cfg.FunctionCallingConfig.Mode = genai.FunctionCallingConfigModeAny
		default:
			return nil
		}
	case types.ToolChoice:
		cfg.FunctionCallingConfig.Mode = genai.FunctionCallingConfigModeAny
		cfg.FunctionCallingConfig.AllowedFunctionNames = []string{c.Function.Name}
	case *types.ToolChoice:
		if c == nil {
			return nil
		}
		cfg.FunctionCallingConfig.Mode = genai.FunctionCallingConfigModeAny
		cfg.FunctionCallingConfig.AllowedFunctionNames = []string{c.Function.Name}
	default:
		return nil
	}
	return cfg
}

func getModel(opts *types.ChatOptions) (string, error) {
	if opts != nil && opts.Model != "" {
		return opts.Model, nil
	}
	return "", errors.New(providerName, "missing_model", "model is required")
}

func mapGoogleError(err error) error {
	if err == nil {
		return nil
	}

	errStr := err.Error()

	// Check for specific error patterns
	if strings.Contains(errStr, "rate limit") || strings.Contains(errStr, "quota") {
		return &errors.RateLimitError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "rate_limit_exceeded",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if strings.Contains(errStr, "permission") || strings.Contains(errStr, "authentication") {
		return &errors.AuthenticationError{
			ProviderError: errors.ProviderError{
				Provider: providerName,
				Code:     "authentication_error",
				Message:  errStr,
				Cause:    err,
			},
		}
	}
	if strings.Contains(errStr, "not found") {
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
