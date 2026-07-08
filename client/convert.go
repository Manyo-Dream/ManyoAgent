package client

import (
	"manyoagent/domain"

	"github.com/openai/openai-go/v3"
)

// ToOpenAI 将 domain.Message 切片转为 openai 消息格式
func ToOpenAI(messages []domain.Message) []openai.ChatCompletionMessageParamUnion {
	result := make([]openai.ChatCompletionMessageParamUnion, len(messages))
	for i, m := range messages {
		switch m.Role {
		case "system":
			result[i] = openai.SystemMessage(m.Content)
		case "user":
			result[i] = openai.UserMessage(m.Content)
		case "assistant":
			result[i] = toAssistant(m)
		case "tool":
			result[i] = openai.ToolMessage(m.Content, m.ToolCallID)
		}
	}
	return result
}

func toAssistant(m domain.Message) openai.ChatCompletionMessageParamUnion {
	asst := &openai.ChatCompletionAssistantMessageParam{
		Content: openai.ChatCompletionAssistantMessageParamContentUnion{OfString: openai.String(m.Content)},
	}

	if len(m.ToolCalls) > 0 {
		for _, tc := range m.ToolCalls {
			asst.ToolCalls = append(asst.ToolCalls,
				openai.ChatCompletionMessageToolCallUnionParam{
					OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
						ID: tc.ID,
						Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
							Name:      tc.Name,
							Arguments: tc.Arguments,
						},
					},
				},
			)
		}
	}

	return openai.ChatCompletionMessageParamUnion{OfAssistant: asst}
}

// FromOpenAI 将 openai 响应转为 domain.Response
func FromOpenAI(resp openai.ChatCompletion) domain.Response {
	result := domain.Response{
		Content: resp.Choices[0].Message.Content,
	}
	for _, tc := range resp.Choices[0].Message.ToolCalls {
		fn := tc.AsFunction()
		result.ToolCalls = append(result.ToolCalls, domain.ToolCall{
			ID:        fn.ID,
			Name:      fn.Function.Name,
			Arguments: fn.Function.Arguments,
		})
	}
	return result
}
