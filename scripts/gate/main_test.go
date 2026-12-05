package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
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
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run subprocess %v: %v", args, err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

// @trap: go writes "go: downloading …" to stderr when the module cache is cold, which corrupts gofmt's file list if merged into stdout.
func TestRunReturnsStdoutAlone(t *testing.T) {
	got, err := run("sh", "-c", "printf 'noise\\n' >&2; printf 'data\\n'")
	if err != nil {
		t.Fatalf("run(stdout and stderr) = %v, want nil", err)
	}
	if want := "data\n"; got != want {
		t.Errorf("run(stdout and stderr) = %q, want %q", got, want)
	}
}

func TestRunErrorIncludesStdoutAndStderr(t *testing.T) {
	_, err := run("sh", "-c", "printf 'out-%s\\n' body; printf 'err-%s\\n' detail >&2; exit 3")
	if err == nil {
		t.Fatalf("run(failing command) = nil, want error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "out-body") || !strings.Contains(msg, "err-detail") {
		t.Errorf("run(failing command) error = %q, want both stdout %q and stderr %q", msg, "out-body", "err-detail")
	}
}

func TestMainRefusesArgumentsOnStderrAndExitsTwo(t *testing.T) {
	// @external: no go on the subprocess's PATH: were a refusal dropped, no check could start
	code, stdout, stderr := runSubprocess(t, []string{runGateMain + "=1", "PATH=" + t.TempDir()}, "check")
	if want := "usage: go run ./scripts/gate\n"; code != 2 || stdout != "" || stderr != want {
		t.Errorf("gate check: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q stderr=%q", code, stdout, stderr, "", want)
	}
}

// @invariant: a variable scripts/docker would carry into the browser half is refused before any check runs, each
// with the command that sets it on purpose (decision 64: the gate reads this tree alone)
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
	wantStdout := "gate: 1 browser packages passed in 12s\n"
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

func TestCheckButtonClassAllowsExemptFilesAndOtherClasses(t *testing.T) {
	allowedCases := []struct {
		name    string
		file    string
		content string
	}{
		{name: "site btn.go", file: "pkg/btn.go", content: `Class("cui-btn")`},
		{name: "site play_button.go", file: "pkg/play_button.go", content: `Class("cui-btn cui-play")`},
		{name: "console btn.go", file: "btn.go", content: `Class("cui-console-btn")`},
		{name: "test file", file: "pkg/card_test.go", content: `Class("cui-btn")`},
		{name: "non-go file", file: "pkg/notes.txt", content: `"cui-btn"`},
		{name: "non-button class", file: "pkg/card.go", content: `Class("cui-btn-group cui-card")`},
	}
	for _, row := range allowedCases {
		if err := checkButtonClass(row.file, []byte(row.content)); err != nil {
			t.Errorf("%s: checkButtonClass(%q) = %v, want nil", row.name, row.file, err)
		}
	}
}

func TestCheckButtonClassRejectsRawButtonClasses(t *testing.T) {
	rejectedCases := []struct {
		name    string
		file    string
		content string
	}{
		{name: "bare site btn", file: "pkg/card.go", content: `Class("cui-btn")`},
		{name: "site btn with modifier", file: "pkg/card.go", content: `Class("cui-btn cui-btn-primary")`},
		{name: "bare console btn", file: "pkg/panel.go", content: `Class("cui-console-btn")`},
		{name: "console btn with modifier", file: "pkg/panel.go", content: `Class("cui-console-btn secondary")`},
	}
	for _, row := range rejectedCases {
		want := row.file + " writes a button's class: use its Btn type"
		if err := checkButtonClass(row.file, []byte(row.content)); err == nil || err.Error() != want {
			t.Errorf("%s: checkButtonClass(%q) = %v, want %q", row.name, row.file, err, want)
		}
	}
}

func TestCheckStatementCoveragePassesAtFullCoverage(t *testing.T) {
	passing := strings.Join([]string{
		"ok  \tgithub.com/at-least/ciderui/go/site\t0.120s\tcoverage: 100.0% of statements",
		"ok  \tgithub.com/at-least/ciderui/go/console\t0.210s\tcoverage: 100.0% of statements",
	}, "\n")
	if err := checkStatementCoverage(passing, []string{"go/site", "go/console"}); err != nil {
		t.Errorf("checkStatementCoverage(100%%) = %v, want nil", err)
	}
}

func TestCheckStatementCoverageRejectsPartialCoverage(t *testing.T) {
	partialLine := "ok  \tgithub.com/at-least/ciderui/go/console\t0.210s\tcoverage: 99.1% of statements"
	partial := "ok  \tgithub.com/at-least/ciderui/go/site\t0.120s\tcoverage: 100.0% of statements\n" + partialLine
	want := "a statement of go/console no test runs (go test -coverprofile): " + partialLine
	if err := checkStatementCoverage(partial, []string{"go/site", "go/console"}); err == nil || err.Error() != want {
		t.Errorf("checkStatementCoverage(99.1%%) = %v, want %q", err, want)
	}
}

func TestCheckStatementCoverageIgnoresSubpackageLines(t *testing.T) {
	subpkgOnly := "ok  \tgithub.com/at-least/ciderui/go/site/sub\t0.050s\tcoverage: 100.0% of statements"
	want := "a statement of go/site no test runs (go test -coverprofile): "
	if err := checkStatementCoverage(subpkgOnly, []string{"go/site"}); err == nil || err.Error() != want {
		t.Errorf("checkStatementCoverage(subpackage only) = %v, want %q", err, want)
	}
}
