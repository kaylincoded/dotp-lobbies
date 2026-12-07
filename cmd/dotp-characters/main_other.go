//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "dotp-characters is a Windows program; the Linux app runs it inside the game's Wine prefix")
	os.Exit(1)
}
