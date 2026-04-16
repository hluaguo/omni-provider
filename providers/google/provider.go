package google

import (
	"context"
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

	// Build config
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

	// Handle system message
	systemContent := getSystemContent(messages)
	if systemContent != "" {
		config.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{{Text: systemContent}},
		}
	}

	resp, err := p.client.Models.GenerateContent(ctx, model, contents, config)
	if err != nil {
		return nil, mapGoogleError(err)
	}

	// Extract content from response
	content := ""
	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			if part.Text != "" {
				content += part.Text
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
			Role:    types.RoleAssistant,
			Content: content,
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

	// Build config
	config := &genai.GenerateContentConfig{}
	if opts.Temperature != nil {
		temp := float32(*opts.Temperature)
		config.Temperature = &temp
	}
	if opts.MaxTokens != nil {
		config.MaxOutputTokens = int32(*opts.MaxTokens)
	}

	systemContent := getSystemContent(messages)
	if systemContent != "" {
		config.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{{Text: systemContent}},
		}
	}

	ch := make(chan types.StreamChunk)
	go func() {
		defer close(ch)

		for resp, err := range p.client.Models.GenerateContentStream(ctx, model, contents, config) {
			if err != nil {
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

	return &genai.Content{
		Role: role,
		Parts: []*genai.Part{
			{Text: msg.StringContent()},
		},
	}
}

func getSystemContent(messages []types.Message) string {
	for _, msg := range messages {
		if msg.Role == types.RoleSystem {
			return msg.StringContent()
		}
	}
	return ""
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
