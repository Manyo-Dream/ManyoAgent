package client

import (
	"manyoagent/tool"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

// BindTools 将 tool.Tool 列表转为 openai 工具定义
func BindTools(tools []tool.Tool) []openai.ChatCompletionToolUnionParam {
	result := make([]openai.ChatCompletionToolUnionParam, len(tools))
	for i, t := range tools {
		result[i] = openai.ChatCompletionToolUnionParam{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        t.Name(),
					Description: openai.String(t.Description()),
					Parameters:  t.Parameters(),
				},
			},
		}
	}
	return result
}
