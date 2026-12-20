package jobs

import (
	"context"

	"app/actions"
)

type IndexDocumentEmbeddings struct {
	EntityID int64 `json:"entity_id"`
}

func (j IndexDocumentEmbeddings) Handle(ctx context.Context) error {
	_, err := actions.IndexEntityChunks(ctx, j.EntityID)
	return err
}
