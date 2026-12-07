//go:build !windows && !linux

package characters

import (
	"context"
	"errors"
)

func New() Source {
	return unsupported{}
}

type unsupported struct{}

func (unsupported) Players(context.Context) ([]Player, error) {
	return nil, errors.New("characters: not supported on this platform")
}
