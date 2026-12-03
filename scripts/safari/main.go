// Command safari runs the parts' cases in Safari, on this Mac's host, apart from the gate:
//
//	go run ./scripts/safari
//
// One package at a time: safaridriver drives one Safari on the host (internal/probe's lock).
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/at-least/ciderui/internal/kit"
)

const safariEnv = "CIDERUI_SAFARI"

// @invariant: the round's command: one package at a time, since safaridriver drives one Safari on the host
var round = []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/..."}

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/safari")
		os.Exit(2)
	}
	cmd := exec.Command(round[0], round[1:]...)
	cmd.Dir = kit.Root
	cmd.Env = append(os.Environ(), safariEnv+"=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
