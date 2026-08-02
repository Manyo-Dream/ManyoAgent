package agent

// This file implements the Agent-as-Tool pattern: *Agent satisfies the tool.Tool interface,
// enabling agents to be used as sub-agent tools by other agents.
// When invoked as a tool, the sub-agent runs its own internal execution loop.

import (
	"context"
	"fmt"
	"manyoagent/domain"
)

// defaultMaxAgentDepth is the fallback nesting limit used when an agent's
// maxDepth is not configured (<= 0). It bounds A↔B style mutual agent calls
// before they can recurse indefinitely.
const defaultMaxAgentDepth = 3

// agentDepthKey is the context key carrying the current sub-agent nesting
// depth. Depth 0 means the root agent, which does not run through Execute.
type agentDepthKey struct{}

// depthFromContext returns the sub-agent depth stored in ctx, or 0 when the
// context was not annotated (root agent level).
func depthFromContext(ctx context.Context) int {
	if depth, ok := ctx.Value(agentDepthKey{}).(int); ok {
		return depth
	}
	return 0
}

// contextWithDepth returns a child context annotated with the given depth.
// Because context values are immutable, each Execute call passes a new context
// down to its own LLM and tool calls; the depth naturally unwinds on return.
func contextWithDepth(ctx context.Context, depth int) context.Context {
	return context.WithValue(ctx, agentDepthKey{}, depth)
}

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

	// Depth guard: reject the call before any LLM work when this agent is
	// invoked beyond the configured nesting limit. The error bubbles back to
	// the calling agent as a tool result, so the model can finish the task
	// itself instead of recursing further.
	maxDepth := a.maxDepth
	if maxDepth <= 0 {
		maxDepth = defaultMaxAgentDepth
	}
	if depthFromContext(ctx) >= maxDepth {
		return "", fmt.Errorf("agent %q 递归深度超限(最大 %d 层)", a.name, maxDepth)
	}
	ctx = contextWithDepth(ctx, depthFromContext(ctx)+1)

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
