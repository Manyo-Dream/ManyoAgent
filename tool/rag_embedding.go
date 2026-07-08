package tool

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"

	"manyoagent/config"
	"manyoagent/domain"
	"manyoagent/model"
	"manyoagent/rag"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RAGEmbeding struct {
	db     *gorm.DB
	ragCfg *config.RAGConfig
}

func NewRAGEmbeding(db *gorm.DB, ragCfg *config.RAGConfig) *RAGEmbeding {
	return &RAGEmbeding{db: db, ragCfg: ragCfg}
}

func (r *RAGEmbeding) Name() string {
	return "rag_embedding"
}

func (r *RAGEmbeding) Description() string {
	return "将文档内容向量化并存入数据库"
}

func (r *RAGEmbeding) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"source": map[string]any{
				"type":        "string",
				"description": "文件路径",
			},
			"title": map[string]any{
				"type":        "string",
				"description": "文档标题",
			},
			"agent_name": map[string]any{
				"type":        "string",
				"description": "所属Agent名称，默认shared",
			},
		},
		"required": []string{"source", "title"},
	}
}

func (r *RAGEmbeding) Execute(ctx context.Context, args string) (string, error) {
	params, err := domain.UnmarshalParams[struct {
		Source    string `json:"source"`
		Title     string `json:"title"`
		AgentName string `json:"agent_name"`
	}](args)
	if err != nil {
		return "", err
	}

	if params.AgentName == "" {
		params.AgentName = "shared"
	}

	fileContent, err := os.ReadFile(params.Source)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}

	chunks := rag.SplitChunks(string(fileContent), r.ragCfg.ChunkSize, r.ragCfg.ChunkOverlap)
	if len(chunks) == 0 {
		return "", fmt.Errorf("文件内容为空")
	}

	embeddings, err := rag.CallEmbeddingAPI(ctx, r.ragCfg, chunks)
	if err != nil {
		return "", fmt.Errorf("调用Embedding API失败: %w", err)
	}

	docHash := fmt.Sprintf("%x", sha256.Sum256(fileContent))
	contentStr := string(fileContent)

	doc := model.Document{
		AgentName: params.AgentName,
		Source:    params.Source,
		Title:     params.Title,
		Content:   &contentStr,
		Hash:      docHash,
	}

	err = r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "hash"}},
			DoUpdates: clause.Assignments(map[string]any{"updated_at": gorm.Expr("now()")}),
		}).
		Create(&doc).Error
	if err != nil {
		return "", fmt.Errorf("插入文档失败: %w", err)
	}

	if err := r.db.WithContext(ctx).Where("document_id = ?", doc.ID).Delete(&model.Chunk{}).Error; err != nil {
		return "", fmt.Errorf("清理旧chunks失败: %w", err)
	}

	chunkRecords := make([]model.Chunk, len(chunks))
	for i, chunk := range chunks {
		chunkHash := fmt.Sprintf("%x", sha256.Sum256([]byte(chunk)))
		chunkRecords[i] = model.Chunk{
			DocumentID:  doc.ID,
			AgentName:   params.AgentName,
			ChunkIndex:  i,
			Content:     chunk,
			ContentHash: &chunkHash,
			Embedding:   embeddings[i],
		}
	}

	if err := r.db.WithContext(ctx).CreateInBatches(chunkRecords, 50).Error; err != nil {
		return "", fmt.Errorf("插入chunk失败: %w", err)
	}

	return fmt.Sprintf("文档嵌入完成: docID=%s, chunks=%d", doc.ID, len(chunks)), nil
}


