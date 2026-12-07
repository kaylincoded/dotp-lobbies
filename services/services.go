package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/characters"
	"app/notifier"
	"app/preferences"
	"app/steam"
	"app/updates"
)

type Services struct {
	Steam steam.Browser
	// Characters reads the running game; nil in tests and when unavailable.
	Characters characters.Source
	// Notifier is set by the desktop app; nil in a browser...
	Notifier notifier.Notifier
	// Updates is set by the desktop app; nil in a browser...
	Updates updates.Checker
	// Preferences is set by the desktop app; nil in a browser...
	Preferences preferences.Store
}

func New(env *config.Env, app *laravel.App) Services {
	var browser steam.Browser = steam.NewHelper(env.Int("STEAM_APP_ID", 3640200))
	// Tests never reach Steam: the helper re-runs the current executable, which under go test is the test binary...
	if env.String("APP_ENV", "production") == "testing" {
		browser = steam.Simulated{Problem: steam.SteamNotRunning}
	}
	if env.String("APP_ENV", "production") == "local" {
		if problem, ok := steam.ParseProblem(env.String("DOTP_SIMULATE_PROBLEM", "")); ok {
			browser = steam.Simulated{Problem: problem}
		}
	}

	services := Services{Steam: browser}
	if env.String("APP_ENV", "production") != "testing" {
		services.Characters = characters.New()
	}

	return services
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
