package preferences

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	prefs "app/preferences"
	"app/services"
)

type Changes struct {
	AutoRefresh bool              `json:"autoRefresh"`
	Watching    map[string]string `json:"watching"`
}

func (c *Changes) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Watching, rule.Max(100)),
	)
}

func Update(r *web.Request) *web.Response {
	store := services.From(r).Preferences
	if store == nil {
		return web.Abort(http.StatusNotFound)
	}

	changes, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	err = store.Save(r, prefs.Preferences{AutoRefresh: changes.AutoRefresh, Watching: changes.Watching})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
