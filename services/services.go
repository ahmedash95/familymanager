package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/scanner"
)

type Services struct {
	ScanRuns *scanner.Runs
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		ScanRuns: scanner.NewRuns(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
