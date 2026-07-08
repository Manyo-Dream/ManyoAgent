package domain

// ToolCall represents a tool invocation request from the LLM.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}
