package main

import (
	"context"
	"fmt"
	"log"
	"os"

	omniprovider "github.com/example/omni-provider"
	"github.com/example/omni-provider/types"
)

// SimpleAgent demonstrates a minimal agent pattern
// It follows: Think → Act → Observe → Answer
type SimpleAgent struct {
	provider types.LLMProvider
}

// NewSimpleAgent creates a new simple agent
func NewSimpleAgent(provider types.LLMProvider) *SimpleAgent {
	return &SimpleAgent{provider: provider}
}

// Ask sends a question and gets an answer
func (a *SimpleAgent) Ask(ctx context.Context, question string) (string, error) {
	messages := []types.Message{
		{
			Role:    types.RoleSystem,
			Content: "You are a helpful assistant. Answer questions concisely.",
		},
		{
			Role:    types.RoleUser,
			Content: question,
		},
	}

	resp, err := a.provider.Chat(ctx, messages, &types.ChatOptions{
		Model:       "gpt-4o",
		Temperature: float32Ptr(0.7),
	})
	if err != nil {
		return "", err
	}

	return resp.Message.StringContent(), nil
}

// AskWithStreaming gets an answer with streaming output
func (a *SimpleAgent) AskWithStreaming(ctx context.Context, question string) error {
	messages := []types.Message{
		{
			Role:    types.RoleSystem,
			Content: "You are a helpful assistant. Answer questions concisely.",
		},
		{
			Role:    types.RoleUser,
			Content: question,
		},
	}

	chunks, err := a.provider.Stream(ctx, messages, &types.ChatOptions{
		Model:       "gpt-4o",
		Temperature: float32Ptr(0.7),
	})
	if err != nil {
		return err
	}

	fmt.Print("🤖 Response: ")
	for chunk := range chunks {
		fmt.Print(chunk.Delta)
	}
	fmt.Println()

	return nil
}

func main() {
	ctx := context.Background()

	// Create provider
	provider, err := omniprovider.SimpleCreateWithContext(
		ctx,
		omniprovider.ProviderOpenAI,
		os.Getenv("OPENAI_API_KEY"),
	)
	if err != nil {
		log.Fatalf("Failed to create provider: %v", err)
	}

	// Create agent
	agent := NewSimpleAgent(provider)

	// Example 1: Simple question
	fmt.Println("=== Example 1: Simple Question ===")
	answer, err := agent.Ask(ctx, "What is the capital of France?")
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("Answer: %s\n\n", answer)
	}

	// Example 2: Streaming response
	fmt.Println("=== Example 2: Streaming Response ===")
	if err := agent.AskWithStreaming(ctx, "Tell me a short joke about programming."); err != nil {
		log.Printf("Error: %v", err)
	}
}

func float32Ptr(f float32) *float32 {
	return &f
}
