package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAITables(ctx context.Context) error {
	if err := schema.Create(ctx, "ai_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("ollama_url").Default("http://127.0.0.1:11434")
		table.String("chat_model").Default("llama3.2")
		table.String("embed_model").Default("nomic-embed-text")
		table.Text("system_prompt").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_chunks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_entity_id").References("document_entities").CascadeOnDelete()
		table.ForeignID("document_version_id").Nullable().References("document_versions").CascadeOnDelete()
		table.Integer("chunk_index").Default(0)
		table.Text("content")
		table.String("embedding_model").Nullable()
		table.Text("embedding_json").Nullable()
		table.Timestamps()

		table.Index("document_entity_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.ID()
		table.String("role")
		table.Text("content")
		table.Text("sources_json").Nullable()
		table.String("model").Nullable()
		table.Timestamps()
	})
}
