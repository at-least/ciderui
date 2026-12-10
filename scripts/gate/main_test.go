package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const runGateMain = "GATE_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runGateMain) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runSubprocess(t *testing.T, extraEnv []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	var env []string
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "UPDATE_GOLDEN=") && !strings.HasPrefix(entry, "CIDERUI_CHROME=") && !strings.HasPrefix(entry, runGateMain+"=") {
			env = append(env, entry)
		}
	}
	cmd.Env = append(env, extraEnv...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run subprocess %v: %v", args, err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

// go writes "go: downloading …" to stderr when the module cache is cold, which corrupts gofmt's file list if merged into stdout.
func TestRunReturnsStdoutAlone(t *testing.T) {
	got, err := run(".", "sh", "-c", "printf 'noise\\n' >&2; printf 'data\\n'")
	if err != nil {
		t.Fatalf("run(stdout and stderr) = %v, want nil", err)
	}
	if want := "data\n"; got != want {
		t.Errorf("run(stdout and stderr) = %q, want %q", got, want)
	}
}

func TestRunErrorIncludesStdoutAndStderr(t *testing.T) {
	_, err := run(".", "sh", "-c", "printf 'out-%s\\n' body; printf 'err-%s\\n' detail >&2; exit 3")
	if err == nil {
		t.Fatalf("run(failing command) = nil, want error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "out-body") || !strings.Contains(msg, "err-detail") {
		t.Errorf("run(failing command) error = %q, want both stdout %q and stderr %q", msg, "out-body", "err-detail")
	}
}

func TestRunErrorNamesTheCommandWithItsArgumentsAndCarriesItsExit(t *testing.T) {
	_, err := run(".", "sh", "-c", "exit 3")
	if err == nil {
		t.Fatalf("run(sh -c 'exit 3') = nil, want an error")
	}
	var exit *exec.ExitError
	if want := "sh -c exit 3: "; !strings.HasPrefix(err.Error(), want) || !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("run(sh -c 'exit 3') error = %q, want it to start with %q and wrap an exit of 3", err, want)
	}
}

// the checks name their packages from the root (./...); the test's own directory holds no go.mod
func TestRunRunsTheCommandInTheDirectoryGiven(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), nil, 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	got, err := run(dir, "ls", "go.mod")
	if want := "go.mod\n"; err != nil || got != want {
		t.Errorf("run(%s, ls go.mod) = (%q, %v), want (%q, nil)", dir, got, err, want)
	}
}

func TestMainRefusesArgumentsOnStderrAndExitsTwo(t *testing.T) {
	// no go on the subprocess's PATH: were a refusal dropped, no check could start
	code, stdout, stderr := runSubprocess(t, []string{runGateMain + "=1", "PATH=" + t.TempDir()}, "check")
	if want := "usage: go run ./scripts/gate\n"; code != 2 || stdout != "" || stderr != want {
		t.Errorf("gate check: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q stderr=%q", code, stdout, stderr, "", want)
	}
}

// the browser half verifies the records made in test/Dockerfile's image (decision 64)
func TestMainRefusesWhatTheBrowserHalfWouldReadOnStderrAndExitsTwo(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{name: "UPDATE_GOLDEN=1", value: "UPDATE_GOLDEN=1", want: "UPDATE_GOLDEN=1 go run ./scripts/docker go test"},
		{name: "UPDATE_GOLDEN=true", value: "UPDATE_GOLDEN=true", want: "UPDATE_GOLDEN=1 go run ./scripts/docker go test"},
		{name: "CIDERUI_CHROME=1", value: "CIDERUI_CHROME=1", want: "CIDERUI_CHROME is refused"},
		{name: "CIDERUI_CHROME=true", value: "CIDERUI_CHROME=true", want: "CIDERUI_CHROME is refused"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runSubprocess(t, []string{runGateMain + "=1", tc.value, "PATH=" + t.TempDir()})
			if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "gate: ") || !strings.Contains(stderr, tc.want) {
				t.Errorf("%s: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q and %q on stderr", tc.value, code, stdout, stderr, "", tc.want)
			}
		})
	}
}

func TestSummarizeBrowserDropsPassingAndNoTestLines(t *testing.T) {
	var streamed strings.Builder
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader("ok  \texample.com/a\t0.1s\n?   \texample.com/b\t[no test files]\n"),
		func(line string) { streamed.WriteString(line + "\n") },
		func() error { return nil },
		func() time.Duration { return 12 * time.Second },
	)
	wantStdout := "gate: 1 browser packages passed in 12s; slowest: example.com/a 0.1s\n"
	if code != 0 || streamed.String() != "" || stdout != wantStdout || stderr != "" {
		t.Errorf("summarizeBrowser(passing) = code=%d streamed=%q stdout=%q stderr=%q, want code=0 streamed=%q stdout=%q stderr=%q",
			code, streamed.String(), stdout, stderr, "", wantStdout, "")
	}
}

func TestSummarizeBrowserStreamsAndListsEveryFailedPackage(t *testing.T) {
	input := "ok  \texample.com/a\t0.1s\n--- FAIL: TestB (0.01s)\nFAIL\texample.com/b\t0.2s\nFAIL\texample.com/c\n"
	var streamed strings.Builder
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader(input),
		func(line string) { streamed.WriteString(line + "\n") },
		func() error { return errors.New("exit status 1") },
		func() time.Duration { return 12 * time.Second },
	)
	wantStreamed := "--- FAIL: TestB (0.01s)\nFAIL\texample.com/b\t0.2s\nFAIL\texample.com/c\n"
	wantStderr := "gate: 1 browser packages passed, failed: example.com/b example.com/c, in 12s (exit status 1)\n"
	if code != 1 || streamed.String() != wantStreamed || stdout != "" || stderr != wantStderr {
		t.Errorf("summarizeBrowser(failing packages) = code=%d streamed=%q stdout=%q stderr=%q, want code=1 streamed=%q stdout=%q stderr=%q",
			code, streamed.String(), stdout, stderr, wantStreamed, "", wantStderr)
	}
}

func TestSummarizeBrowserNamesTheOneFailedPackage(t *testing.T) {
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader("ok  \texample.com/a\t0.1s\nFAIL\texample.com/b\t0.2s\n"),
		func(string) {},
		func() error { return errors.New("exit status 1") },
		func() time.Duration { return 12 * time.Second },
	)
	wantStderr := "gate: 1 browser packages passed, failed: example.com/b, in 12s (exit status 1)\n"
	if code != 1 || stdout != "" || stderr != wantStderr {
		t.Errorf("summarizeBrowser(one failed package) = code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q",
			code, stdout, stderr, "", wantStderr)
	}
}

// a failed case prints a diff of two sheets on one line, past the 64 KiB a scanner takes unasked
func TestSummarizeBrowserStreamsALineOfAHundredThousandBytes(t *testing.T) {
	long := strings.Repeat("x", 100_000)
	var streamed strings.Builder
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader(long+"\n"),
		func(line string) { streamed.WriteString(line + "\n") },
		func() error { return nil },
		func() time.Duration { return 12 * time.Second },
	)
	wantStdout := "gate: 0 browser packages passed in 12s\n"
	if code != 0 || streamed.String() != long+"\n" || stdout != wantStdout || stderr != "" {
		t.Errorf("summarizeBrowser(a line of 100000 bytes) = code=%d streamed %d bytes stdout=%q stderr=%q, want code=0 streamed %d bytes stdout=%q stderr=%q",
			code, streamed.Len(), stdout, stderr, len(long)+1, wantStdout, "")
	}
}

func TestSummarizeBrowserReportsWaitErrorWithoutNamedFailure(t *testing.T) {
	var streamed strings.Builder
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader("FAIL\t\n"),
		func(line string) { streamed.WriteString(line + "\n") },
		func() error { return errors.New("exit status 1") },
		func() time.Duration { return 12 * time.Second },
	)
	wantStderr := "gate: browser failed in 12s (exit status 1)\n"
	if code != 1 || streamed.String() != "FAIL\t\n" || stdout != "" || stderr != wantStderr {
		t.Errorf("summarizeBrowser(wait error) = code=%d streamed=%q stdout=%q stderr=%q, want code=1 streamed=%q stdout=%q stderr=%q",
			code, streamed.String(), stdout, stderr, "FAIL\t\n", "", wantStderr)
	}
}

type errReader struct {
	err error
}

func (r errReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestSummarizeBrowserReportsScannerDrainAndWaitErrors(t *testing.T) {
	waited := false
	stdout, stderr, code := summarizeBrowser(
		errReader{err: errors.New("pipe broke")},
		func(string) {},
		func() error {
			waited = true
			return errors.New("exit status 2")
		},
		func() time.Duration { return 5 * time.Second },
	)
	if !waited {
		t.Errorf("summarizeBrowser(scanner error) called wait = false, want true")
	}
	wantStderr := "gate: pipe broke\ngate: pipe broke\ngate: exit status 2\n"
	if code != 1 || stdout != "" || stderr != wantStderr {
		t.Errorf("summarizeBrowser(scanner error) = code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q",
			code, stdout, stderr, "", wantStderr)
	}
}

func TestIsButtonClassExemptNamesBtnGoTestFilesAndNonGoFiles(t *testing.T) {
	for _, tc := range []struct {
		file string
		want bool
	}{
		{file: "pkg/btn.go", want: true},
		{file: "btn.go", want: true},
		{file: "pkg/card_test.go", want: true},
		{file: "pkg/notes.txt", want: true},
		{file: "pkg/card.go", want: false},
		{file: "pkg/panel.go", want: false},
		{file: "pkg/iconbtn.go", want: false},
	} {
		if got := isButtonClassExempt(tc.file); got != tc.want {
			t.Errorf("isButtonClassExempt(%q) = %t, want %t", tc.file, got, tc.want)
		}
	}
}

func TestCheckButtonClassAllowsOtherClasses(t *testing.T) {
	if err := checkButtonClass("pkg/card.go", []byte(`Class("cui-btn-group cui-card")`)); err != nil {
		t.Errorf(`checkButtonClass("pkg/card.go", "cui-btn-group cui-card") = %v, want nil`, err)
	}
}

func TestCheckButtonClassRejectsRawButtonClasses(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		content string
	}{
		{name: "bare site btn", file: "pkg/card.go", content: `Class("cui-btn")`},
		{name: "site btn with modifier", file: "pkg/card.go", content: `Class("cui-btn cui-btn-primary")`},
		{name: "bare console btn", file: "pkg/panel.go", content: `Class("cui-console-btn")`},
		{name: "console btn with modifier", file: "pkg/panel.go", content: `Class("cui-console-btn secondary")`},
	}
	for _, tc := range cases {
		want := tc.file + " writes a button's class: use its Btn type"
		if err := checkButtonClass(tc.file, []byte(tc.content)); err == nil || err.Error() != want {
			t.Errorf("%s: checkButtonClass(%q) = %v, want %q", tc.name, tc.file, err, want)
		}
	}
}

func TestCheckStatementCoverageCountsABlockAnyTestBinaryRan(t *testing.T) {
	// the console's block is run by one binary (the acceptance package's) and not by the next (its own)
	profile := strings.Join([]string{
		"mode: set",
		"github.com/at-least/ciderui/go/site/btn.go:10.2,12.3 2 1",
		"github.com/at-least/ciderui/go/console/btn.go:5.2,6.3 1 1",
		"github.com/at-least/ciderui/go/console/btn.go:5.2,6.3 1 0",
	}, "\n")
	if err := checkStatementCoverage(profile, []string{"go/site", "go/console"}); err != nil {
		t.Errorf("checkStatementCoverage(every block run by some binary) = %v, want nil", err)
	}
}

func TestCheckStatementCoverageNamesEachBlockNoTestRan(t *testing.T) {
	profile := strings.Join([]string{
		"mode: set",
		"github.com/at-least/ciderui/go/site/btn.go:10.2,12.3 2 1",
		"github.com/at-least/ciderui/go/console/table.go:7.2,8.3 1 0",
		"github.com/at-least/ciderui/go/console/btn.go:5.2,6.3 1 0",
	}, "\n")
	want := "a statement of go/console no test runs: go/console/btn.go:5.2,6.3, go/console/table.go:7.2,8.3"
	if err := checkStatementCoverage(profile, []string{"go/site", "go/console"}); err == nil || err.Error() != want {
		t.Errorf("checkStatementCoverage(two blocks never run) = %v, want %q", err, want)
	}
}

func TestCheckStatementCoverageRefusesAPackageTheProfileLacks(t *testing.T) {
	profile := "mode: set\ngithub.com/at-least/ciderui/go/site/sub/x.go:1.1,2.2 1 1"
	want := "a statement of go/site no test runs: the coverage profile holds none of it"
	if err := checkStatementCoverage(profile, []string{"go/site"}); err == nil || err.Error() != want {
		t.Errorf("checkStatementCoverage(subpackage only) = %v, want %q", err, want)
	}
}

func TestSummarizeBrowserNamesTheThreeSlowestPassedPackagesSlowestFirstWithoutTheModulesPath(t *testing.T) {
	input := "ok  \tgithub.com/at-least/ciderui/test/rules\t9.200s\nok  \tgithub.com/at-least/ciderui/test/page\t0.380s\nok  \tgithub.com/at-least/ciderui/test/pictures\t11.000s\nok  \tgithub.com/at-least/ciderui/test/surfaces\t7.512s\n"
	stdout, stderr, code := summarizeBrowser(
		strings.NewReader(input),
		func(string) {},
		func() error { return nil },
		func() time.Duration { return 72 * time.Second },
	)
	wantStdout := "gate: 4 browser packages passed in 72s; slowest: test/pictures 11.000s, test/rules 9.200s, test/surfaces 7.512s\n"
	if code != 0 || stdout != wantStdout || stderr != "" {
		t.Errorf("summarizeBrowser(four passed) = code=%d stdout=%q stderr=%q, want code=0 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, "")
	}
}

func TestHostSummaryEndsWithTheHostHalfsWholeSeconds(t *testing.T) {
	want := "gate: host checks passed in 41s\n"
	if got := hostSummary(41900 * time.Millisecond); got != want {
		t.Errorf("hostSummary(41.9s) = %q, want %q", got, want)
	}
}
