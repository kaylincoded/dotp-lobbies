package steam

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const gameFolder = "Dawson Oaks Trailer Park"

// openLibrary loads the steam_api64.dll that ships with the user's own copy of
// the game, so this app redistributes nothing of Valve's on Windows. A copy
// beside the executable takes precedence, for portable setups...
func openLibrary() (uintptr, error) {
	path := libraryOverride()
	if path == "" {
		path = besideExecutable()
	}
	if path == "" {
		var err error
		if path, err = findGameLibrary(); err != nil {
			return 0, err
		}
	}

	handle, err := syscall.LoadLibrary(path)
	if err != nil {
		return 0, fmt.Errorf("steam: loading %s: %w", path, err)
	}

	return uintptr(handle), nil
}

// openClientLibrary loads Steam's own library. Its dependencies sit beside it
// in Steam's folder, which the altered search path makes Windows look in.
func openClientLibrary() (uintptr, error) {
	path := filepath.Join(steamRoot(), "steamclient64.dll")
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH)
	if err != nil {
		return 0, fmt.Errorf("steam: loading %s: %w", path, err)
	}

	return uintptr(handle), nil
}

func besideExecutable() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}

	candidate := filepath.Join(filepath.Dir(exe), "steam_api64.dll")
	if _, err := os.Stat(candidate); err != nil {
		return ""
	}

	return candidate
}

func lookup(handle uintptr, name string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(handle), name)
}

func findGameLibrary() (string, error) {
	for _, library := range steamLibraries() {
		data := filepath.Join(library, "steamapps", "common", gameFolder, gameFolder+"_Data", "Plugins")
		for _, candidate := range []string{
			filepath.Join(data, "x86_64", "steam_api64.dll"),
			filepath.Join(data, "steam_api64.dll"),
		} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}
	}

	return "", &Error{Problem: GameNotInstalled, Err: errors.New("steam_api64.dll wasn't found in any Steam library")}
}

var libraryPath = regexp.MustCompile(`"path"\s+"([^"]+)"`)

func steamLibraries() []string {
	root := steamRoot()
	libraries := []string{root}

	vdf, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
	if err != nil {
		return libraries
	}

	for _, match := range libraryPath.FindAllStringSubmatch(string(vdf), -1) {
		path := filepath.Clean(strings.ReplaceAll(match[1], `\\`, `\`))
		if !strings.EqualFold(path, root) {
			libraries = append(libraries, path)
		}
	}

	return libraries
}

func steamRoot() string {
	keys := []struct {
		root  registry.Key
		path  string
		value string
	}{
		{registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"},
	}

	for _, k := range keys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		value, _, err := key.GetStringValue(k.value)
		key.Close()
		if err == nil && value != "" {
			return filepath.Clean(value)
		}
	}

	return filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam")
}
