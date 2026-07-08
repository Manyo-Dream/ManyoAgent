package ui

import (
	"fmt"
	"strings"
)

type Consumer interface {
	OnEvent(e Event)
}

type CLIConsumer struct {
	thinking bool
}

func (c *CLIConsumer) OnEvent(e Event) {
	switch e.Type {
	case EventStart:
		c.thinking = false

	case EventChunk:
		if !c.thinking {
			c.thinking = true
			fmt.Print(AgentTag)
		}
		fmt.Print(e.Content)

	case EventToolCall:
		c.thinking = false
		args := compactJSON(e.Content)
		fmt.Printf("\n%s%s", ToolPrefix, e.ToolName)
		if args != "" {
			fmt.Printf("  %s", args)
		}

	case EventToolResult:
		c.thinking = false
		lines := strings.Split(strings.TrimSpace(e.Content), "\n")
		if len(lines) == 0 {
			return
		}
		fmt.Printf("%s%s", ToolResultPrefix, lines[0])
		for _, line := range lines[1:] {
			fmt.Printf("%s%s", ToolResultIndent, line)
		}
		fmt.Println()

	case EventDone:
		c.thinking = false

	case EventError:
		c.thinking = false
		fmt.Printf("%s%s\n", ErrorTag, e.Content)
	}
}

func compactJSON(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "{}" {
		return ""
	}
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "  ", " ")
	return s
}
