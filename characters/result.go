package characters

import (
	"encoding/json"
	"errors"
	"io"
)

// result is what the reader command prints, so the Linux app can run it
// inside the game's Wine prefix and get typed errors back.
type result struct {
	Players []Player `json:"players"`
	Error   string   `json:"error,omitempty"`
	Kind    string   `json:"kind,omitempty"`
}

const (
	kindNotRunning  = "not-running"
	kindUnsupported = "unsupported"
)

// WriteResult prints the reader command's answer.
func WriteResult(w io.Writer, players []Player, err error) error {
	r := result{Players: players}
	if err != nil {
		r.Error = err.Error()
		switch {
		case errors.Is(err, ErrNotRunning):
			r.Kind = kindNotRunning
		case errors.Is(err, ErrUnsupportedBuild):
			r.Kind = kindUnsupported
		}
	}

	return json.NewEncoder(w).Encode(r)
}

func parseResult(out []byte) ([]Player, error) {
	var r result
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, err
	}

	switch {
	case r.Kind == kindNotRunning:
		return nil, ErrNotRunning
	case r.Kind == kindUnsupported:
		return nil, errors.Join(ErrUnsupportedBuild, errors.New(r.Error))
	case r.Error != "":
		return nil, errors.New(r.Error)
	}

	return r.Players, nil
}
