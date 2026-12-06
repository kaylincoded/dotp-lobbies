package feature_test

import (
	"path/filepath"
	"testing"

	"app/preferences"
	"app/services"
	"app/tests"
)

func TestPreferencesAreUnavailableInTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("preferences", nil)
	client.PutJSON("/preferences", map[string]any{"autoRefresh": true}).AssertNotFound()
}

func TestTheDesktopAppRemembersPreferences(t *testing.T) {
	client := tests.New(t)
	store := preferences.NewFile(filepath.Join(t.TempDir(), "preferences.json"))
	services.From(client.Context()).Preferences = store

	client.Get("/").AssertOK().AssertProp("preferences.autoRefresh", false)

	client.PutJSON("/preferences", map[string]any{
		"autoRefresh": true,
		"watching":    map[string]string{"76561198000000010": "PorchLightPete"},
	}).AssertNoContent()

	client.Get("/").
		AssertOK().
		AssertProp("preferences.autoRefresh", true).
		AssertProp("preferences.watching.76561198000000010", "PorchLightPete")
}
