package characters

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed all:embedded
var embedded embed.FS

const readerName = "dotp-characters.exe"

// New finds the game under Proton and runs the Windows reader in its prefix.
func New() Source {
	return Wine{}
}

// Wine runs the bundled Windows reader with the same Wine build and prefix as
// the running game, so the game's own wineserver performs the reads.
type Wine struct{}

func (Wine) Players(ctx context.Context) ([]Player, error) {
	game, err := findWineGame()
	if err != nil {
		return nil, err
	}

	reader, err := unpackReader()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, game.wine, reader)
	cmd.Env = append(withoutWine(os.Environ()),
		"WINEPREFIX="+game.prefix,
		"WINEDEBUG=-all",
		"WINEDLLOVERRIDES=winemenubuilder.exe=d",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("characters: running the reader in the game's prefix: %w", err)
	}

	return parseResult(out)
}

type wineGame struct {
	wine   string
	prefix string
}

// findWineGame finds the game's process and the Wine build and prefix it runs
// with. A Wine process's exe is its preloader under <wine>/lib/wine/, and its
// environment names the prefix; neither needs ptrace access to read.
func findWineGame() (wineGame, error) {
	procs, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return wineGame{}, err
	}

	for _, proc := range procs {
		cmdline, err := os.ReadFile(filepath.Join(proc, "cmdline"))
		if err != nil {
			continue
		}
		first, _, _ := bytes.Cut(cmdline, []byte{0})
		if !strings.HasSuffix(strings.ReplaceAll(string(first), `\`, "/"), "/"+GameExe) {
			continue
		}

		exe, err := os.Readlink(filepath.Join(proc, "exe"))
		if err != nil {
			continue
		}
		root, _, found := strings.Cut(exe, "/lib/wine/")
		if !found {
			continue
		}
		wine := filepath.Join(root, "bin", "wine")
		if _, err := os.Stat(wine); err != nil {
			continue
		}

		prefix := environ(filepath.Join(proc, "environ"), "WINEPREFIX")
		if prefix == "" {
			continue
		}

		return wineGame{wine: wine, prefix: prefix}, nil
	}

	return wineGame{}, ErrNotRunning
}

func environ(path, name string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	for entry := range bytes.SplitSeq(data, []byte{0}) {
		if value, ok := bytes.CutPrefix(entry, []byte(name+"=")); ok {
			return string(value)
		}
	}

	return ""
}

// withoutWine drops Wine settings from the app's own environment, so only the
// game's prefix and Wine build apply.
func withoutWine(env []string) []string {
	kept := make([]string, 0, len(env))
	for _, entry := range env {
		if !strings.HasPrefix(entry, "WINE") {
			kept = append(kept, entry)
		}
	}

	return kept
}

func unpackReader() (string, error) {
	program, err := embedded.ReadFile("embedded/" + readerName)
	if err != nil {
		return "", errors.New("characters: this build doesn't include the game reader (run go generate ./characters)")
	}

	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("characters: finding the cache directory: %w", err)
	}

	dir := filepath.Join(cache, "dotp-lobbies")
	path := filepath.Join(dir, readerName)
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, program) {
		return path, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("characters: creating %s: %w", dir, err)
	}

	temp, err := os.CreateTemp(dir, "dotp-characters-*.exe")
	if err != nil {
		return "", fmt.Errorf("characters: unpacking the game reader: %w", err)
	}
	defer os.Remove(temp.Name())

	if _, err := temp.Write(program); err != nil {
		temp.Close()
		return "", fmt.Errorf("characters: unpacking the game reader: %w", err)
	}
	if err := temp.Close(); err != nil {
		return "", fmt.Errorf("characters: unpacking the game reader: %w", err)
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return "", fmt.Errorf("characters: unpacking the game reader: %w", err)
	}

	return path, nil
}
