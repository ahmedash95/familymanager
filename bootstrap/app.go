package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"*"}
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,
		Schedule: commands.Schedule,
		// A tick needs no scheduler container, and the server owns the scans.
		Ticks: []laravel.Tick{{
			Name:        "prune-scans",
			Every:       time.Hour,
			Immediately: true,
			When:        func(host laravel.Host) bool { return host.IsServer() },
			Run:         actions.PruneScans,
		}},
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   map[string]any{"user": models.CurrentUser(r)},
	}

	if models.CurrentUser(r) != nil {
		profiles, err := model.Query[models.Profile]().
			OrderBy("type").
			OrderBy("name").
			Get(r)
		if err == nil {
			props["sidebarProfiles"] = profiles
		}

		tags, err := model.Query[models.Tag]().
			OrderBy("name").
			Get(r)
		if err == nil {
			props["sidebarTags"] = tags
		}
	}

	return props, nil
}
