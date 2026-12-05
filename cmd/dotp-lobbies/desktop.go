package main

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"app/notifier"
	"app/updates"
)

type desktopNotifier struct{}

func (desktopNotifier) Notify(_ context.Context, n notifier.Notification) error {
	note := mygo.NewNotification(mygo.NotificationOptions{ID: n.ID, Title: n.Title, Body: n.Body})
	note.OnClick(func() {
		if n.URL != "" {
			go mygo.Shell.OpenExternal(n.URL)
		}
	})

	return note.Show()
}

// showTestNotification checks that notifications reach the desktop, for
// troubleshooting: run the app with --test-notification...
func showTestNotification(window *mygo.Window) {
	note := mygo.NewNotification(mygo.NotificationOptions{
		ID:    "dotp-test",
		Title: "Notifications are working",
		Body:  "You'll get one like this when a watched lobby opens. Click to open " + title + ".",
	})
	note.OnClick(func() {
		window.Restore()
		window.Focus()
	})
	err := note.Show()
	if err != nil {
		log.Printf("test notification: %v", err)
	}

	result := mygo.MessageOptions{
		Parent:  window,
		Title:   "Test notification",
		Message: "Windows accepted the test notification.",
		Detail:  "If you didn't see it, notifications are being hidden by the system: check Settings > System > Notifications, and Focus Assist or Do Not Disturb.",
	}
	if err != nil {
		result.Type = mygo.MessageError
		result.Message = "The test notification couldn't be shown."
		result.Detail = err.Error()
	}
	mygo.Dialog.Message(result)
}

// desktopUpdates checks GitHub releases through MyGo's updater and offers a
// newer version in a native dialog. Package-manager installs and development
// builds report updates as managed...
type desktopUpdates struct {
	window   atomic.Pointer[mygo.Window]
	offering atomic.Bool
}

func (d *desktopUpdates) Version() string {
	return mygo.App.Version()
}

func (d *desktopUpdates) Check(ctx context.Context) (updates.Result, error) {
	if !mygo.Updater.Enabled() {
		return updates.Result{Status: updates.Managed}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	update, err := mygo.Updater.Check(ctx)
	if err != nil {
		return updates.Result{}, fmt.Errorf("checking for updates: %w", err)
	}
	if update == nil {
		return updates.Result{Status: updates.UpToDate}, nil
	}

	go d.offer(update)

	return updates.Result{Status: updates.Available, Version: update.Version}, nil
}

// offer shows one update dialog at a time, even if checks overlap...
func (d *desktopUpdates) offer(update *mygo.Update) {
	if !d.offering.CompareAndSwap(false, true) {
		return
	}
	defer d.offering.Store(false)

	window := d.window.Load()
	choice, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:  window,
		Title:   "Update available",
		Message: title + " " + update.Version + " is available.",
		Detail:  update.Notes,
		Buttons: []string{"Install and Restart", "Later"},
	})
	if err != nil || choice.Button != 0 {
		return
	}

	if err := update.Install(context.Background(), nil); err != nil {
		log.Printf("installing update %s: %v", update.Version, err)
		mygo.Dialog.Message(mygo.MessageOptions{
			Parent:  window,
			Type:    mygo.MessageError,
			Title:   "Update failed",
			Message: "The update couldn't be installed.",
			Detail:  err.Error(),
		})
		return
	}

	mygo.App.Relaunch()
}
