package manager

import (
	"manyoagent/config"
	"manyoagent/tool"

	"gorm.io/gorm"
)

// Registry holds tool factories for creating tools by name.
type Registry struct {
	factories map[string]func() tool.Tool
}

// NewRegistry creates a Registry with all built-in tools registered,
// wiring database and RAG config dependencies to RAG tools.
func NewRegistry(db *gorm.DB, ragCfg *config.RAGConfig) *Registry {
	r := &Registry{factories: make(map[string]func() tool.Tool)}
	r.factories["shell"] = func() tool.Tool { return &tool.Shell{} }
	r.factories["read_file"] = func() tool.Tool { return &tool.ReadFile{} }
	r.factories["write_file"] = func() tool.Tool { return &tool.WriteFile{} }
	r.factories["get_weather"] = func() tool.Tool { return &tool.Weather{} }
	r.factories["get_location"] = func() tool.Tool { return &tool.Location{} }
	r.factories["rag_embedding"] = func() tool.Tool { return tool.NewRAGEmbeding(db, ragCfg) }
	r.factories["rag_retrieve"] = func() tool.Tool { return tool.NewRAGRetrieve(db, ragCfg) }
	return r
}

func (r *Registry) NewByName(name string) (tool.Tool, bool) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, false
	}
	return factory(), true
}
