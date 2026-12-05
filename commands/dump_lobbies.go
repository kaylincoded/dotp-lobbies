package commands

import (
	"context"
	"maps"
	"slices"

	"go.laravel.com/console"

	"app/services"
)

// DumpLobbies prints every public lobby with its raw Steam lobby data.
type DumpLobbies struct{}

func (*DumpLobbies) Name() string        { return "lobbies:dump" }
func (*DumpLobbies) Description() string { return "Print raw Steam lobby data for every listed lobby" }

func (*DumpLobbies) Run(ctx context.Context, c *console.Console) error {
	lobbies, err := services.From(ctx).Steam.Lobbies(ctx)
	if err != nil {
		return err
	}

	c.Linef("%d lobbies", len(lobbies))
	for _, lobby := range lobbies {
		c.Linef("%d owner=%q members=%d/%d", lobby.ID, lobby.OwnerName, lobby.Members, lobby.MaxMembers)
		if lobby.You != nil {
			c.Linef("    you %d %q", lobby.You.ID, lobby.You.Name)
		}
		for _, friend := range lobby.Friends {
			c.Linef("    friend %d %q", friend.ID, friend.Name)
		}
		for _, key := range slices.Sorted(maps.Keys(lobby.Data)) {
			c.Linef("    %s = %q", key, lobby.Data[key])
		}
	}

	return nil
}
