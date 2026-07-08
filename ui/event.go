package ui

type EventType int

const (
	EventStart      EventType = iota
	EventChunk
	EventToolCall
	EventToolResult
	EventDone
	EventError
)

type Event struct {
	Type       EventType
	AgentName  string
	Content    string
	ToolName   string
	ToolCallID string
	Turn       int
}
