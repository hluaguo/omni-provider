package main

import (
	"context"
	"fmt"
	"log"
	"os"

	omniprovider "github.com/example/omni-provider"
)

func main() {
	ctx := context.Background()

	// Create OpenAI provider
	provider, err := omniprovider.SimpleCreateWithContext(
		ctx,
		omniprovider.ProviderOpenAI,
		os.Getenv("OPENAI_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Send a simple message
	resp, err := provider.Chat(ctx, []omniprovider.Message{
		{
			Role:    omniprovider.RoleSystem,
			Content: "You are a helpful assistant.",
		},
		{
			Role:    omniprovider.RoleUser,
			Content: "What is the capital of France?",
		},
	}, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Response: %s\n", resp.Message.StringContent())
	fmt.Printf("Tokens used: %d (prompt) + %d (completion) = %d total\n",
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
	)
}
