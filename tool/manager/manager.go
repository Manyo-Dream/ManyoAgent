// Package manager provides tool registration and management for agents.
package manager

import "manyoagent/tool"

// ToolManager maintains a registry of named tools.
type ToolManager struct {
	Tools map[string]tool.Tool
}

// NewToolManager creates an empty ToolManager.
func NewToolManager() *ToolManager {
	return &ToolManager{Tools: make(map[string]tool.Tool)}
}

func (tm *ToolManager) Register(t tool.Tool) {
	tm.Tools[t.Name()] = t
}

func (tm *ToolManager) Get(name string) (tool.Tool, bool) {
	t, ok := tm.Tools[name]
	return t, ok
}

func (tm *ToolManager) All() []tool.Tool {
	result := make([]tool.Tool, 0, len(tm.Tools))
	for _, t := range tm.Tools {
		result = append(result, t)
	}
	return result
}
