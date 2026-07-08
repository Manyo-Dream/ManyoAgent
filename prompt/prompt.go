// Package prompt manages prompt templates for agents.
package prompt

import (
	"fmt"

	"github.com/spf13/viper"
)

// Prompts holds base and domain-specific prompt templates.
type Prompts struct {
	Base   map[string]string `mapstructure:"base"`
	Domain map[string]string `mapstructure:"domain"`
}

// Load reads and parses prompt templates from the given YAML file.
func Load(path string) (*Prompts, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("加载 prompt 失败: %w", err)
	}
	var p Prompts
	if err := v.Unmarshal(&p); err != nil {
		return nil, fmt.Errorf("解析 prompt 失败: %w", err)
	}
	return &p, nil
}
