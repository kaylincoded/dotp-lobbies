// Package updates lets the page ask the desktop app to check for a newer
// release. The browser build has no checker.
package updates

import "context"

type Status string

const (
	UpToDate  Status = "up-to-date"
	Available Status = "available"
	// Managed means a package manager or a development build owns updates.
	Managed Status = "managed"
)

type Result struct {
	Status  Status `json:"status"`
	Version string `json:"version,omitempty"`
}

type Checker interface {
	Version() string
	Check(ctx context.Context) (Result, error)
}
