// Package public embeds the built frontend and static files so the desktop
// app ships as one executable. Build the frontend (npm run build) first.
package public

import "embed"

//go:embed all:build images favicon.ico
var Files embed.FS
