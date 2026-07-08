package react

import (
	"context"
	"fmt"
	"strings"

	"manyoagent/agent"
	"manyoagent/domain"
)

const (
	defaultTriggerPct  = 80
	defaultCompressPct = 25
)

// CompressMemory summarizes old conversation history when approaching token limits,
// replacing the oldest messages with a concise summary to free up context space.
func CompressMemory(ctx context.Context, a *agent.Agent) error {
	mem := a.Memory()
	if mem == nil || mem.MaxTokens <= 0 {
		return nil
	}

	threshold := mem.MaxTokens * defaultTriggerPct / 100
	if mem.TotalTokens() < threshold {
		return nil
	}

	msgs := mem.All()
	if len(msgs) <= 2 {
		return nil
	}

	compressCount := max(len(msgs)*defaultCompressPct/100, 2)
	compressCount = min(compressCount, len(msgs)-2)

	var sb strings.Builder
	sb.WriteString("Summarize the following conversation history concisely. ")
	sb.WriteString("Preserve all key facts, file paths, tool results, decisions, and task context. ")
	sb.WriteString("Be brief but complete.\n\nCONVERSATION:\n")

	for i := 1; i <= compressCount && i < len(msgs); i++ {
		msg := msgs[i]
		fmt.Fprintf(&sb, "[%s]: %s\n", msg.Role, msg.Content)
		for _, tc := range msg.ToolCalls {
			fmt.Fprintf(&sb, "  -> tool_call: %s(%s)\n", tc.Name, domain.TruncateRunes(tc.Arguments, 200))
		}
	}

	summaryReq := []domain.Message{
		{Role: "system", Content: "You are a conversation summarizer. Output only the summary, no preamble."},
		{Role: "user", Content: sb.String()},
	}

	resp, err := a.LLM().Chat(ctx, a.ClientCfg(), summaryReq, nil)
	if err != nil {
		return fmt.Errorf("compression LLM call failed: %w", err)
	}

	summaryText := strings.TrimSpace(resp.Content)
	if summaryText == "" {
		return nil
	}

	keep := msgs[0]
	rest := msgs[compressCount+1:]
	mem.Messages = append([]domain.Message{keep, {
		Role:    "assistant",
		Content: fmt.Sprintf("[History Summary]\n%s", summaryText),
	}}, rest...)

	return nil
}
