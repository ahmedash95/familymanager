package actions

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func DocumentsRoot() string {
	if custom := strings.TrimSpace(os.Getenv("DOCUMENTS_PATH")); custom != "" {
		return custom
	}
	return filepath.Join("storage", "app", "documents")
}

func SafeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	ext := strings.ToLower(filepath.Ext(base))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	cleanStem := models.Slugify(stem)

	var cleanExt strings.Builder
	for _, r := range ext {
		if r == '.' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			cleanExt.WriteRune(r)
		}
	}
	if cleanExt.Len() > 1 {
		return cleanStem + cleanExt.String()
	}
	return cleanStem
}

func BuildStorageRelPath(ctx context.Context, entity *models.DocumentEntity, originalFilename string) (string, error) {
	profile, err := model.Find[models.Profile](ctx, entity.PrimaryProfileID)
	if err != nil {
		return "", fmt.Errorf("load primary profile: %w", err)
	}

	parts := []string{models.Slugify(profile.Slug)}
	if entity.CategoryID != nil {
		cats, err := model.Query[models.Category]().Get(ctx)
		if err != nil {
			return "", fmt.Errorf("load categories: %w", err)
		}
		byID := make(map[int64]models.Category, len(cats))
		for _, c := range cats {
			byID[c.ID] = c
		}
		catSlugs := models.CategoryPathSlugs(entity.CategoryID, byID)
		if len(catSlugs) > 0 {
			parts = append(parts, catSlugs...)
		} else {
			parts = append(parts, "uncategorized")
		}
	} else {
		parts = append(parts, "uncategorized")
	}

	parts = append(parts, models.Slugify(entity.Slug))

	datePrefix := date.Now(ctx).Format("2006-01-02")
	safeName := SafeFilename(originalFilename)
	filename := fmt.Sprintf("%s_%s", datePrefix, safeName)

	dir := filepath.Join(parts...)
	rel := filepath.Join(dir, filename)
	root := DocumentsRoot()

	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(root, rel)); os.IsNotExist(err) {
			break
		}
		rel = filepath.Join(dir, fmt.Sprintf("%s-%d%s", stem, i, ext))
	}

	return filepath.ToSlash(rel), nil
}

func SaveUploadedReader(relPath string, src io.Reader) (int64, error) {
	fullPath := ResolveDocumentPath(relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return 0, fmt.Errorf("create document directory: %w", err)
	}

	dst, err := os.Create(fullPath)
	if err != nil {
		return 0, fmt.Errorf("create document file: %w", err)
	}
	defer dst.Close()

	n, err := io.Copy(dst, src)
	if err != nil {
		return 0, fmt.Errorf("write document file: %w", err)
	}
	return n, nil
}

func ResolveDocumentPath(relPath string) string {
	cleaned := filepath.Clean(filepath.FromSlash(relPath))
	cleaned = strings.TrimPrefix(cleaned, string(filepath.Separator))
	return filepath.Join(DocumentsRoot(), cleaned)
}

func DeleteDocumentFile(relPath string) error {
	if strings.TrimSpace(relPath) == "" {
		return nil
	}
	err := os.Remove(ResolveDocumentPath(relPath))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
