package rag

import (
	"context"

	"manyoagent/config"
)

type RerankResult struct {
	Index          int
	RelevanceScore float64
}

func CallRerankerAPI(ctx context.Context, ragCfg *config.RAGConfig, query string, documents []string, topN int) ([]RerankResult, error) {
	var result struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
	}

	err := CallRAGAPI(ctx, ragCfg, "/rerank", map[string]any{
		"model":     ragCfg.RerankerModel,
		"query":     query,
		"documents": documents,
		"top_n":     topN,
	}, &result)
	if err != nil {
		return nil, err
	}

	results := make([]RerankResult, len(result.Results))
	for i, r := range result.Results {
		results[i] = RerankResult{Index: r.Index, RelevanceScore: r.RelevanceScore}
	}
	return results, nil
}
