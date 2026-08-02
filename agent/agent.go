// Package agent implements LLM-powered agents with memory, tools, and multi-agent composition.
package agent

import (
	"context"
	"fmt"

	"manyoagent/client"
	"manyoagent/config"
	"manyoagent/domain"
	"manyoagent/prompt"
	"manyoagent/tool"
	"manyoagent/tool/manager"
)

// Agent represents an LLM-powered agent with memory, tools, and prompt configuration.
type Agent struct {
	name        string
	description string
	clientCfg   *config.ClientConfig
	llm         client.LLMClient
	tools       *manager.ToolManager
	memory      *domain.Memory
	prompts     *prompt.Prompts
	maxSubTurns int
	maxDepth    int
}

func New(name, description string,
	cfg *config.ClientConfig,
	llm client.LLMClient,
	prompts *prompt.Prompts,
) *Agent {
	return &Agent{
		name:        name,
		description: description,
		clientCfg:   cfg,
		llm:         llm,
		prompts:     prompts,
	}
}

func (a *Agent) BindTools(tm *manager.ToolManager) {
	a.tools = tm
}

func (a *Agent) InitMemory(basekey, domainkey string) {
	a.memory = &domain.Memory{
		Messages:   make([]domain.Message, 0),
		MaxHistory: 100,
		MaxTokens:  1000000,
	}

	text := a.prompts.Base[basekey] + a.prompts.Domain[domainkey]

	a.memory.Add(domain.Message{
		Role:    "system",
		Content: text,
	})
}

func (a *Agent) Run(ctx context.Context, messages []domain.Message, tools []tool.Tool) (domain.Response, error) {
	return a.llm.Chat(ctx, a.clientCfg, messages, tools)
}

func (a *Agent) StreamRun(ctx context.Context, messages []domain.Message, tools []tool.Tool, handler client.StreamHandler) (domain.Response, error) {
	return a.llm.StreamChat(ctx, a.clientCfg, messages, tools, handler)
}

func (a *Agent) AddMessage(msg domain.Message) {
	a.memory.Add(msg)
}

func (a *Agent) Messages() []domain.Message {
	return a.memory.All()
}

func (a *Agent) ExecuteTool(ctx context.Context, name string, args string) (string, error) {
	if a.tools == nil {
		return "", fmt.Errorf("未绑定工具管理器")
	}
	t, ok := a.tools.Get(name)
	if !ok {
		return "", fmt.Errorf("工具 %s 未注册", name)
	}
	return t.Execute(ctx, args)
}

func (a *Agent) Tools() []tool.Tool {
	if a.tools == nil {
		return nil
	}
	return a.tools.All()
}

func (a *Agent) AddTool(t tool.Tool) {
	if a.tools == nil {
		a.tools = manager.NewToolManager()
	}
	a.tools.Register(t)
}

func (a *Agent) SetMaxSubAgentTurns(n int) {
	a.maxSubTurns = n
}

// SetMaxAgentDepth sets the maximum number of sub-agent nesting layers.
// A value <= 0 keeps the default (see defaultMaxAgentDepth in as_tool.go).
func (a *Agent) SetMaxAgentDepth(n int) {
	a.maxDepth = n
}

func (a *Agent) LLM() client.LLMClient {
	return a.llm
}

func (a *Agent) Memory() *domain.Memory {
	return a.memory
}

func (a *Agent) SetMemoryMaxTokens(n int) {
	if a.memory != nil {
		a.memory.MaxTokens = n
	}
}

func (a *Agent) ExecuteToolCalls(ctx context.Context, toolCalls []domain.ToolCall,
	beforeFn func(name, args, callID string), afterFn func(name, result, callID string),
) []domain.Message {
	results := make([]domain.Message, 0, len(toolCalls))
	for _, tc := range toolCalls {
		if beforeFn != nil {
			beforeFn(tc.Name, tc.Arguments, tc.ID)
		}

		result, execErr := a.ExecuteTool(ctx, tc.Name, tc.Arguments)
		if execErr != nil {
			result = fmt.Sprintf("tool error: %v", execErr)
		}

		if afterFn != nil {
			afterFn(tc.Name, result, tc.ID)
		}

		results = append(results, domain.Message{Role: "tool", Content: result, ToolCallID: tc.ID})
	}
	return results
}

func (a *Agent) ClientCfg() *config.ClientConfig {
	return a.clientCfg
}
