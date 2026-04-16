package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	omniprovider "github.com/example/omni-provider"
	"github.com/example/omni-provider/types"
)

// ReActAgent implements a Reasoning + Acting agent pattern
// It alternates between:
// 1. Reasoning about what to do
// 2. Acting by calling tools
// 3. Observing the results
// 4. Repeating until the task is complete
type ReActAgent struct {
	provider types.LLMProvider
	tools    []Tool
	history  []types.Message
	maxSteps int
}

// Tool represents a tool the agent can use
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]interface{}
	Execute     func(args map[string]interface{}) (string, error)
}

// NewReActAgent creates a new ReAct agent
func NewReActAgent(provider types.LLMProvider, maxSteps int) *ReActAgent {
	return &ReActAgent{
		provider: provider,
		history:  make([]types.Message, 0),
		maxSteps: maxSteps,
	}
}

// AddTool adds a tool to the agent
func (a *ReActAgent) AddTool(tool Tool) {
	a.tools = append(a.tools, tool)
}

// Run executes the agent on a task
func (a *ReActAgent) Run(ctx context.Context, task string) (string, error) {
	// System prompt that instructs the agent to use ReAct pattern
	systemPrompt := `You are a helpful assistant that can use tools to complete tasks.
Follow the ReAct pattern:
1. Thought: Think about what you need to do
2. Action: If you need to use a tool, output a JSON with "tool" and "arguments"
3. Observation: You'll receive the tool result
4. Repeat until you have the answer
5. Final Answer: When done, output "Final Answer: <your answer>"

Available tools:`

	// Add tool descriptions
	for _, tool := range a.tools {
		systemPrompt += fmt.Sprintf("\n- %s: %s", tool.Name, tool.Description)
	}

	// Initialize conversation
	a.history = []types.Message{
		{Role: types.RoleSystem, Content: systemPrompt},
		{Role: types.RoleUser, Content: fmt.Sprintf("Task: %s", task)},
	}

	// Run the agent loop
	for step := 0; step < a.maxSteps; step++ {
		fmt.Printf("\n🔄 Step %d:\n", step+1)

		// Get completion from LLM
		resp, err := a.provider.Chat(ctx, a.history, &types.ChatOptions{
			Model:       "gpt-4o",
			Temperature: float32Ptr(0.7),
		})
		if err != nil {
			return "", fmt.Errorf("chat error: %w", err)
		}

		assistantContent := resp.Message.StringContent()
		fmt.Printf("🤖 Assistant: %s\n", assistantContent)

		// Add assistant response to history
		a.history = append(a.history, types.Message{
			Role:    types.RoleAssistant,
			Content: assistantContent,
		})

		// Check for final answer
		if strings.Contains(assistantContent, "Final Answer:") {
			// Extract final answer
			parts := strings.SplitN(assistantContent, "Final Answer:", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
			return assistantContent, nil
		}

		// Check for tool call
		toolCall, found := extractToolCall(assistantContent)
		if found {
			fmt.Printf("🔧 Tool Call: %s(%v)\n", toolCall.Tool, toolCall.Arguments)

			// Execute the tool
			result, err := a.executeTool(toolCall.Tool, toolCall.Arguments)
			if err != nil {
				result = fmt.Sprintf("Error: %v", err)
			}

			fmt.Printf("📊 Result: %s\n", result)

			// Add observation to history
			a.history = append(a.history, types.Message{
				Role:    types.RoleUser,
				Content: fmt.Sprintf("Observation: %s", result),
			})
		} else {
			// If no tool call and no final answer, continue the conversation
			a.history = append(a.history, types.Message{
				Role:    types.RoleUser,
				Content: "Continue with your next thought or action.",
			})
		}
	}

	return "", fmt.Errorf("max steps (%d) reached without final answer", a.maxSteps)
}

// ToolCall represents a parsed tool call
type ToolCall struct {
	Tool      string                 `json:"tool"`
	Arguments map[string]interface{} `json:"arguments"`
}

// extractToolCall attempts to extract a tool call from the assistant's response
func extractToolCall(content string) (*ToolCall, bool) {
	// Look for JSON in the response
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")

	if start == -1 || end == -1 || start >= end {
		return nil, false
	}

	jsonStr := content[start : end+1]

	var call ToolCall
	if err := json.Unmarshal([]byte(jsonStr), &call); err != nil {
		return nil, false
	}

	// Validate it has required fields
	if call.Tool == "" {
		return nil, false
	}

	return &call, true
}

// executeTool executes a tool by name
func (a *ReActAgent) executeTool(name string, args map[string]interface{}) (string, error) {
	for _, tool := range a.tools {
		if tool.Name == name {
			return tool.Execute(args)
		}
	}
	return "", fmt.Errorf("unknown tool: %s", name)
}

// ============================================
// Example Tools
// ============================================

// createCalculatorTool creates a calculator tool
func createCalculatorTool() Tool {
	return Tool{
		Name: "calculator",
		Description: "Perform basic math operations. Arguments: {\"operation\": " +
			"\"add|subtract|multiply|divide\", \"a\": number, \"b\": number}",
		Execute: func(args map[string]interface{}) (string, error) {
			op, _ := args["operation"].(string)
			a, aOk := args["a"].(float64)
			b, bOk := args["b"].(float64)

			if !aOk || !bOk {
				return "", fmt.Errorf("arguments 'a' and 'b' must be numbers")
			}

			switch op {
			case "add":
				return fmt.Sprintf("%.2f", a+b), nil
			case "subtract":
				return fmt.Sprintf("%.2f", a-b), nil
			case "multiply":
				return fmt.Sprintf("%.2f", a*b), nil
			case "divide":
				if b == 0 {
					return "", fmt.Errorf("cannot divide by zero")
				}
				return fmt.Sprintf("%.2f", a/b), nil
			default:
				return "", fmt.Errorf("unknown operation: %s", op)
			}
		},
	}
}

// createWeatherTool creates a mock weather tool
func createWeatherTool() Tool {
	return Tool{
		Name:        "get_weather",
		Description: "Get weather for a location. Arguments: {\"location\": string}",
		Execute: func(args map[string]interface{}) (string, error) {
			location, _ := args["location"].(string)
			if location == "" {
				return "", fmt.Errorf("location is required")
			}

			// Mock weather data
			weatherData := map[string]string{
				"new york":    "Sunny, 72°F",
				"london":      "Rainy, 58°F",
				"tokyo":       "Cloudy, 65°F",
				"sydney":      "Clear, 80°F",
				"paris":       "Partly cloudy, 60°F",
				"los angeles": "Sunny, 75°F",
			}

			weather, ok := weatherData[strings.ToLower(location)]
			if !ok {
				return fmt.Sprintf("Weather data not available for %s", location), nil
			}

			return weather, nil
		},
	}
}

// createSearchTool creates a mock search tool
func createSearchTool() Tool {
	return Tool{
		Name:        "search",
		Description: "Search for information. Arguments: {\"query\": string}",
		Execute: func(args map[string]interface{}) (string, error) {
			query, _ := args["query"].(string)
			if query == "" {
				return "", fmt.Errorf("query is required")
			}

			// Mock search results
			return fmt.Sprintf("Search results for '%s': Found relevant information. "+
				"The capital of France is Paris. Paris has a population of approximately 2.2 million "+
				"in the city proper and 12 million in the metropolitan area.", query), nil
		},
	}
}

// ============================================
// Main
// ============================================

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
	agent := NewReActAgent(provider, 10)

	// Add tools
	agent.AddTool(createCalculatorTool())
	agent.AddTool(createWeatherTool())
	agent.AddTool(createSearchTool())

	// Example tasks
	tasks := []string{
		"What is 25 multiplied by 4, then add 10?",
		"What's the weather in Tokyo and Paris? Compare them.",
		"If the temperature in London is 58°F and in Sydney is 80°F, what's the difference?",
		"Search for information about Paris, then calculate what would be 15% of its metropolitan population (12 million).",
	}

	// Run tasks
	for i, task := range tasks {
		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Printf("📋 Task %d: %s\n", i+1, task)
		fmt.Printf("%s\n", strings.Repeat("=", 60))

		result, err := agent.Run(ctx, task)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("\n✅ Final Answer: %s\n", result)
	}
}

func float32Ptr(f float32) *float32 {
	return &f
}
