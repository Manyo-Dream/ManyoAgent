package agent

// This file implements the Agent-as-Tool pattern: *Agent satisfies the tool.Tool interface,
// enabling agents to be used as sub-agent tools by other agents.
// When invoked as a tool, the sub-agent runs its own internal execution loop.

import (
	"context"
	"fmt"
	"manyoagent/domain"
)

func (a *Agent) Name() string {
	return a.name
}

func (a *Agent) Description() string {
	return a.description
}

func (a *Agent) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "需要解决的问题或描述",
			},
		},
		"required": []string{"query"},
	}
}

func (a *Agent) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Query string `json:"query"`
	}](args)
	if err != nil {
		return "", err
	}

	messages := append(a.memory.All(), domain.Message{
		Role:    "user",
		Content: params.Query,
	})

	maxTurns := a.maxSubTurns
	if maxTurns <= 0 {
		maxTurns = 5
	}
	for range maxTurns {
		resp, err := a.llm.Chat(ctx, a.clientCfg, messages, a.Tools())
		if err != nil {
			return "", fmt.Errorf("sub-agent LLM call: %w", err)
		}

		if !resp.HasToolCalls() {
			return resp.Content, nil
		}

		messages = append(messages, domain.Message{Role: "assistant", ToolCalls: resp.ToolCalls})

		toolResults := a.ExecuteToolCalls(ctx, resp.ToolCalls, nil, nil)
		messages = append(messages, toolResults...)
	}

	return "", fmt.Errorf("sub-agent max turns exceeded")
}
