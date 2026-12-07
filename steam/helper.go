package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

// Connecting to Steam as the game makes Steam treat the game as running: it
// shows Stop instead of Play and tells friends you're playing. So each query
// runs in a short-lived copy of the executable that connects, asks, and exits,
// holding the connection for a fraction of a second rather than the app's lifetime...
const helperArg = "__dotp-steam-lobbies"

// helperEnv marks a helper process; one never starts another, so a mistake
// (such as running under a binary that ignores helperArg) can't chain...
const helperEnv = "DOTP_STEAM_HELPER"

// RunHelperIfRequested answers one query and exits when this process was
// started as a helper. Call it first in main, before anything else starts.
func RunHelperIfRequested() {
	if len(os.Args) < 3 || os.Args[1] != helperArg {
		return
	}

	appID, _ := strconv.Atoi(os.Args[2])
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	client := NewClient(appID)
	lobbies, err := client.Lobbies(ctx)
	client.Close()
	cancel()

	var result helperResult
	if err != nil {
		result.Error = &helperError{Message: err.Error()}
		var known *Error
		if errors.As(err, &known) {
			result.Error.Problem = known.Problem
			result.Error.Message = known.Err.Error()
		}
	} else {
		result.Lobbies = lobbies
	}

	json.NewEncoder(os.Stdout).Encode(result)
	os.Exit(0)
}

type helperResult struct {
	Lobbies []RawLobby   `json:"lobbies"`
	Error   *helperError `json:"error,omitempty"`
}

type helperError struct {
	Problem Problem `json:"problem"`
	Message string  `json:"message"`
}

// Helper is the Browser the app uses: every call runs one helper process.
type Helper struct {
	appID int
	mu    sync.Mutex
}

func NewHelper(appID int) *Helper {
	return &Helper{appID: appID}
}

func (h *Helper) Lobbies(ctx context.Context) ([]RawLobby, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if os.Getenv(helperEnv) != "" {
		return nil, errors.New("steam: a lobby query helper can't start another")
	}

	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("steam: finding the app's executable: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, helperArg, strconv.Itoa(h.appID))
	cmd.Env = append(os.Environ(), helperEnv+"=1")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("steam: the lobby query didn't finish: %w", err)
	}

	var result helperResult
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("steam: reading the lobby query's answer: %w", err)
	}
	if result.Error != nil {
		if result.Error.Problem != 0 {
			return nil, &Error{Problem: result.Error.Problem, Err: errors.New(result.Error.Message)}
		}
		return nil, errors.New(result.Error.Message)
	}

	return result.Lobbies, nil
}
