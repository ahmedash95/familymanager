package printer

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/scanner"
)

type SettingsForm struct {
	URL        string `json:"url"`
	Source     string `json:"source"`
	ColorMode  string `json:"color_mode"`
	Resolution int64  `json:"resolution"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.Max(255)),
		rule.Field(&f.Source, rule.Required, rule.In(scanner.SourceFlatbed, scanner.SourceFeeder)),
		rule.Field(&f.ColorMode, rule.Required, rule.In(scanner.ColorModeColor, scanner.ColorModeGrayscale)),
		rule.Field(&f.Resolution, rule.Required, rule.In(int64(100), int64(200), int64(300), int64(600))),
	)
}

type TestForm struct {
	URL string `json:"url"`
}

func (f *TestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.URL, rule.Required, rule.Max(255)))
}

type checkResult struct {
	OK       bool                   `json:"ok"`
	Code     scanner.Code           `json:"code,omitempty"`
	Message  string                 `json:"message,omitempty"`
	Model    string                 `json:"model,omitempty"`
	Settings *models.ScannerSetting `json:"settings,omitempty"`
}

func failed(err error) checkResult {
	code := scanner.CodeOf(err)
	return checkResult{Code: code, Message: code.Message()}
}

func Edit(r *web.Request) *web.Response {
	settings, err := actions.LoadScannerSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Printer/Edit", inertia.Props{"settings": settings})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	url, err := scanner.NormalizeAddress(form.URL)
	if err != nil {
		return web.Invalid("url", "Please "+err.Error()+".")
	}

	settings, err := actions.LoadScannerSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	settings.URL = url
	settings.Source = form.Source
	settings.ColorMode = form.ColorMode
	settings.Resolution = form.Resolution
	if err := actions.SaveScannerSettings(r, &settings); err != nil {
		return web.Fail(err)
	}
	return web.JSON(settings)
}

// Show reports whether the saved printer can be reached, without scanning.
func Show(r *web.Request) *web.Response {
	settings, err := actions.LoadScannerSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	result := check(r, settings.URL)
	result.Settings = &settings
	return web.JSON(result)
}

func Test(r *web.Request) *web.Response {
	form, err := r.Validate[TestForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := scanner.NormalizeAddress(form.URL); err != nil {
		return web.Invalid("url", "Please "+err.Error()+".")
	}
	return web.JSON(check(r, form.URL))
}

func check(ctx context.Context, url string) checkResult {
	client, err := scanner.New(url)
	if err != nil {
		return failed(err)
	}
	caps, err := client.Capabilities(ctx)
	if err != nil {
		return failed(err)
	}
	if err := client.Ready(ctx, scanner.SourceFlatbed); err != nil {
		result := failed(err)
		result.Model = caps.Model
		return result
	}
	return checkResult{OK: true, Model: caps.Model}
}
