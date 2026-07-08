// Package client defines the LLM client interface and streaming support.
package client

import (
	"context"

	"manyoagent/config"
	"manyoagent/domain"
	"manyoagent/tool"
)

// StreamHandler 每收到一个文本 delta 时回调
type StreamHandler func(chunk string)

// LLMClient defines the interface for interacting with LLM APIs.
type LLMClient interface {
	// Chat 非流式对话
	Chat(ctx context.Context, cfg *config.ClientConfig, messages []domain.Message, tools []tool.Tool) (domain.Response, error)
	// StreamChat 流式对话：每收到一段文本就回调 handler，最后返回完整 Response
	StreamChat(ctx context.Context, cfg *config.ClientConfig, messages []domain.Message, tools []tool.Tool, handler StreamHandler) (domain.Response, error)
}
