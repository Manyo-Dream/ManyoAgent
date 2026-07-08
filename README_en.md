# ManyoAgent

**English** | [中文](README_zh.md)

A lightweight, extensible multi-agent framework built in Go, powered by LLMs with ReAct (Reasoning + Acting) loop support.

## Features

- **Multi-Agent Architecture** — Define multiple specialized agents (coder, planner, etc.) via YAML configuration
- **Agent-as-Tool** — Agents can be composed as tools for other agents, enabling hierarchical task delegation
- **ReAct Loop** — Built-in reasoning and acting loop with streaming and non-streaming modes
- **Pluggable Tool System** — Simple `Tool` interface with built-in tools (shell, file I/O, weather, geolocation)
- **OpenAI-Compatible Client** — Works with any OpenAI-compatible API endpoint
- **YAML-Driven Configuration** — Agents, tools, and prompts are all configurable without code changes
- **Conversation Memory** — Automatic history management with configurable max length

## Project Structure

```
manyoagent/
├── main.go                 # Entry point
├── agent/                  # Core agent type, factory, and agent-as-tool
│   ├── agent.go            # Agent struct with memory, tools, and LLM binding
│   ├── as_tool.go          # Makes Agent satisfy the tool.Tool interface
│   └── factory.go          # Builds agents from YAML configuration
├── client/                 # LLM client abstraction
│   ├── client.go           # LLMClient interface and StreamHandler type
│   └── openai.go           # OpenAI-compatible client implementation
├── config/                 # Configuration loading
│   ├── config.go           # Config structs and YAML loader
│   └── config.yaml         # Runtime configuration (gitignored)
├── content/                # Core data types
│   ├── memory.go           # Conversation memory with history trimming
│   ├── message.go          # Message type (system/user/assistant/tool)
│   ├── response.go         # LLM response (content + tool calls)
│   └── toolcall.go         # Tool call representation
├── prompt/                 # Prompt template management
│   ├── prompt.go           # Prompt loader and template structs
│   └── prompt.yaml         # Base and domain prompt templates
├── react/                  # ReAct loop engine
│   └── react.go            # Streaming and non-streaming ReAct execution
├── tool/                   # Tool interface and built-in tools
│   ├── tool.go             # Tool interface definition
│   ├── shell.go            # Shell command execution
│   ├── read_file.go        # File reading
│   ├── write_file.go       # File writing
│   ├── weather.go          # Weather query (wttr.in)
│   ├── location.go         # IP-based geolocation (ip-api.com)
│   └── toolkit/            # Tool registration and management
│       ├── manager.go      # ToolManager for named tool lookup
│       └── registry.go     # Built-in tool factory registry
└── util/                   # Shared utilities
    ├── location.go         # IP-API response types
    ├── weather.go          # wttr.in response types and formatter
    └── chat/               # OpenAI SDK adapter
        ├── bind.go         # Tool → OpenAI tool definition binding
        └── convert.go      # Message/response conversion between domain and OpenAI types
```

## Quick Start

### Prerequisites

- Go 1.23+
- An OpenAI-compatible API key

### Setup

1. **Clone the repository**

   ```bash
   git clone <repo-url> && cd manyoagent
   ```

2. **Configure the application**

   Create `config/config.yaml`:

   ```yaml
   Client:
     BaseURL: https://api.openai.com/v1
     APIKey: sk-your-api-key-here
     Model: gpt-4o
     Temperature: 0.7
     MaxResponseToken: 4000

   Agents:
     - Name: coder
       Description: "Writes code, reads files, and executes shell commands"
       DomainKey: coder
       Tools: [shell, read_file, write_file]

     - Name: planner
       Description: "Plans complex tasks and delegates to tools or sub-agents"
       DomainKey: planner
       Tools: [get_location, get_weather, coder]
   ```

3. **Configure prompts**

   Create `prompt/prompt.yaml`:

   ```yaml
   base:
     daily: You are a helpful assistant.

   domain:
     planner: You are a planning assistant. Break down complex tasks into steps.
     coder: You are a coding assistant. Use tools to create, modify, or run files.
   ```

4. **Install dependencies and run**

   ```bash
   go mod tidy
   go run main.go
   ```

## Configuration

### Agent Configuration (`config.yaml`)

| Field | Description |
|---|---|
| `Client.BaseURL` | OpenAI-compatible API endpoint |
| `Client.APIKey` | API key for the LLM provider |
| `Client.Model` | Model name (e.g., `gpt-4o`, `deepseek-v4`) |
| `Client.Temperature` | Sampling temperature (0.0–2.0) |
| `Client.MaxResponseToken` | Maximum response tokens |
| `Agents[].Name` | Unique agent identifier |
| `Agents[].Description` | Human-readable description |
| `Agents[].DomainKey` | Key to look up domain prompt in `prompt.yaml` |
| `Agents[].Tools` | List of tool names (built-in tools or other agent names) |

### Built-in Tools

| Tool | Description |
|---|---|
| `shell` | Execute shell commands and return output |
| `read_file` | Read file contents by path |
| `write_file` | Write content to a file |
| `get_weather` | Query weather for a city via wttr.in |
| `get_location` | Get device location via IP geolocation |

### Custom Tools

Implement the `tool.Tool` interface:

```go
type Tool interface {
    Name() string
    Description() string
    Parameters() map[string]any
    Execute(ctx context.Context, args string) (string, error)
}
```

Then register it in `tool/toolkit/registry.go`:

```go
var toolRegistry = map[string]func() tool.Tool{
    // ...existing tools
    "my_tool": func() tool.Tool { return &MyTool{} },
}
```

## Architecture

```mermaid
graph TD
    Main[main.go] --> Config[config/]
    Main --> Prompt[prompt/]
    Main --> Client[client/]
    Main --> Factory[agent/Factory]
    Factory --> Agent[agent/Agent]
    Agent --> Memory[content/Memory]
    Agent --> ToolManager[toolkit/ToolManager]
    Agent --> LLMClient[client/LLMClient]
    ToolManager --> Tools[tool/Tool implementations]
    ToolManager --> SubAgents[Agent-as-Tool]
    Main --> React[react/ReAct Loop]
    React --> Agent
```

### Key Design Patterns

- **Factory Pattern** — `AgentFactory` builds agents from YAML config, wiring tools and sub-agents automatically
- **Agent-as-Tool** — Any agent can be used as a tool by another agent, enabling hierarchical composition
- **ReAct Loop** — The `react` package drives the Think → Act → Observe cycle with configurable max iterations
- **Streaming Support** — Both the LLM client and ReAct loop support real-time streaming via callback handlers

## License

This project is licensed under the [MIT License](LICENSE).
