package rag

import (
	"context"

	"manyoagent/config"
)

func CallEmbeddingAPI(ctx context.Context, ragCfg *config.RAGConfig, chunks []string) ([][]float32, error) {
	var result struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}

	err := CallRAGAPI(ctx, ragCfg, "/embeddings", map[string]any{
		"model": ragCfg.EmbeddingModel,
		"input": chunks,
	}, &result)
	if err != nil {
		return nil, err
	}

	embeddings := make([][]float32, len(result.Data))
	for i, d := range result.Data {
		embeddings[i] = d.Embedding
	}
	return embeddings, nil
}
