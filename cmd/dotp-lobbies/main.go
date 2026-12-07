// Command dotp-lobbies is the desktop app: the lobby browser in a native
// window, with the Laravel server running inside the same process.
package main

import (
	"context"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"

	"app/steam"
)

const title = "Dawson Oaks Lobbies"

func main() {
	// A Steam query helper answers and exits before the app takes its single-instance lock...
	steam.RunHelperIfRequested()

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	closeLog := logToFile()
	defer closeLog()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server, err := startServer(ctx)
	if err != nil {
		log.Fatal(err)
	}

	var window *mygo.Window
	// A second launch hands its arguments here and exits, so flags must work on the running copy too...
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		if window == nil {
			return
		}
		window.Restore()
		window.Focus()
		if slices.Contains(args, "--test-notification") {
			go showTestNotification(window)
		}
	})

	mygo.App.WhenReady(func() {
		width, height := initialSize()
		window = mygo.NewWindow(mygo.WindowOptions{
			Title:           title,
			URL:             server.URL,
			Width:           width,
			Height:          height,
			MinWidth:        720,
			MinHeight:       560,
			StateKey:        "main",
			BackgroundColor: "#20140c",
		})
		keepLinksOutside(window, server.URL)

		if slices.Contains(os.Args[1:], "--test-notification") {
			go showTestNotification(window)
		}
		server.Updates.window.Store(window)
		go func() {
			if _, err := server.Updates.Check(ctx); err != nil {
				log.Printf("launch update check: %v", err)
			}
		}()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// keepLinksOutside sends steam:// join links and Steam profiles to the
// system, so only the app's own pages load in its window...
func keepLinksOutside(window *mygo.Window, home string) {
	origin, _ := url.Parse(home)

	window.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		u, err := url.Parse(e.URL)
		if err != nil || u.Host == origin.Host {
			return
		}

		e.PreventDefault()
		if e.UserInitiated || u.Scheme == "steam" {
			go mygo.Shell.OpenExternal(e.URL)
		}
	})

	window.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		if req.UserInitiated {
			go mygo.Shell.OpenExternal(req.URL)
		}

		return nil
	})
}

// logToFile keeps a log in the app's logs directory, since a Windows GUI app
// has no console to write to...
func logToFile() (closeLog func()) {
	dir, err := mygo.App.Path(mygo.PathLogs)
	if err != nil {
		return func() {}
	}

	file, err := os.OpenFile(filepath.Join(dir, "dotp-lobbies.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return func() {}
	}

	log.SetOutput(io.MultiWriter(os.Stderr, file))

	return func() { file.Close() }
}

// initialSize fits the first window on the display the cursor is on: on a
// small or highly scaled screen a fixed size would push the title bar off it...
func initialSize() (width, height int) {
	width, height = 1200, 980

	area := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).WorkArea
	if area.Width > 0 && area.Height > 0 {
		width = min(width, area.Width*92/100)
		height = min(height, area.Height*92/100)
	}

	return width, height
}
