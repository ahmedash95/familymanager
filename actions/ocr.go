package actions

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

func ProcessVersionOCR(ctx context.Context, versionID int64) error {
	version, err := model.Find[models.DocumentVersion](ctx, versionID)
	if err != nil {
		return fmt.Errorf("load version for ocr: %w", err)
	}

	fullPath := ResolveDocumentPath(version.StoragePath)
	text, status, err := extractText(ctx, fullPath, version.MimeType)
	if err != nil {
		version.OCRStatus = models.OCRStatusFailed
		_ = model.Save(ctx, &version)
		return err
	}

	version.OCRStatus = status
	if strings.TrimSpace(text) != "" {
		trimmed := strings.TrimSpace(text)
		version.OCRText = &trimmed
	}

	if err := model.Save(ctx, &version); err != nil {
		return fmt.Errorf("save ocr result: %w", err)
	}

	if err := ReindexEntity(ctx, version.DocumentEntityID); err != nil {
		return err
	}

	// Best-effort chunk/embedding refresh; does not fail OCR when Ollama is offline.
	_, _ = IndexEntityChunks(ctx, version.DocumentEntityID)
	return nil
}

func extractText(ctx context.Context, fullPath, mimeType string) (string, string, error) {
	if strings.HasPrefix(mimeType, "text/") || mimeType == "application/json" {
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return "", models.OCRStatusFailed, fmt.Errorf("read text file: %w", err)
		}
		if len(data) > 512*1024 {
			data = data[:512*1024]
		}
		return string(data), models.OCRStatusCompleted, nil
	}

	langs := strings.TrimSpace(os.Getenv("OCR_LANGUAGES"))
	if langs == "" {
		langs = "eng"
	}

	if mimeType == "application/pdf" {
		if bin, err := exec.LookPath("pdftotext"); err == nil {
			var out bytes.Buffer
			cmd := exec.CommandContext(ctx, bin, fullPath, "-")
			cmd.Stdout = &out
			if err := cmd.Run(); err == nil && strings.TrimSpace(out.String()) != "" {
				return out.String(), models.OCRStatusCompleted, nil
			}
		}
		return "", models.OCRStatusSkipped, nil
	}

	if strings.HasPrefix(mimeType, "image/") {
		if bin, err := exec.LookPath("tesseract"); err == nil {
			var out bytes.Buffer
			cmd := exec.CommandContext(ctx, bin, fullPath, "stdout", "-l", langs)
			cmd.Stdout = &out
			if err := cmd.Run(); err == nil {
				return out.String(), models.OCRStatusCompleted, nil
			}
		}
		return "", models.OCRStatusSkipped, nil
	}

	return "", models.OCRStatusSkipped, nil
}
