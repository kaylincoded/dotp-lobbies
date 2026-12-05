package feature_test

import (
	"context"
	"testing"

	"app/notifier"
	"app/services"
	"app/tests"
	"app/updates"
)

type fakeNotifier struct {
	sent []notifier.Notification
}

func (f *fakeNotifier) Notify(_ context.Context, n notifier.Notification) error {
	f.sent = append(f.sent, n)
	return nil
}

func TestNotificationsAreUnavailableInTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/notifications", map[string]string{"title": "PorchLightPete's lobby is joinable"}).AssertNotFound()
}

func TestTheDesktopAppSendsANativeNotification(t *testing.T) {
	client := tests.New(t)
	sent := &fakeNotifier{}
	services.From(client.Context()).Notifier = sent

	client.PostJSON("/notifications", map[string]string{
		"id":    "dotp-76561198000000010",
		"title": "PorchLightPete's lobby is joinable",
		"body":  "4/12 players",
		"url":   "steam://joinlobby/3640200/1/2",
	}).AssertNoContent()

	if len(sent.sent) != 1 || sent.sent[0].URL != "steam://joinlobby/3640200/1/2" {
		t.Fatalf("sent = %+v", sent.sent)
	}
}

func TestNotificationsOnlyOpenSteamJoinLinks(t *testing.T) {
	client := tests.New(t)
	sent := &fakeNotifier{}
	services.From(client.Context()).Notifier = sent

	client.PostJSON("/notifications", map[string]string{
		"title": "Lobby",
		"url":   "https://example.com",
	}).AssertUnprocessable()

	if len(sent.sent) != 0 {
		t.Fatalf("sent = %+v", sent.sent)
	}
}

type fakeUpdates struct{ result updates.Result }

func (fakeUpdates) Version() string { return "0.1.0" }

func (f fakeUpdates) Check(context.Context) (updates.Result, error) { return f.result, nil }

func TestUpdateChecksAreUnavailableInTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/update-checks", map[string]string{}).AssertNotFound()
	client.Get("/").AssertOK().AssertProp("version", "")
}

func TestTheDesktopAppChecksForUpdates(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Updates = fakeUpdates{result: updates.Result{Status: updates.Available, Version: "0.2.0"}}

	client.Get("/").AssertOK().AssertProp("version", "0.1.0")
	client.PostJSON("/update-checks", map[string]string{}).AssertOK().AssertJSONPath("status", "available").AssertJSONPath("version", "0.2.0")
}
