// Command dotp-characters prints the players of the match you're in, read
// from the running game. The Linux app runs it inside the game's Wine prefix.
package main

import (
	"context"
	"os"
	"time"

	"app/characters"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	players, err := characters.Local{}.Players(ctx)
	characters.WriteResult(os.Stdout, players, err)
}
