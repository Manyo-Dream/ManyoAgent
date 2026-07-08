package tool

import (
	"context"
	"fmt"
	"os"

	"manyoagent/domain"
)

type ReadFile struct{}

func (r *ReadFile) Name() string        { return "read_file" }
func (r *ReadFile) Description() string { return "读取指定文件的内容" }

func (r *ReadFile) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "文件路径，如 output/result.txt",
			},
		},
		"required": []string{"path"},
	}
}

func (r *ReadFile) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Path string `json:"path"`
	}](args)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(params.Path)
	if err != nil {
		return "", fmt.Errorf("读取失败: %w", err)
	}

	return string(data), nil
}
