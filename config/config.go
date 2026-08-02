// Package config handles application configuration loading from YAML files.
package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config is the top-level application configuration.
type Config struct {
	Client   ClientConfig
	Agents   []AgentConfig
	RAG      RAGConfig
	Database Database
	React    ReactConfig
}

// ClientConfig holds LLM API connection settings.
type ClientConfig struct {
	BaseURL          string
	APIKey           string
	Model            string
	Temperature      float64
	MaxResponseToken int64
}

// RAGConfig holds retrieval-augmented generation settings.
type RAGConfig struct {
	BaseURL        string
	APIKey         string
	EmbeddingModel string
	RerankerModel  string
	ChunkSize      int
	ChunkOverlap   int
	DBTopK         int
	RerankTopK     int
}

type Database struct {
	DSN string
}

// ReactConfig holds ReAct loop runtime settings.
type ReactConfig struct {
	MaxIterations    int
	MaxSubAgentTurns int
	// MaxAgentDepth limits how many sub-agent layers can nest below the root
	// agent. Zero means the default (3).
	MaxAgentDepth int
}

// AgentConfig defines a single agent's configuration.
type AgentConfig struct {
	Name        string
	Description string
	DomainKey   string
	Tools       []string
}

// Load reads and parses the configuration file at the given path.
func Load(path string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("反序列化配置文件失败: %w", err)
	}

	return &config, nil
}
