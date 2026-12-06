package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/crypt"

	"github.com/egoist/mygo"

	"app/bootstrap"
	"app/preferences"
	"app/public"
	"app/services"
)

type server struct {
	URL     string
	Updates *desktopUpdates
}

// startServer runs the Laravel app on a free loopback port. Laravel reads
// public/ and storage/ from disk, so the embedded assets are unpacked into
// the app's cache directory first...
func startServer(ctx context.Context) (*server, error) {
	base, err := prepareBase()
	if err != nil {
		return nil, err
	}

	key, err := appKey()
	if err != nil {
		return nil, err
	}

	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, fmt.Errorf("finding the data directory: %w", err)
	}

	addr, err := freeLoopbackAddr()
	if err != nil {
		return nil, err
	}

	home := "http://" + addr
	for name, value := range map[string]string{
		"APP_NAME":         title,
		"APP_ENV":          "production",
		"APP_DEBUG":        "false",
		"APP_KEY":          key,
		"APP_URL":          home,
		"APP_BASE_PATH":    base,
		"LOG_CHANNEL":      "stderr",
		"DATABASE_URL":     "",
		"SESSION_DRIVER":   "cookie",
		"CACHE_STORE":      "memory",
		"QUEUE_CONNECTION": "sync",
		"INERTIA_SSR":      "false",
	} {
		os.Setenv(name, value)
	}

	// Laravel looks for .env in the working directory; the base has none...
	if err := os.Chdir(base); err != nil {
		return nil, err
	}

	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		return nil, fmt.Errorf("starting the lobby server: %w", err)
	}
	checker := &desktopUpdates{}
	shared := services.From(app.Context(ctx))
	shared.Notifier = desktopNotifier{}
	shared.Updates = checker
	shared.Preferences = preferences.NewFile(filepath.Join(dataDir, "preferences.json"))

	go func() {
		if err := app.Serve(ctx, addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("lobby server stopped: %v", err)
		}
	}()

	if err := waitUntilUp(home + "/up"); err != nil {
		return nil, err
	}

	return &server{URL: home + "/", Updates: checker}, nil
}

func prepareBase() (string, error) {
	cache, err := mygo.App.Path(mygo.PathCache)
	if err != nil {
		return "", fmt.Errorf("finding the cache directory: %w", err)
	}

	base := filepath.Join(cache, "server")
	publicDir := filepath.Join(base, "public")

	// Assets are content-hashed, but replace them wholesale so an update never serves stale files...
	if err := os.RemoveAll(publicDir); err != nil {
		return "", err
	}
	if err := os.CopyFS(publicDir, public.Files); err != nil {
		return "", fmt.Errorf("unpacking the app's files: %w", err)
	}

	for _, dir := range []string{"storage/app", "storage/framework", "storage/logs"} {
		if err := os.MkdirAll(filepath.Join(base, dir), 0o755); err != nil {
			return "", err
		}
	}

	return base, nil
}

// appKey keeps one encryption key per install for the session cookie...
func appKey() (string, error) {
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", fmt.Errorf("finding the data directory: %w", err)
	}

	path := filepath.Join(data, "app-key")
	if existing, err := os.ReadFile(path); err == nil && strings.HasPrefix(string(existing), "base64:") {
		return strings.TrimSpace(string(existing)), nil
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	key := crypt.GenerateKey(crypt.AES256CBC)
	if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("saving the app key: %w", err)
	}

	return key, nil
}

func freeLoopbackAddr() (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("finding a free port: %w", err)
	}
	defer listener.Close()

	return listener.Addr().String(), nil
}

func waitUntilUp(health string) error {
	client := http.Client{Timeout: time.Second}
	deadline := time.Now().Add(15 * time.Second)

	for time.Now().Before(deadline) {
		if res, err := client.Get(health); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}

	return errors.New("the lobby server didn't start within 15 seconds")
}
