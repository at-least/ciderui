// Command gate is the repository's gate: the checks that open no browser, on this
// machine, then the browser tests in the test image (scripts/docker).
//
//	go run ./scripts/gate
//
// run the browser half only after fast host checks pass.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/records"
)

// os/exec copies non-*os.File Stdout and Stderr on separate goroutines, so a
// shared buffer without a lock races and loses output
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/gate")
		os.Exit(2)
	}
	// scripts/docker forwards UPDATE_GOLDEN into the container, where a gate run
	// would overwrite every golden.json and pictures.json instead of checking them
	if os.Getenv(records.UpdateEnv) != "" {
		fmt.Fprintln(os.Stderr, "gate: "+records.UpdateEnv+" is refused: gate verifies records; re-record a package with "+records.ChromiumRecord+" <package>")
		os.Exit(2)
	}
	// scripts/docker builds the image with Google Chrome too under CIDERUI_CHROME=1, for a
	// probe of a page Playwright's Chromium cannot play; the gate's tests would run in an image
	// no record was made in
	if os.Getenv("CIDERUI_CHROME") != "" {
		fmt.Fprintln(os.Stderr, "gate: CIDERUI_CHROME is refused: the gate verifies records made in test/Dockerfile's image; CIDERUI_CHROME=1 is for a probe of a page Playwright's Chromium cannot play: CIDERUI_CHROME=1 go run ./scripts/docker go run ./reference/<site>")
		os.Exit(2)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	pinned.Tools = pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	if err := host(); err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	fmt.Println("gate: dist written; lucide.go, golangci-lint, ciderui check and tests clean")
	os.Exit(browser())
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = kit.Root
	var stdout bytes.Buffer
	var both lockedBuffer
	cmd.Stdout, cmd.Stderr = io.MultiWriter(&stdout, &both), &both
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, both.String())
	}
	return stdout.String(), nil
}

// a part's button class is a compile error, not a string: btn.go alone writes it.
var (
	ownButton    = regexp.MustCompile(`(^|/)btn\.go$`)
	buttonClass  = regexp.MustCompile(`"cui-(console-)?btn[" ]`)
	statementsOf = []string{"go/site", "go/console"}
)

func host() error {
	if _, err := run("go", "run", "./scripts/build-lucide", "--check"); err != nil {
		return err
	}
	// dist/ is regenerated rather than checked so CSS edits need only one gate run.
	if err := kit.WriteAll(); err != nil {
		return fmt.Errorf("dist: %w", err)
	}
	unformatted, err := run("go", "tool", "golangci-lint", "fmt", "--diff")
	if err != nil {
		return err
	}
	if strings.TrimSpace(unformatted) != "" {
		return fmt.Errorf("not formatted (go tool golangci-lint fmt):\n%s", unformatted)
	}
	if _, lintErr := run("go", "tool", "golangci-lint", "run", "./..."); lintErr != nil {
		return lintErr
	}
	// a part's field left out of a struct literal is a default nobody chose
	if _, checkErr := run("go", "run", "./go/cmd/ciderui", "check", "./..."); checkErr != nil {
		return checkErr
	}
	for _, dir := range statementsOf {
		entries, dirErr := os.ReadDir(filepath.Join(kit.Root, dir))
		if dirErr != nil {
			return dirErr
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			file := dir + "/" + entry.Name()
			if isButtonClassExempt(file) {
				continue
			}
			content, readErr := os.ReadFile(filepath.Join(kit.Root, file))
			if readErr != nil {
				return readErr
			}
			if buttonErr := checkButtonClass(file, content); buttonErr != nil {
				return buttonErr
			}
		}
	}
	// a part's every branch has a test: a new panic no test row names, or a new
	// branch no example draws, stops here
	tested, err := run("go", "test", "-count=1", "-cover", "./...")
	if err != nil {
		return err
	}
	return checkStatementCoverage(tested, statementsOf)
}

func isButtonClassExempt(file string) bool {
	return !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") || ownButton.MatchString(file)
}

func checkButtonClass(file string, content []byte) error {
	if isButtonClassExempt(file) {
		return nil
	}
	if buttonClass.Match(content) {
		return fmt.Errorf("%s writes a button's class: use its Btn type", file)
	}
	return nil
}

func checkStatementCoverage(testOutput string, packages []string) error {
	for _, pkg := range packages {
		var line string
		for candidate := range strings.SplitSeq(testOutput, "\n") {
			if fields := strings.Split(candidate, "\t"); len(fields) > 1 && fields[1] == "github.com/at-least/ciderui/"+pkg {
				line = candidate
			}
		}
		if !strings.Contains(line, "coverage: 100.0% of statements") {
			return fmt.Errorf("a statement of %s no test runs (go test -coverprofile): %s", pkg, line)
		}
	}
	return nil
}

func browser() int {
	started := time.Now()
	cmd := exec.Command("go", "run", "./scripts/docker")
	cmd.Dir = kit.Root
	cmd.Stderr = os.Stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		return 1
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		return 1
	}
	stdout, stderr, code := summarizeBrowser(pipe, func(line string) { fmt.Println(line) }, cmd.Wait, func() time.Duration { return time.Since(started) })
	if stdout != "" {
		fmt.Print(stdout)
	}
	if stderr != "" {
		fmt.Fprint(os.Stderr, stderr)
	}
	return code
}

// a passed package's line is dropped and a failed one's output printed whole:
// the last line names every failed package, the one a reader of the tail sees, with go test's
// exit error beside them
func summarizeBrowser(pipe io.Reader, onLine func(string), wait func() error, elapsed func() time.Duration) (stdout, stderr string, code int) {
	passed, failed := 0, []string{}
	lines := bufio.NewScanner(pipe)
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		line := lines.Text()
		switch {
		case strings.HasPrefix(line, "ok  \t"):
			passed++
			continue
		case strings.HasPrefix(line, "?   \t"):
			continue
		case strings.HasPrefix(line, "FAIL\t"):
			if fields := strings.Fields(line); len(fields) > 1 {
				failed = append(failed, fields[1])
			}
		}
		onLine(line)
	}
	if err := lines.Err(); err != nil {
		var errs []string
		errs = append(errs, fmt.Sprintln("gate:", err))
		if _, copyErr := io.Copy(io.Discard, pipe); copyErr != nil {
			errs = append(errs, fmt.Sprintln("gate:", copyErr))
		}
		if waitErr := wait(); waitErr != nil {
			errs = append(errs, fmt.Sprintln("gate:", waitErr))
		}
		return "", strings.Join(errs, ""), 1
	}
	err := wait()
	seconds := int(elapsed().Seconds())
	if len(failed) > 0 {
		return "", fmt.Sprintf("gate: %d browser packages passed, failed: %s, in %ds (%v)\n", passed, strings.Join(failed, " "), seconds, err), 1
	}
	if err != nil {
		return "", fmt.Sprintf("gate: browser failed in %ds (%v)\n", seconds, err), 1
	}
	return fmt.Sprintf("gate: %d browser packages passed in %ds\n", passed, seconds), "", 0
}
