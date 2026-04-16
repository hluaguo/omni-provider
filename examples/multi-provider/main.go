package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	omniprovider "github.com/example/omni-provider"
)

func main() {
	ctx := context.Background()

	// Create multiple providers
	openaiProvider, err := omniprovider.SimpleCreateWithContext(
		ctx,
		omniprovider.ProviderOpenAI,
		os.Getenv("OPENAI_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	anthropicProvider, err := omniprovider.SimpleCreateWithContext(
		ctx,
		omniprovider.ProviderAnthropic,
		os.Getenv("ANTHROPIC_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	messages := []omniprovider.Message{
		{
			Role:    omniprovider.RoleUser,
			Content: "Explain quantum computing in one sentence.",
		},
	}

	// Query both providers concurrently
	var wg sync.WaitGroup
	results := make(map[string]string)
	var mu sync.Mutex

	// OpenAI query
	wg.Add(1)
	go func() {
		defer wg.Done()
		resp, err := openaiProvider.Chat(ctx, messages, &omniprovider.ChatOptions{
			Model: "gpt-4o-mini",
		})
		if err != nil {
			results["OpenAI"] = fmt.Sprintf("Error: %v", err)
			return
		}
		mu.Lock()
		results["OpenAI"] = resp.Message.StringContent()
		mu.Unlock()
	}()

	// Anthropic query
	wg.Add(1)
	go func() {
		defer wg.Done()
		resp, err := anthropicProvider.Chat(ctx, messages, &omniprovider.ChatOptions{
			Model: "claude-3-haiku-20240307",
		})
		if err != nil {
			results["Anthropic"] = fmt.Sprintf("Error: %v", err)
			return
		}
		mu.Lock()
		results["Anthropic"] = resp.Message.StringContent()
		mu.Unlock()
	}()

	wg.Wait()

	// Display results
	fmt.Println("\n=== Results ===")
	for provider, response := range results {
		fmt.Printf("\n%s:\n%s\n", provider, response)
	}
}
