package omniprovider

import (
	"context"
	"fmt"

	"github.com/example/omni-provider/providers/anthropic"
	"github.com/example/omni-provider/providers/google"
	"github.com/example/omni-provider/providers/openai"
	"github.com/example/omni-provider/types"
)

// ProviderType represents supported provider types
type ProviderType string

const (
	ProviderOpenAI    ProviderType = "openai"
	ProviderAnthropic ProviderType = "anthropic"
	ProviderGoogle    ProviderType = "google"
)

// Factory creates LLM providers
type Factory struct {
	configs map[ProviderType]interface{}
}

// NewFactory creates a new provider factory
func NewFactory() *Factory {
	return &Factory{
		configs: make(map[ProviderType]interface{}),
	}
}

// RegisterOpenAI registers OpenAI configuration
func (f *Factory) RegisterOpenAI(cfg openai.Config) {
	f.configs[ProviderOpenAI] = cfg
}

// RegisterAnthropic registers Anthropic configuration
func (f *Factory) RegisterAnthropic(cfg anthropic.Config) {
	f.configs[ProviderAnthropic] = cfg
}

// RegisterGoogle registers Google configuration
func (f *Factory) RegisterGoogle(cfg google.Config) {
	f.configs[ProviderGoogle] = cfg
}

// Create creates a provider by type
func (f *Factory) Create(providerType ProviderType) (types.LLMProvider, error) {
	cfg, ok := f.configs[providerType]
	if !ok {
		return nil, fmt.Errorf("provider %s not registered", providerType)
	}

	switch providerType {
	case ProviderOpenAI:
		return openai.New(cfg.(openai.Config)), nil
	case ProviderAnthropic:
		return anthropic.New(cfg.(anthropic.Config)), nil
	case ProviderGoogle:
		// Google provider requires context for initialization
		return nil, fmt.Errorf("google provider requires context, use CreateWithContext instead")
	default:
		return nil, fmt.Errorf("unknown provider type: %s", providerType)
	}
}

// CreateWithContext creates a provider by type with context (required for Google)
func (f *Factory) CreateWithContext(ctx context.Context, providerType ProviderType) (types.LLMProvider, error) {
	cfg, ok := f.configs[providerType]
	if !ok {
		return nil, fmt.Errorf("provider %s not registered", providerType)
	}

	switch providerType {
	case ProviderOpenAI:
		return openai.New(cfg.(openai.Config)), nil
	case ProviderAnthropic:
		return anthropic.New(cfg.(anthropic.Config)), nil
	case ProviderGoogle:
		return google.New(ctx, cfg.(google.Config))
	default:
		return nil, fmt.Errorf("unknown provider type: %s", providerType)
	}
}

// SimpleCreate creates a provider with direct configuration (no registration needed)
func SimpleCreate(providerType ProviderType, apiKey string) (types.LLMProvider, error) {
	return SimpleCreateWithContext(context.Background(), providerType, apiKey)
}

// SimpleCreateWithContext creates a provider with direct configuration and context
func SimpleCreateWithContext(ctx context.Context, providerType ProviderType, apiKey string) (types.LLMProvider, error) {
	switch providerType {
	case ProviderOpenAI:
		return openai.New(openai.Config{
			ProviderConfig: types.ProviderConfig{APIKey: apiKey},
		}), nil
	case ProviderAnthropic:
		return anthropic.New(anthropic.Config{
			ProviderConfig: types.ProviderConfig{APIKey: apiKey},
		}), nil
	case ProviderGoogle:
		return google.New(ctx, google.Config{
			ProviderConfig: types.ProviderConfig{APIKey: apiKey},
		})
	default:
		return nil, fmt.Errorf("unknown provider type: %s", providerType)
	}
}
