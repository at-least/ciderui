// Command safari runs the parts' cases in Safari, on this Mac's host, apart from the gate:
//
//	go run ./scripts/safari [<package>...]
//
// With no package, every part (./components/...); a new part's record is made and verified
// for its package alone (CLAUDE.md's commands). One package at a time: safaridriver drives
// one Safari on the host (internal/probe's lock).
package main

import (
	"os"
	"os/exec"

	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
)

// @invariant: the round's command: one package at a time, since safaridriver drives one Safari on the host;
// -count=1 (no passed result from a cache that knows nothing of the browser), the browser tag (the cases
// are tagged) and -v (a passed package's printed counts are dropped without it)
var roundFlags = []string{"test", "-count=1", "-tags", "browser", "-p", "1", "-v"}

// @invariant: the round's packages: every part unless packages are named
var everyPart = []string{"./components/..."}

func round(packages []string) []string {
	if len(packages) == 0 {
		packages = everyPart
	}
	return append(append([]string{"go"}, roundFlags...), packages...)
}

func main() {
	args := round(os.Args[1:])
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = kit.Root
	cmd.Env = append(os.Environ(), harness.SafariEnv+"=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
