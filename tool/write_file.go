package tool

import (
	"context"
	"fmt"
	"os"

	"manyoagent/domain"
)

type WriteFile struct{}

func (w *WriteFile) Name() string        { return "write_file" }
func (w *WriteFile) Description() string { return "将内容写入指定文件" }

func (w *WriteFile) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "文件路径，如 output/result.txt",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "要写入的内容",
			},
		},
		"required": []string{"path", "content"},
	}
}

func (w *WriteFile) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}](args)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(params.Path, []byte(params.Content), 0644); err != nil {
		return "", fmt.Errorf("写入失败: %w", err)
	}

	return fmt.Sprintf("已写入 %s (%d 字节)", params.Path, len(params.Content)), nil
}
