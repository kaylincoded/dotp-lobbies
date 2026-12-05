package notifications

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/notifier"
	"app/services"
)

type NewNotification struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

func (f *NewNotification) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Max(100)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Max(500)),
		rule.Field(&f.URL, rule.StartsWith("steam://joinlobby/")),
	)
}

func Store(r *web.Request) *web.Response {
	sender := services.From(r).Notifier
	if sender == nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Validate[NewNotification]()
	if err != nil {
		return web.Fail(err)
	}

	err = sender.Notify(r, notifier.Notification{ID: input.ID, Title: input.Title, Body: input.Body, URL: input.URL})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
