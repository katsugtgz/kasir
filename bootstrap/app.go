package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/date"

	"kasir/commands"
	"kasir/database/migrations"
	"kasir/database/schema"
	"kasir/database/seeders"
	"kasir/internal/format"
	"kasir/jobs"
	"kasir/listeners"
	"kasir/models"
	"kasir/resources"
	"kasir/routes"
	"kasir/services"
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
		},
		Views: resources.Views,
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return template.FuncMap{
				"rupiah": format.Rupiah,
				"user": func() string {
					if user := models.CurrentUser(ctx); user != nil {
						return user.Name
					}

					return ""
				},
				"inc": func(index int) int {
					return index + 1
				},
				"today": func() string {
					return date.Now(ctx).Format("02 January 2006")
				},
			}
		},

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
