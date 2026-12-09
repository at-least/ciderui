// Package probecmd is what every reference probe command does around its browser: its claim lines, closing what
// it opened, and its exit code.
package probecmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/at-least/ciderui/internal/probe"
)

// Claim is one line a command prints: its text and whether it held
type Claim struct {
	Text string
	OK   bool
}

// Lines is a line a claim, "ok   <text>" or "FAIL <text>" after indent, and whether every claim held
func Lines(indent string, claims []Claim) (string, bool) {
	var lines strings.Builder
	held := true
	for _, claim := range claims {
		mark := "ok  "
		if !claim.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(&lines, "%s%s %s\n", indent, mark, claim.Text)
		held = held && claim.OK
	}
	return lines.String(), held
}

// CloseAfter closes closer and gives err joined with the closing's error: neither is lost
func CloseAfter(err error, closer io.Closer) error {
	return errors.Join(err, closer.Close())
}

// Finish prints err to stderr and gives the command's exit code: 2 for no browser named, 1 for another error or a
// claim that failed, else 0
func Finish(held bool, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			return 2
		}
		return 1
	}
	if !held {
		return 1
	}
	return 0
}
