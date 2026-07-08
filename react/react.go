package react

import (
	"context"
	"fmt"

	"manyoagent/agent"
	"manyoagent/domain"
	"manyoagent/tool"
	"manyoagent/ui"
)

func StreamRun(ctx context.Context, a *agent.Agent, userMsg string, tools []tool.Tool, events chan<- ui.Event, maxIterations int) (string, error) {
	a.AddMessage(domain.Message{Role: "user", Content: userMsg})
	events <- ui.Event{Type: ui.EventStart, AgentName: a.Name(), Content: userMsg}

	return loop(ctx, a, events, maxIterations,
		func() (domain.Response, error) {
			return a.StreamRun(ctx, a.Messages(), tools, func(chunk string) {
				events <- ui.Event{Type: ui.EventChunk, AgentName: a.Name(), Content: chunk}
			})
		},
	)
}

func loop(ctx context.Context, a *agent.Agent, events chan<- ui.Event, maxIterations int, call func() (domain.Response, error)) (string, error) {
	for turn := range maxIterations {
		if err := CompressMemory(ctx, a); err != nil {
			events <- ui.Event{Type: ui.EventError, AgentName: a.Name(), Content: fmt.Sprintf("compression: %v", err)}
		}

		resp, err := call()
		if err != nil {
			events <- ui.Event{Type: ui.EventError, AgentName: a.Name(), Content: err.Error()}
			return "", fmt.Errorf("llm error: %w", err)
		}

		if !resp.HasToolCalls() {
			a.AddMessage(domain.Message{Role: "assistant", Content: resp.Content})
			events <- ui.Event{Type: ui.EventDone, AgentName: a.Name(), Content: resp.Content, Turn: turn + 1}
			return resp.Content, nil
		}

		a.AddMessage(domain.Message{Role: "assistant", ToolCalls: resp.ToolCalls})

		toolResults := a.ExecuteToolCalls(ctx, resp.ToolCalls,
			func(name, args, callID string) {
				events <- ui.Event{
					Type: ui.EventToolCall, AgentName: a.Name(),
					ToolName: name, Content: args, ToolCallID: callID,
				}
			},
			func(name, result, callID string) {
				events <- ui.Event{
					Type: ui.EventToolResult, AgentName: a.Name(),
					ToolName: name, Content: result, ToolCallID: callID,
				}
			},
		)
		for _, msg := range toolResults {
			a.AddMessage(msg)
		}
	}

	errMsg := fmt.Sprintf("max iterations reached (%d)", maxIterations)
	events <- ui.Event{Type: ui.EventError, AgentName: a.Name(), Content: errMsg}
	return "", fmt.Errorf("%s", errMsg)
}
