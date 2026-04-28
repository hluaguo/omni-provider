package main

import (
	"context"
	"fmt"
	"log"
	"os"

	omniprovider "github.com/hluaguo/omni-provider"
)

func main() {
	ctx := context.Background()

	// Create Anthropic provider
	provider, err := omniprovider.SimpleCreateWithContext(
		ctx,
		omniprovider.ProviderAnthropic,
		os.Getenv("ANTHROPIC_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Stream a response
	messages := []omniprovider.Message{
		{
			Role:    omniprovider.RoleUser,
			Content: "Write a haiku about programming.",
		},
	}

	chunks, err := provider.Stream(ctx, messages, &omniprovider.ChatOptions{
		Model: "claude-3-haiku-20240307",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("Response: ")
	for chunk := range chunks {
		fmt.Print(chunk.Delta)
	}
	fmt.Println()
}
