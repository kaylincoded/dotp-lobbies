package steam

// Problem says why Steam couldn't be reached, so the page can tell the user
// what to do instead of showing a raw error...
type Problem int

const (
	GameNotInstalled Problem = iota + 1
	SteamNotRunning
	SteamUnavailable
	LibraryUnavailable
	// SteamUnsupported means a Steam update moved what connection.go relies on.
	SteamUnsupported
)

type Error struct {
	Problem Problem
	Err     error
}

func (e *Error) Error() string {
	return "steam: " + e.Problem.Title() + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (p Problem) Title() string {
	switch p {
	case GameNotInstalled:
		return "Dawson Oaks Trailer Park isn't installed"
	case SteamNotRunning:
		return "Steam isn't running"
	case LibraryUnavailable:
		return "Steam's library couldn't be loaded"
	case SteamUnsupported:
		return "This version of Steam isn't supported yet"
	default:
		return "Steam isn't ready"
	}
}

func (p Problem) Hint() string {
	switch p {
	case GameNotInstalled:
		return "Install the game from your Steam library, then refresh."
	case SteamNotRunning:
		return "Start Steam and sign in, then refresh."
	case LibraryUnavailable:
		return "Reinstall the app, or verify the game's files in Steam, then refresh."
	case SteamUnsupported:
		return "Update Dawson Oaks Lobbies, then refresh."
	default:
		return "Make sure Steam is open and you're signed in, then refresh."
	}
}
