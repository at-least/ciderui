package main

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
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
	if os.Getenv(records.ChromeEnv) != "" {
		fmt.Fprintln(os.Stderr, "gate: CIDERUI_CHROME is refused: the gate verifies records made in test/Dockerfile's image; CIDERUI_CHROME=1 is for a probe of a page Playwright's Chromium cannot play: CIDERUI_CHROME=1 go run ./scripts/docker go run ./reference/<site>")
		os.Exit(2)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	hostStarted := time.Now()
	repo, err := kit.FindRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	// every pinned tool is fetched first, so a cold cache is heard here, not in the middle of a check
	tools := pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	if err := tools.Fetch(); err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	// dist/ is regenerated rather than checked, so a CSS edit needs only one gate run
	if err := repo.WriteAll(tools); err != nil {
		fmt.Fprintln(os.Stderr, "gate: dist:", err)
		os.Exit(1)
	}
	if err := host(repo); err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		os.Exit(1)
	}
	fmt.Print(hostSummary(time.Since(hostStarted)))
	os.Exit(browser(repo))
}

func hostSummary(elapsed time.Duration) string {
	return fmt.Sprintf("gate: host checks passed in %ds\n", int(elapsed.Seconds()))
}

// run runs the command in dir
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

// the host's checks, over the dist/ main wrote
func host(repo kit.Repo) error {
	if _, err := run(repo.Root, "go", "run", "./scripts/build-lucide", "--check"); err != nil {
		return err
	}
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
	if _, vetErr := run(repo.Root, "go", "vet", "-tags", "browser", "-vettool="+strings.TrimSpace(globalwrites), "./..."); vetErr != nil {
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
	if _, testErr := run(root, "go", "test", "-count=1", "./..."); testErr != nil {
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

func browser(repo kit.Repo) int {
	started := time.Now()
	cmd := exec.Command("go", "run", "./scripts/docker")
	cmd.Dir = repo.Root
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

// a passed package's line is dropped and a failed one's output printed whole; the last line names every failed
// package, the one a reader of the tail sees
func summarizeBrowser(pipe io.Reader, onLine func(string), wait func() error, elapsed func() time.Duration) (stdout, stderr string, code int) {
	passed, failed := 0, []string{}
	var timed []timedPackage
	lines := bufio.NewScanner(pipe)
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		line := lines.Text()
		switch {
		case strings.HasPrefix(line, "ok  \t"):
			passed++
			if each, ok := timedPackageOf(line); ok {
				timed = append(timed, each)
			}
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
	return fmt.Sprintf("gate: %d browser packages passed in %ds%s\n", passed, seconds, slowest(timed)), "", 0
}

const (
	modulePrefix = "github.com/at-least/ciderui/"
	slowestShown = 3
)

// seconds as go test printed them ("7.512s"), and their number to sort by
type timedPackage struct {
	name, printed string
	seconds       float64
}

func timedPackageOf(okLine string) (timedPackage, bool) {
	fields := strings.Fields(okLine)
	seconds, err := strconv.ParseFloat(strings.TrimSuffix(fields[2], "s"), 64)
	if err != nil {
		return timedPackage{name: "", printed: "", seconds: 0}, false
	}
	return timedPackage{name: strings.TrimPrefix(fields[1], modulePrefix), printed: fields[2], seconds: seconds}, true
}

func slowest(passed []timedPackage) string {
	byTime := slices.SortedStableFunc(slices.Values(passed), func(a, b timedPackage) int { return cmp.Compare(b.seconds, a.seconds) })
	if len(byTime) > slowestShown {
		byTime = byTime[:slowestShown]
	}
	var named []string
	for _, each := range byTime {
		named = append(named, each.name+" "+each.printed)
	}
	if len(named) == 0 {
		return ""
	}
	return "; slowest: " + strings.Join(named, ", ")
}
