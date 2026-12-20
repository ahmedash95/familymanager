package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
)

// ImportPaperless copies documents out of a Paperless-ngx archive.
type ImportPaperless struct {
	people   string
	fallback string
}

func (*ImportPaperless) Name() string { return "paperless:import" }
func (*ImportPaperless) Description() string {
	return "Copy documents from a Paperless-ngx manifest and originals directory"
}

func (i *ImportPaperless) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.people, "people", "", "Comma-separated Paperless `tags` that are people, in primary-profile order")
	flags.StringVar(&i.fallback, "fallback", "Household", "Profile `name` for documents without a person tag")
}

func (*ImportPaperless) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "MANIFEST", Description: "JSON array of Paperless documents", Required: true},
		{Name: "ORIGINALS", Description: "The Paperless originals directory", Required: true},
	}
}

func (i *ImportPaperless) Run(ctx context.Context, c *console.Console) error {
	data, err := os.ReadFile(c.Args[0])
	if err != nil {
		return err
	}
	var docs []actions.PaperlessDocument
	if err := json.Unmarshal(data, &docs); err != nil {
		return fmt.Errorf("decode manifest: %w", err)
	}

	importer, err := actions.NewPaperlessImporter(ctx, c.Args[1], i.people, i.fallback)
	if err != nil {
		return err
	}

	var imported, skipped, failed int
	for _, doc := range docs {
		created, err := importer.Import(ctx, doc)
		switch {
		case err != nil:
			failed++
			c.Errorf("Paperless #%d: %v", doc.ID, err)
		case created:
			imported++
			if imported%100 == 0 {
				c.Infof("%d documents copied", imported)
			}
		default:
			skipped++
		}
	}

	c.Line(fmt.Sprintf("imported=%d skipped=%d failed=%d total=%d", imported, skipped, failed, len(docs)))
	if failed > 0 {
		return console.Exit(1)
	}
	return nil
}
