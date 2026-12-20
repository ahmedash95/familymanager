package actions

import (
	"context"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/scanner"
)

// LoadScannerSettings returns the saved printer settings. Until some are saved, the
// address comes from SCANNER_URL.
func LoadScannerSettings(ctx context.Context) (models.ScannerSetting, error) {
	setting, err := model.Query[models.ScannerSetting]().OrderBy("id").First(ctx)
	if err == nil {
		return setting, nil
	}
	if !db.IsNotFound(err) {
		return models.ScannerSetting{}, err
	}
	return models.ScannerSetting{
		URL:        strings.TrimSpace(os.Getenv("SCANNER_URL")),
		Source:     scanner.SourceFlatbed,
		ColorMode:  scanner.ColorModeColor,
		Resolution: 300,
	}, nil
}

func SaveScannerSettings(ctx context.Context, setting *models.ScannerSetting) error {
	if setting.ID == 0 {
		return model.Create(ctx, setting)
	}
	return model.Save(ctx, setting)
}
