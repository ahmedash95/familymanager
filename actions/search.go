package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func ReindexEntity(ctx context.Context, entityID int64) error {
	entity, err := model.Query[models.DocumentEntity]().
		WhereEq("id", entityID).
		With("primary_profile", "secondary_profiles", "tags", "versions", "versions.tags").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return RemoveEntityFromIndex(ctx, entityID)
		}
		return fmt.Errorf("load entity for index: %w", err)
	}

	var profileNames []string
	if entity.PrimaryProfile != nil {
		profileNames = append(profileNames, entity.PrimaryProfile.Name)
	}
	for _, sp := range entity.SecondaryProfiles {
		profileNames = append(profileNames, sp.Name)
	}

	var categoryPath string
	if entity.CategoryID != nil {
		cats, err := model.Query[models.Category]().Get(ctx)
		if err != nil {
			return fmt.Errorf("load categories for index: %w", err)
		}
		byID := make(map[int64]models.Category, len(cats))
		for _, c := range cats {
			byID[c.ID] = c
		}
		categoryPath = strings.Join(models.CategoryPathNames(entity.CategoryID, byID), " / ")
	}

	tagSet := map[string]bool{}
	var tagNames []string
	for _, t := range entity.Tags {
		if !tagSet[t.Name] {
			tagSet[t.Name] = true
			tagNames = append(tagNames, t.Name)
		}
	}

	var versionLabels, ocrParts, invoiceVendors []string
	for _, v := range entity.Versions {
		if v.Label != nil && strings.TrimSpace(*v.Label) != "" {
			versionLabels = append(versionLabels, *v.Label)
		}
		if v.OriginalFilename != "" {
			versionLabels = append(versionLabels, v.OriginalFilename)
		}
		if v.Notes != nil && strings.TrimSpace(*v.Notes) != "" {
			ocrParts = append(ocrParts, *v.Notes)
		}
		if v.OCRText != nil && strings.TrimSpace(*v.OCRText) != "" {
			ocrParts = append(ocrParts, *v.OCRText)
		}
		if v.InvoiceVendor != nil && strings.TrimSpace(*v.InvoiceVendor) != "" {
			invoiceVendors = append(invoiceVendors, *v.InvoiceVendor)
		}
		if v.InvoiceNumber != nil && strings.TrimSpace(*v.InvoiceNumber) != "" {
			invoiceVendors = append(invoiceVendors, *v.InvoiceNumber)
		}
		for _, t := range v.Tags {
			if !tagSet[t.Name] {
				tagSet[t.Name] = true
				tagNames = append(tagNames, t.Name)
			}
		}
	}

	desc := ""
	if entity.Description != nil {
		desc = *entity.Description
	}

	if _, err := db.Exec(ctx, "DELETE FROM document_search_fts WHERE entity_id = ?", entity.ID); err != nil {
		return fmt.Errorf("delete fts row: %w", err)
	}

	_, err = db.Exec(ctx, `
		INSERT INTO document_search_fts (
			entity_id, title, description, profile_names, category_path,
			tag_names, version_labels, ocr_text, invoice_vendor
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		entity.ID,
		entity.Title,
		desc,
		strings.Join(profileNames, " "),
		categoryPath,
		strings.Join(tagNames, " "),
		strings.Join(versionLabels, " "),
		strings.Join(ocrParts, "\n"),
		strings.Join(invoiceVendors, " "),
	)
	if err != nil {
		return fmt.Errorf("insert fts row: %w", err)
	}
	return nil
}

func RemoveEntityFromIndex(ctx context.Context, entityID int64) error {
	_, err := db.Exec(ctx, "DELETE FROM document_search_fts WHERE entity_id = ?", entityID)
	return err
}

func SearchEntityIDs(ctx context.Context, rawQuery string) ([]int64, error) {
	ftsQuery := buildFTSQuery(rawQuery)
	if ftsQuery == "" {
		return nil, nil
	}

	ids, err := db.Select[int64](ctx, `
		SELECT entity_id
		FROM document_search_fts
		WHERE document_search_fts MATCH ?
		ORDER BY bm25(document_search_fts)
		LIMIT 100
	`, ftsQuery)
	if err != nil {
		return nil, fmt.Errorf("fts search: %w", err)
	}
	return ids, nil
}

func buildFTSQuery(raw string) string {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) == 0 {
		return ""
	}
	var tokens []string
	for _, f := range fields {
		cleaned := strings.ReplaceAll(f, `"`, "")
		cleaned = strings.TrimSpace(cleaned)
		if cleaned == "" {
			continue
		}
		tokens = append(tokens, fmt.Sprintf(`"%s"*`, cleaned))
	}
	return strings.Join(tokens, " ")
}
