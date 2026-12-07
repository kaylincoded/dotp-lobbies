package steam

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
)

// The game is Windows-only and runs under Proton here, so it has no Linux
// Steamworks library of its own; the release carries Valve's redistributable...
//
//go:embed libsteam_api.so
var bundledLibrary []byte

func openLibrary() (uintptr, error) {
	path := libraryOverride()
	if path == "" {
		var err error
		if path, err = unpackBundledLibrary(); err != nil {
			return 0, err
		}
	}

	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, fmt.Errorf("steam: loading %s: %w", path, err)
	}

	return handle, nil
}

// openClientLibrary loads Steam's own library from where the Steam client
// installs it for steam_api to find.
func openClientLibrary() (uintptr, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return 0, fmt.Errorf("steam: finding the home directory: %w", err)
	}

	path := filepath.Join(home, ".steam", "sdk64", "steamclient.so")
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return 0, fmt.Errorf("steam: loading %s: %w", path, err)
	}

	return handle, nil
}

func lookup(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}

func unpackBundledLibrary() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("steam: finding the cache directory: %w", err)
	}

	dir := filepath.Join(cache, "dotp-lobbies")
	path := filepath.Join(dir, "libsteam_api.so")
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, bundledLibrary) {
		return path, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("steam: creating %s: %w", dir, err)
	}

	temp, err := os.CreateTemp(dir, "libsteam_api-*.so")
	if err != nil {
		return "", fmt.Errorf("steam: unpacking the Steamworks library: %w", err)
	}
	defer os.Remove(temp.Name())

	if _, err := temp.Write(bundledLibrary); err != nil {
		temp.Close()
		return "", fmt.Errorf("steam: unpacking the Steamworks library: %w", err)
	}
	if err := temp.Close(); err != nil {
		return "", fmt.Errorf("steam: unpacking the Steamworks library: %w", err)
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return "", fmt.Errorf("steam: unpacking the Steamworks library: %w", err)
	}

	return path, nil
}
