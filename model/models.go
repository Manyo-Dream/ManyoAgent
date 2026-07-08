// Package model defines GORM-backed database models.
package model

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Vector is a pgvector-compatible float32 array.
type Vector []float32

func (v Vector) Value() (driver.Value, error) {
	if v == nil {
		return nil, nil
	}
	return "[" + formatVector(v) + "]", nil
}

func (v Vector) String() string {
	if v == nil {
		return "[]"
	}
	return "[" + formatVector(v) + "]"
}

func formatVector(v []float32) string {
	parts := make([]string, len(v))
	for i, f := range v {
		parts[i] = strconv.FormatFloat(float64(f), 'f', -1, 32)
	}
	return strings.Join(parts, ",")
}

func (v *Vector) Scan(src interface{}) error {
	if src == nil {
		*v = nil
		return nil
	}
	var s string
	switch val := src.(type) {
	case string:
		s = val
	case []byte:
		s = string(val)
	default:
		return fmt.Errorf("unsupported type for vector scan: %T", src)
	}

	s = strings.Trim(s, "{}[]")
	if s == "" {
		*v = Vector{}
		return nil
	}
	parts := strings.Split(s, ",")
	result := make(Vector, len(parts))
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {
			return err
		}
		result[i] = float32(f)
	}
	*v = result
	return nil
}

// Document represents a stored document in the RAG knowledge base.
type Document struct {
	ID        string     `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	AgentName string     `gorm:"column:agent_name;type:text;not null;default:'shared'" json:"agent_name"`
	Source    string     `gorm:"column:source;type:text;not null" json:"source"`
	Title     string     `gorm:"column:title;type:text;not null" json:"title"`
	Content   *string    `gorm:"column:content;type:text" json:"content"`
	Hash      string     `gorm:"column:hash;type:text;not null;uniqueIndex:idx_documents_hash,where:deleted_at IS NULL" json:"hash"`
	Metadata  string     `gorm:"column:metadata;type:jsonb;default:'{}'" json:"metadata"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at;index" json:"deleted_at"`
}

func (Document) TableName() string {
	return "documents"
}

// Chunk represents a text chunk with its embedding vector.
type Chunk struct {
	ID          string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	DocumentID  string    `gorm:"column:document_id;type:uuid;not null" json:"document_id"`
	AgentName   string    `gorm:"column:agent_name;type:text;not null;default:'shared'" json:"agent_name"`
	ChunkIndex  int       `gorm:"column:chunk_index;type:int;not null;index:idx_chunks_doc_order" json:"chunk_index"`
	Content     string    `gorm:"column:content;type:text;not null" json:"content"`
	ContentHash *string   `gorm:"column:content_hash;type:text" json:"content_hash"`
	TokenCount  *int      `gorm:"column:token_count;type:int" json:"token_count"`
	Embedding   Vector    `gorm:"column:embedding;type:vector(1024)" json:"embedding"`
	Metadata    string    `gorm:"column:metadata;type:jsonb;default:'{}'" json:"metadata"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Chunk) TableName() string {
	return "chunks"
}
