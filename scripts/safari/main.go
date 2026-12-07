// Command safari runs the parts' cases in Safari, on this Mac's host, apart from the gate:
//
//	go run ./scripts/safari [<package>...]
//
// With no package, every part (./components/...). One package at a time: safaridriver drives
// one Safari on the host (internal/probe's lock). Under UPDATE_GOLDEN=1 the packages are recorded,
// then verified against what was just recorded.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/records"
)

// the round's command: -count=1 (no passed result from a cache that knows nothing of the browser),
// the browser tag (the cases are tagged) and -v (a passed package's printed counts are dropped without it);
// -p 1 (the command's doc: one Safari on the host)
var roundFlags = []string{"test", "-count=1", "-tags", "browser", "-p", "1", "-v"}

var everyPart = []string{"./components/..."}

func round(packages []string) []string {
	if len(packages) == 0 {
		packages = everyPart
	}
	return append(append([]string{"go"}, roundFlags...), packages...)
}

type pass struct {
	name string
	env  []string
}

// a recording is one command: its packages recorded, then verified with the variable gone, so a
// record that Safari does not read the same twice fails the run that wrote it. Each pass's environment is the
// caller's less UPDATE_GOLDEN, which the recording pass alone gets back
func passes(recording bool, environ []string) []pass {
	env := []string{}
	for _, entry := range environ {
		if !strings.HasPrefix(entry, records.UpdateEnv+"=") {
			env = append(env, entry)
		}
	}
	env = append(env, records.SafariEnv+"=1")
	verify := pass{name: "verify", env: env}
	if !recording {
		return []pass{verify}
	}
	record := pass{name: "record", env: append(append([]string{}, env...), records.UpdateEnv+"=1")}
	return []pass{record, verify}
}

func main() {
	recording, err := records.Recording(os.Getenv(records.UpdateEnv), records.SafariRecord+" [<package>...]")
	if err != nil {
		fmt.Fprintln(os.Stderr, "safari:", err)
		os.Exit(2)
	}
	args := round(os.Args[1:])
	for _, each := range passes(recording, os.Environ()) {
		if recording {
			fmt.Println("safari:", each.name)
		}
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = kit.Root
		cmd.Env = each.env
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			var exited *exec.ExitError
			if !errors.As(err, &exited) {
				fmt.Fprintln(os.Stderr, "safari:", err)
			}
			if recording {
				fmt.Fprintf(os.Stderr, "safari: %s failed\n", each.name)
			}
			os.Exit(1)
		}
	}
}
