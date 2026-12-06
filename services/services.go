package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/notifier"
	"app/preferences"
	"app/steam"
	"app/updates"
)

type Services struct {
	Steam steam.Browser
	// Notifier is set by the desktop app; nil in a browser...
	Notifier notifier.Notifier
	// Updates is set by the desktop app; nil in a browser...
	Updates updates.Checker
	// Preferences is set by the desktop app; nil in a browser...
	Preferences preferences.Store
}

func New(env *config.Env, app *laravel.App) Services {
	var browser steam.Browser = steam.NewClient(env.Int("STEAM_APP_ID", 3640200))
	if env.String("APP_ENV", "production") == "local" {
		if problem, ok := steam.ParseProblem(env.String("DOTP_SIMULATE_PROBLEM", "")); ok {
			browser = steam.Simulated{Problem: problem}
		}
	}

	return Services{Steam: browser}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
