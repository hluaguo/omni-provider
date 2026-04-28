package omniprovider

import (
	"testing"

	"github.com/hluaguo/omni-provider/providers/openai"
)

func TestFactory_RegisterOpenAI(t *testing.T) {
	factory := NewFactory()
	factory.RegisterOpenAI(openai.Config{
		ProviderConfig: ProviderConfig{APIKey: "test-key"},
	})

	provider, err := factory.Create(ProviderOpenAI)
	if err != nil {
		t.Errorf("Create() error = %v", err)
	}
	if provider == nil {
		t.Error("Create() returned nil provider")
	}
}

func TestFactory_Create_Unregistered(t *testing.T) {
	factory := NewFactory()

	_, err := factory.Create(ProviderOpenAI)
	if err == nil {
		t.Error("Create() should return error for unregistered provider")
	}
}

func TestFactory_Create_Unknown(t *testing.T) {
	factory := NewFactory()
	factory.RegisterOpenAI(openai.Config{
		ProviderConfig: ProviderConfig{APIKey: "test-key"},
	})

	_, err := factory.Create(ProviderType("unknown"))
	if err == nil {
		t.Error("Create() should return error for unknown provider type")
	}
}

func TestSimpleCreate(t *testing.T) {
	provider, err := SimpleCreate(ProviderOpenAI, "test-key")
	if err != nil {
		t.Errorf("SimpleCreate() error = %v", err)
	}
	if provider == nil {
		t.Error("SimpleCreate() returned nil provider")
	}
}

func TestSimpleCreate_Unknown(t *testing.T) {
	_, err := SimpleCreate(ProviderType("unknown"), "test-key")
	if err == nil {
		t.Error("SimpleCreate() should return error for unknown provider type")
	}
}
