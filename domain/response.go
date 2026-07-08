package domain

// Response represents an LLM reply containing text content and/or tool calls.
type Response struct {
	Content   string
	ToolCalls []ToolCall
}

// HasToolCalls returns true if the response contains tool call requests.
func (r Response) HasToolCalls() bool {
	return len(r.ToolCalls) > 0
}
