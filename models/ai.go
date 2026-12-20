package models

import (
	"time"

	"go.laravel.com/model"
)

type AISetting struct {
	model.Model

	ID           int64     `json:"id"`
	OllamaURL    string    `json:"ollama_url" db:",default"`
	ChatModel    string    `json:"chat_model" db:",default"`
	EmbedModel   string    `json:"embed_model" db:",default"`
	SystemPrompt *string   `json:"system_prompt"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (AISetting) TableName() string {
	return "ai_settings"
}

type DocumentChunk struct {
	model.Model

	ID                int64     `json:"id"`
	DocumentEntityID  int64     `json:"document_entity_id"`
	DocumentVersionID *int64    `json:"document_version_id"`
	ChunkIndex        int64     `json:"chunk_index" db:",default"`
	Content           string    `json:"content"`
	EmbeddingModel    *string   `json:"embedding_model"`
	EmbeddingJSON     *string   `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ChatSource struct {
	EntityID    int64   `json:"entity_id"`
	Title       string  `json:"title"`
	ProfileName string  `json:"profile_name"`
	Score       float64 `json:"score"`
}

type ChatMessage struct {
	model.Model

	ID          int64     `json:"id"`
	Role        string    `json:"role"`
	Content     string    `json:"content"`
	SourcesJSON *string   `json:"sources_json"`
	ModelName   *string   `db:"model" json:"model"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
