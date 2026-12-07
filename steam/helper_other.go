//go:build !windows

package steam

import "os/exec"

func hideWindow(*exec.Cmd) {}
