# ReAct Agent Example

This example demonstrates how to build a **ReAct (Reasoning + Acting) Agent** using the omni-provider library.

## What is ReAct?

ReAct is a paradigm for building LLM agents that interleaves:
- **Reasoning**: The LLM thinks about what to do next
- **Acting**: The LLM takes actions by calling tools
- **Observing**: The LLM observes the results and reasons again

This loop continues until the task is complete.

## Architecture

```
User Task → Agent → LLM (Reasoning)
                 ↓
           Tool Call (Action)
                 ↓
           Tool Execution
                 ↓
           Observation (Result)
                 ↓
           LLM (Reasoning) → ...
                 ↓
           Final Answer
```

## Example Output

```
============================================================
📋 Task 1: What is 25 multiplied by 4, then add 10?
============================================================

🔄 Step 1:
🤖 Assistant: I need to calculate 25 * 4 first.
Thought: I'll use the calculator tool to multiply 25 by 4.
Action: {"tool": "calculator", "arguments": {"operation": "multiply", "a": 25, "b": 4}}

🔧 Tool Call: calculator(map[operation:multiply a:25 b:4])
📊 Result: 100

🔄 Step 2:
🤖 Assistant: Now I need to add 10 to the result.
Thought: I'll add 10 to 100.
Action: {"tool": "calculator", "arguments": {"operation": "add", "a": 100, "b": 10}}

🔧 Tool Call: calculator(map[operation:add a:100 b:10])
📊 Result: 110

🔄 Step 3:
🤖 Assistant: Final Answer: 110

✅ Final Answer: 110
```

## Key Features

1. **Tool Use**: The agent can use multiple tools (calculator, weather, search)
2. **Multi-step Reasoning**: Complex tasks broken down into steps
3. **Error Handling**: Graceful handling of tool errors
4. **Configurable**: Max steps, model selection, temperature
5. **Provider Agnostic**: Works with OpenAI, Anthropic, or Google

## Tools Included

- **calculator**: Basic math operations (add, subtract, multiply, divide)
- **get_weather**: Mock weather lookup
- **search**: Mock information search

## Running the Example

```bash
# Set your API key
export OPENAI_API_KEY="sk-..."

# Run the example
go run main.go
```

## Customizing

### Add Your Own Tool

```go
agent.AddTool(Tool{
    Name:        "my_tool",
    Description: "Does something useful",
    Execute: func(args map[string]interface{}) (string, error) {
        // Your logic here
        return "result", nil
    },
})
```

### Change the Provider

```go
// Use Anthropic instead
provider, err := omniprovider.SimpleCreateWithContext(
    ctx,
    omniprovider.ProviderAnthropic,
    os.Getenv("ANTHROPIC_API_KEY"),
)
```

### Adjust Parameters

```go
agent := NewReActAgent(provider, 10) // Max 10 steps
```

## How It Works

1. **System Prompt**: The agent is instructed to follow the ReAct pattern
2. **History**: Conversation history is maintained for context
3. **Tool Detection**: The agent's response is parsed for tool calls (JSON format)
4. **Execution**: Tools are executed and results fed back to the LLM
5. **Completion**: When the agent outputs "Final Answer:", the task is done

## Production Considerations

- Add proper error recovery and retry logic
- Implement rate limiting for tool calls
- Add structured logging
- Consider using structured output (JSON mode) for reliable tool calls
- Add authentication/authorization for tool execution
- Implement memory/persistence for long-running agents
