package steam

import (
	"context"
	"errors"
)

// Simulated always fails with one Problem, for previewing the error states
// during development without breaking Steam...
type Simulated struct {
	Problem Problem
}

func (s Simulated) Lobbies(context.Context) ([]RawLobby, error) {
	return nil, &Error{Problem: s.Problem, Err: errors.New("simulated with DOTP_SIMULATE_PROBLEM")}
}

func ParseProblem(name string) (Problem, bool) {
	switch name {
	case "game-not-installed":
		return GameNotInstalled, true
	case "steam-not-running":
		return SteamNotRunning, true
	case "steam-unavailable":
		return SteamUnavailable, true
	case "library-unavailable":
		return LibraryUnavailable, true
	case "steam-unsupported":
		return SteamUnsupported, true
	default:
		return 0, false
	}
}
