package tool

import (
	"context"
	"fmt"
	"manyoagent/config"
	"manyoagent/domain"
	"manyoagent/model"
	"manyoagent/rag"
	"strings"

	"gorm.io/gorm"
)

type RAGRetrieve struct {
	db     *gorm.DB
	ragCfg *config.RAGConfig
}

func NewRAGRetrieve(db *gorm.DB, ragCfg *config.RAGConfig) *RAGRetrieve {
	return &RAGRetrieve{db: db, ragCfg: ragCfg}
}

func (r *RAGRetrieve) Name() string {
	return "rag_retrieve"
}

func (r *RAGRetrieve) Description() string {
	return "从数据库中根据向量相似度获取相关文本"
}

func (r *RAGRetrieve) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "查询文本，需要与数据库内容进行相似度计算",
			},
		},
		"required": []string{"query"},
	}
}

func (r *RAGRetrieve) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Query string `json:"query"`
	}](args)
	if err != nil {
		return "", err
	}

	embeddings, err := rag.CallEmbeddingAPI(ctx, r.ragCfg, []string{params.Query})
	if err != nil {
		return "", fmt.Errorf("调用Embedding API失败: %w", err)
	}
	if len(embeddings) == 0 {
		return "", fmt.Errorf("Embedding API返回空结果")
	}

	vectorStr := model.Vector(embeddings[0]).String()

	dbTopK := r.ragCfg.DBTopK
	if dbTopK <= 0 {
		dbTopK = 10
	}

	type ChunkWithDistance struct {
		model.Chunk
		Distance float64 `gorm:"column:distance"`
	}

	var candidates []ChunkWithDistance
	err = r.db.WithContext(ctx).
		Table("chunks").
		Select("*, embedding <=> ? AS distance", vectorStr).
		Order(gorm.Expr("embedding <=> ?", vectorStr)).
		Limit(dbTopK).
		Find(&candidates).Error
	if err != nil {
		return "", fmt.Errorf("向量检索失败: %w", err)
	}

	if len(candidates) == 0 {
		return "未找到相关内容", nil
	}

	docs := make([]string, len(candidates))
	for i, c := range candidates {
		docs[i] = c.Content
	}

	rerankTopK := r.ragCfg.RerankTopK
	if rerankTopK <= 0 {
		rerankTopK = 5
	}

	rerankResults, err := rag.CallRerankerAPI(ctx, r.ragCfg, params.Query, docs, rerankTopK)
	if err != nil {
		var sb strings.Builder
		fmt.Fprintf(&sb, "找到 %d 条相关结果:\n\n", len(candidates))
		for i, c := range candidates {
			fmt.Fprintf(&sb, "[%d] %s\n\n", i+1, c.Content)
		}
		return sb.String(), nil
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "找到 %d 条相关结果:\n\n", len(rerankResults))
	for i, r := range rerankResults {
		if r.Index < len(candidates) {
			fmt.Fprintf(&sb, "[%d] (相关度: %.4f) %s\n\n", i+1, r.RelevanceScore, candidates[r.Index].Content)
		}
	}

	return sb.String(), nil
}
