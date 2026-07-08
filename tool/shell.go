package tool

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"manyoagent/domain"
)

type Shell struct{}

func (s *Shell) Name() string        { return "shell" }
func (s *Shell) Description() string { return "执行 shell 命令并返回输出" }

func (s *Shell) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "要执行的 shell 命令，如 ls -la 或 cat file.txt",
			},
		},
		"required": []string{"command"},
	}
}

func (s *Shell) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Command string `json:"command"`
	}](args)
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "sh", "-c", params.Command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("执行失败: %v\n%s", err, string(output)), nil
	}

	return strings.TrimSpace(string(output)), nil
}
