package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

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

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// savedPreferences is null in a browser, where the page keeps its own...
func savedPreferences(r *web.Request) any {
	store := services.From(r).Preferences
	if store == nil {
		return nil
	}

	saved, err := store.Load(r)
	if err != nil {
		return nil
	}

	return saved
}

func appVersion(r *web.Request) string {
	if checker := services.From(r).Updates; checker != nil {
		return checker.Version()
	}

	return ""
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":        config.From(r).App.Name,
		"status":      r.Session().Get("status"),
		"desktop":     services.From(r).Notifier != nil,
		"version":     appVersion(r),
		"preferences": savedPreferences(r),
	}, nil
}
