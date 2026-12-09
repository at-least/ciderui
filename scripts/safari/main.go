package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/records"
)

// -count=1: go test's cache knows nothing of the browser; -json: a passed package's printed counts are dropped
// without it, and summarize tells a failed case's output from a passed one's by it; -p 1: safaridriver drives one
// Safari on the host (internal/probe's lock)
var roundFlags = []string{"test", "-count=1", "-tags", "browser", "-p", "1", "-json"}

func round(packages []string) []string {
	return append(append([]string{"go"}, roundFlags...), packages...)
}

type pass struct {
	name string
	env  []string
}

// a recording is verified with the variable gone, so a record that Safari does not read the same twice fails the
// run that wrote it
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
	repo, err := kit.FindRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "safari:", err)
		os.Exit(1)
	}
	packages := os.Args[1:]
	if len(packages) == 0 {
		packages = []string{"./components/..."} // no package named: every part
	}
	args := round(packages)
	for _, each := range passes(recording, os.Environ()) {
		if recording {
			fmt.Println("safari:", each.name)
		}
		started := time.Now()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = repo.Root
		cmd.Env = each.env
		cmd.Stderr = os.Stderr
		events, pipeErr := cmd.StdoutPipe()
		if pipeErr != nil {
			fmt.Fprintln(os.Stderr, "safari:", pipeErr)
			os.Exit(1)
		}
		if startErr := cmd.Start(); startErr != nil {
			fmt.Fprintln(os.Stderr, "safari:", startErr)
			os.Exit(1)
		}
		passed, failed, readErr := summarize(events, os.Stdout)
		if readErr != nil {
			fmt.Fprintln(os.Stderr, "safari:", readErr)
			os.Exit(1)
		}
		waitErr := cmd.Wait()
		line := passLine(each.name, passed, failed, time.Since(started))
		if waitErr != nil || len(failed) > 0 {
			fmt.Fprint(os.Stderr, line)
			os.Exit(1)
		}
		fmt.Print(line)
	}
}

// one event of go test -json (cmd/test2json's TestEvent)
type testEvent struct {
	Action  string
	Package string
	Test    string
	Output  string
}

const modulePrefix = "github.com/at-least/ciderui/"

// summarize prints what a reader of a round needs of go test -json's events: a failed case's output and a failed
// package's own, the round's own lines of a passed package ("safari: …", the counts left to Chromium), and any
// line that is no event as it came. It returns how many packages passed and the ones that failed.
func summarize(events io.Reader, out io.Writer) (passed int, failed []string, err error) {
	held := map[[2]string][]string{}
	lines := bufio.NewScanner(events)
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		var event testEvent
		if json.Unmarshal(lines.Bytes(), &event) != nil || event.Action == "" {
			if _, err := fmt.Fprintln(out, lines.Text()); err != nil {
				return 0, nil, err
			}
			continue
		}
		key := [2]string{event.Package, event.Test}
		switch event.Action {
		case "output":
			if strings.HasPrefix(event.Output, "safari: ") {
				if _, err := io.WriteString(out, event.Output); err != nil {
					return 0, nil, err
				}
				continue
			}
			held[key] = append(held[key], event.Output)
		case "pass", "skip":
			delete(held, key)
			if event.Test == "" && event.Action == "pass" {
				passed++
			}
		case "fail":
			if _, err := io.WriteString(out, strings.Join(held[key], "")); err != nil {
				return 0, nil, err
			}
			delete(held, key)
			if event.Test == "" {
				failed = append(failed, strings.TrimPrefix(event.Package, modulePrefix))
			}
		}
	}
	return passed, failed, lines.Err()
}

func passLine(name string, passed int, failed []string, elapsed time.Duration) string {
	seconds := int(elapsed.Seconds())
	if len(failed) > 0 {
		return fmt.Sprintf("safari: %s: %d packages passed, failed: %s, in %ds\n", name, passed, strings.Join(failed, " "), seconds)
	}
	return fmt.Sprintf("safari: %s: %d packages passed in %ds\n", name, passed, seconds)
}
