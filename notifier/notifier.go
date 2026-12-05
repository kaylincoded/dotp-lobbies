// Package notifier delivers desktop notifications. The browser build has
// none and the page uses the Web Notifications API instead; the desktop app
// installs a native one at startup.
package notifier

import "context"

type Notification struct {
	ID    string
	Title string
	Body  string
	// URL is opened when the notification is clicked.
	URL string
}

type Notifier interface {
	Notify(ctx context.Context, n Notification) error
}
