package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/at-least/ciderui/internal/kit"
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
	hostStarted := time.Now()
	repo, err := kit.FindRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	// dist/, which the Go module embeds, is npm run dist's alone: written first, so the tests read the tree's CSS
	if _, err := run(repo.Root, "node", "scripts/dist.ts"); err != nil {
		fmt.Fprintln(os.Stderr, "gate: dist:", err)
		os.Exit(1)
	}
	if err := host(repo); err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	fmt.Print(hostSummary(time.Since(hostStarted)))
}

func hostSummary(elapsed time.Duration) string {
	return fmt.Sprintf("gate: host checks passed in %ds\n", int(elapsed.Seconds()))
}

func run(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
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

// the host's checks, over the dist/ npm run dist wrote
func host(repo kit.Repo) error {
	unformatted, err := run(repo.Root, "go", "tool", "golangci-lint", "fmt", "--diff")
	if err != nil {
		return err
	}
	if strings.TrimSpace(unformatted) != "" {
		return fmt.Errorf("not formatted (go tool golangci-lint fmt):\n%s", unformatted)
	}
	if _, lintErr := run(repo.Root, "go", "tool", "golangci-lint", "run", "./..."); lintErr != nil {
		return lintErr
	}
	// a write to a package-level variable; go vet's tool, as a golangci-lint module plugin would need a custom build of
	// golangci-lint, and in tools.mod, as it needs Go 1.27 and go.mod's go line is what a site needs
	globalwrites, err := run(repo.Root, "go", "tool", "-modfile=tools.mod", "-n", "globalwrites")
	if err != nil {
		return err
	}
	if _, vetErr := run(repo.Root, "go", "vet", "-vettool="+strings.TrimSpace(globalwrites), "./..."); vetErr != nil {
		return vetErr
	}
	// a known vulnerability in a function the module reaches, the standard library's or a
	// dependency's; it asks vuln.go.dev, so the gate needs the network
	if _, vulnErr := run(repo.Root, "go", "tool", "govulncheck", "./..."); vulnErr != nil {
		return vulnErr
	}
	// a part's field left out of a struct literal is a default nobody chose
	if _, checkErr := run(repo.Root, "go", "run", "./go/cmd/ciderui", "check", "./..."); checkErr != nil {
		return checkErr
	}
	for _, dir := range statementsOf {
		entries, dirErr := os.ReadDir(filepath.Join(repo.Root, dir))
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
			content, readErr := os.ReadFile(filepath.Join(repo.Root, file))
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
	return testWithCoverage(repo.Root)
}

// testWithCoverage runs the module's host tests and refuses a statement of statementsOf no test
// of go/... or the acceptance package ran: the acceptance package's count, so a unit test is not
// kept only to run what an acceptance test already runs.
func testWithCoverage(root string) (err error) {
	profileDir, err := os.MkdirTemp("", "ciderui-gate-cover-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(profileDir)) }()
	profilePath := filepath.Join(profileDir, "cover.out")
	coverPkg := make([]string, len(statementsOf))
	for i, pkg := range statementsOf {
		coverPkg[i] = modulePrefix + pkg
	}
	if _, testErr := run(root, "go", "test", "-race", "-count=1", "./..."); testErr != nil {
		return testErr
	}
	// measured again over the packages whose tests can run them: a package main whose test runs its
	// own binary prints "program not built with -cover" under -coverpkg, which its exact-output tests refuse
	if _, coverErr := run(root, "go", "test", "-count=1", "-coverpkg="+strings.Join(coverPkg, ","), "-coverprofile="+profilePath, "./go/...", "./acceptance"); coverErr != nil {
		return coverErr
	}
	profile, err := os.ReadFile(profilePath)
	if err != nil {
		return err
	}
	return checkStatementCoverage(string(profile), statementsOf)
}

func isButtonClassExempt(file string) bool {
	return !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") || ownButton.MatchString(file)
}

func checkButtonClass(file string, content []byte) error {
	if buttonClass.Match(content) {
		return fmt.Errorf("%s writes a button's class: use its Btn type", file)
	}
	return nil
}

func checkStatementCoverage(profile string, packages []string) error {
	// a block is run when any test binary ran it: the merged profile lists a block once per binary
	ran := map[string]bool{}
	statements := map[string]int{}
	for line := range strings.SplitSeq(profile, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || strings.HasPrefix(line, "mode:") {
			continue
		}
		count, countErr := strconv.Atoi(fields[2])
		statementCount, statementErr := strconv.Atoi(fields[1])
		if countErr != nil || statementErr != nil {
			return fmt.Errorf("coverage profile line %q: %w", line, errors.Join(countErr, statementErr))
		}
		statements[fields[0]] = statementCount
		ran[fields[0]] = ran[fields[0]] || count > 0
	}
	for _, pkg := range packages {
		var missed []string
		seen := 0
		for block := range statements {
			file, _, _ := strings.Cut(block, ":")
			if path.Dir(file) != modulePrefix+pkg {
				continue
			}
			seen++
			if !ran[block] {
				missed = append(missed, strings.TrimPrefix(block, modulePrefix))
			}
		}
		if seen == 0 {
			return fmt.Errorf("a statement of %s no test runs: the coverage profile holds none of it", pkg)
		}
		if len(missed) > 0 {
			slices.Sort(missed)
			return fmt.Errorf("a statement of %s no test runs: %s", pkg, strings.Join(missed, ", "))
		}
	}
	return nil
}

const modulePrefix = "github.com/at-least/ciderui/"
