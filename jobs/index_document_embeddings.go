package jobs

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type IndexDocumentEmbeddings struct {
	EntityID int64 `json:"entity_id"`
}

func (j IndexDocumentEmbeddings) JobOptions() queue.Options {
	return queue.Options{
		Tries:     3,
		Backoff:   []time.Duration{time.Minute, 5 * time.Minute},
		Timeout:   10 * time.Minute,
		UniqueFor: time.Hour,
	}
}

func (j IndexDocumentEmbeddings) UniqueID() string {
	return strconv.FormatInt(j.EntityID, 10)
}

func (j IndexDocumentEmbeddings) Handle(ctx context.Context) error {
	_, err := actions.IndexEntityChunks(ctx, j.EntityID)
	return err
}

// QueueFullIndex queues every document on its own low-priority queue, so a long
// reindex never holds up OCR for new uploads.
func QueueFullIndex(ctx context.Context) (int, error) {
	entities, err := model.Query[models.DocumentEntity]().Get(ctx)
	if err != nil {
		return 0, err
	}
	pending := make([]IndexDocumentEmbeddings, len(entities))
	for i, e := range entities {
		pending[i] = IndexDocumentEmbeddings{EntityID: e.ID}
	}
	if len(pending) == 0 {
		return 0, nil
	}
	_, err = queue.OnQueue("embeddings").Bulk(ctx, pending)
	return len(pending), err
}
