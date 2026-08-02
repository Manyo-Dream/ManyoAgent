package agent

import (
	"fmt"

	"manyoagent/client"
	"manyoagent/config"
	"manyoagent/prompt"
	"manyoagent/tool/manager"
)

const defaultBasePromptKey = "daily"

type AgentFactory struct {
	cfg      *config.Config
	llm      client.LLMClient
	prompts  *prompt.Prompts
	registry *manager.Registry
}

func NewAgentFactory(cfg *config.Config, llm client.LLMClient, prompts *prompt.Prompts, registry *manager.Registry) *AgentFactory {
	return &AgentFactory{cfg: cfg, llm: llm, prompts: prompts, registry: registry}
}

func (f *AgentFactory) Build() (map[string]*Agent, error) {
	agents := make(map[string]*Agent)

	for _, aCfg := range f.cfg.Agents {
		tm := manager.NewToolManager()

		for _, toolName := range aCfg.Tools {
			if t, ok := f.registry.NewByName(toolName); ok {
				tm.Register(t)
				continue
			}
			if sub, ok := agents[toolName]; ok {
				tm.Register(sub)
				continue
			}
			return nil, fmt.Errorf("agent %q 引用了未知工具或 subAgent: %s", aCfg.Name, toolName)
		}

		a := New(aCfg.Name, aCfg.Description, &f.cfg.Client, f.llm, f.prompts)
		a.InitMemory(defaultBasePromptKey, aCfg.DomainKey)
		a.BindTools(tm)
		a.SetMaxSubAgentTurns(f.cfg.React.MaxSubAgentTurns)
		a.SetMaxAgentDepth(f.cfg.React.MaxAgentDepth)

		agents[aCfg.Name] = a
	}

	return agents, nil
}
