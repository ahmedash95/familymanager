package jobs

import (
	"context"

	"app/actions"
)

type ProcessDocumentOCR struct {
	VersionID int64 `json:"version_id"`
}

func (j ProcessDocumentOCR) Handle(ctx context.Context) error {
	return actions.ProcessVersionOCR(ctx, j.VersionID)
}
