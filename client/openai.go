package client

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"manyoagent/config"
	"manyoagent/domain"
	"manyoagent/tool"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

const (
	maxRetries  = 3
	baseDelay   = 1 * time.Second
)

type openaiLLM struct {
	client openai.Client
}

func NewOpenAI(cfg *config.ClientConfig) LLMClient {
	return &openaiLLM{
		client: openai.NewClient(
			option.WithBaseURL(cfg.BaseURL),
			option.WithAPIKey(cfg.APIKey),
		),
	}
}

func (o *openaiLLM) Chat(
	ctx context.Context, cfg *config.ClientConfig, messages []domain.Message, tools []tool.Tool,
) (domain.Response, error) {
	params := o.buildParams(cfg, messages, tools)

	var resp *openai.ChatCompletion
	err := retry(ctx, maxRetries, baseDelay, func() error {
		var callErr error
		r, callErr := o.client.Chat.Completions.New(ctx, params)
		if callErr != nil {
			return callErr
		}
		resp = r
		return nil
	})
	if err != nil {
		return domain.Response{}, err
	}

	return FromOpenAI(*resp), nil
}

func (o *openaiLLM) StreamChat(
	ctx context.Context, cfg *config.ClientConfig, messages []domain.Message, tools []tool.Tool,
	handler StreamHandler,
) (domain.Response, error) {
	params := o.buildParams(cfg, messages, tools)

	var (
		fullContent strings.Builder
		toolCalls   []domain.ToolCall
		callByIndex = make(map[int]*domain.ToolCall)
	)

	err := retry(ctx, maxRetries, baseDelay, func() error {
		fullContent.Reset()
		clear(callByIndex)
		toolCalls = nil

		stream := o.client.Chat.Completions.NewStreaming(ctx, params)

		for stream.Next() {
			chunk := stream.Current()
			if len(chunk.Choices) == 0 {
				continue
			}
			delta := chunk.Choices[0].Delta

			if delta.Content != "" {
				fullContent.WriteString(delta.Content)
				handler(delta.Content)
			}

			for _, tcd := range delta.ToolCalls {
				idx := int(tcd.Index)
				if _, ok := callByIndex[idx]; !ok {
					callByIndex[idx] = &domain.ToolCall{ID: tcd.ID}
				}
				tc := callByIndex[idx]
				if tcd.Function.Name != "" {
					tc.Name += tcd.Function.Name
				}
				if tcd.Function.Arguments != "" {
					tc.Arguments += tcd.Function.Arguments
				}
			}
		}

		if err := stream.Err(); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Response{}, err
	}

	for i := 0; i < len(callByIndex); i++ {
		if tc, ok := callByIndex[i]; ok {
			toolCalls = append(toolCalls, *tc)
		}
	}

	return domain.Response{Content: fullContent.String(), ToolCalls: toolCalls}, nil
}

func (o *openaiLLM) buildParams(cfg *config.ClientConfig, messages []domain.Message, tools []tool.Tool) openai.ChatCompletionNewParams {
	params := openai.ChatCompletionNewParams{
		Messages:    ToOpenAI(messages),
		Model:       cfg.Model,
		Temperature: openai.Float(cfg.Temperature),
	}
	if cfg.MaxResponseToken > 0 {
		params.MaxTokens = openai.Int(cfg.MaxResponseToken)
	}
	if len(tools) > 0 {
		params.Tools = BindTools(tools)
	}
	return params
}

func retry(ctx context.Context, maxRetries int, baseDelay time.Duration, fn func() error) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if !isRetryable(lastErr) {
			return lastErr
		}
		if i < maxRetries-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(baseDelay * time.Duration(1<<i)):
			}
		}
	}
	return lastErr
}

func isRetryable(err error) bool {
	var httpErr *http.ProtocolError
	if errors.As(err, &httpErr) {
		return true
	}
	errStr := err.Error()
	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "connection reset") || strings.Contains(errStr, "EOF") {
		return true
	}
	for _, code := range []string{"429", "500", "502", "503", "504"} {
		if strings.Contains(errStr, code) {
			return true
		}
	}
	return false
}
