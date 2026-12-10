package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const runSafariMain = "CIDERUI_TEST_RUN_SAFARI_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runSafariMain) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestRoundIsGoTestOnceWithTheBrowserTagOnePackageAtATimeOverThePackagesNamed(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{name: "one part", packages: []string{"./components/site/globalnav"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-json", "./components/site/globalnav"}},
		{name: "two parts", packages: []string{"./components/site/globalnav", "./components/console/console-btn"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-json", "./components/site/globalnav", "./components/console/console-btn"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := round(tc.packages); !slices.Equal(got, tc.want) {
				t.Errorf("round(%q) = %q, want %q", tc.packages, got, tc.want)
			}
		})
	}
}

func TestPassesVerifiesOnceWhenNotRecording(t *testing.T) {
	got := passes(false, []string{"HOME=/Users/a"})
	if len(got) != 1 || got[0].name != "verify" || !slices.Equal(got[0].env, []string{"HOME=/Users/a", "CIDERUI_SAFARI=1"}) {
		t.Errorf("passes(verifying) = %+v, want one pass, verify, with HOME and CIDERUI_SAFARI=1", got)
	}
}

func TestPassesRecordsThenVerifiesWithoutTheVariable(t *testing.T) {
	got := passes(true, []string{"UPDATE_GOLDEN=1", "HOME=/Users/a"})
	if len(got) != 2 {
		t.Fatalf("passes(recording) = %+v, want two passes", got)
	}
	if want := []string{"HOME=/Users/a", "CIDERUI_SAFARI=1", "UPDATE_GOLDEN=1"}; got[0].name != "record" || !slices.Equal(got[0].env, want) {
		t.Errorf("passes(recording)[0] = %+v, want record with %q", got[0], want)
	}
	if want := []string{"HOME=/Users/a", "CIDERUI_SAFARI=1"}; got[1].name != "verify" || !slices.Equal(got[1].env, want) {
		t.Errorf("passes(recording)[1] = %+v, want verify with %q", got[1], want)
	}
}

func TestPassesKeepsAVariableWhoseNameOnlyStartsWithUpdateGolden(t *testing.T) {
	got := passes(false, []string{"UPDATE_GOLDEN_NOTE=x", "UPDATE_GOLDEN=1"})
	if want := []string{"UPDATE_GOLDEN_NOTE=x", "CIDERUI_SAFARI=1"}; len(got) != 1 || !slices.Equal(got[0].env, want) {
		t.Errorf("passes(verifying, UPDATE_GOLDEN_NOTE and UPDATE_GOLDEN) = %+v, want one pass with %q", got, want)
	}
}

const fakeGo = `#!/bin/sh
echo "go $*"
echo "in $(pwd -P)"
echo "CIDERUI_SAFARI=$CIDERUI_SAFARI UPDATE_GOLDEN=$UPDATE_GOLDEN"
echo "go's stderr" >&2
exit "${FAKE_GO_EXIT:-0}"
`

func runMainWithFakeGo(t *testing.T, extraEnv []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fakeGo), 0o755); err != nil {
		t.Fatalf("WriteFile(go): %v", err)
	}
	cmd := exec.Command(os.Args[0], args...)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "UPDATE_GOLDEN=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(append(cmd.Env, runSafariMain+"=1", "PATH="+bin), extraEnv...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		t.Fatalf("run subprocess: %v", err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

// the repository's root as the file system names it, which is what a shell's pwd -P prints
func physicalRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs(../..): %v", err)
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		t.Fatalf("EvalSymlinks(the root): %v", err)
	}
	return root
}

// a pass's seconds are the clock's: each count is N in what the tests compare
func withoutSeconds(stdout string) string {
	return regexp.MustCompile(`in \d+s\n`).ReplaceAllString(stdout, "in Ns\n")
}

func TestMainRunsTheRoundOnceInTheRootInSafariPassesGosOutputOnAndSaysHowLongThePassTook(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, nil, "./components/site/globalnav", "./components/site/card")
	wantStdout := "go test -count=1 -tags browser -p 1 -json ./components/site/globalnav ./components/site/card\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=\nsafari: verify: 0 packages passed in Ns\n"
	if wantStderr := "go's stderr\n"; code != 0 || withoutSeconds(stdout) != wantStdout || stderr != wantStderr {
		t.Errorf("main(two packages): got code=%d stdout=%q stderr=%q, want code=0 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

func TestMainRunsEveryPartWhenNoPackageIsNamed(t *testing.T) {
	code, stdout, _ := runMainWithFakeGo(t, nil)
	if want := "go test -count=1 -tags browser -p 1 -json ./components/...\n"; code != 0 || !strings.HasPrefix(stdout, want) {
		t.Errorf("main(no package): got code=%d stdout=%q, want code=0 and stdout starting %q", code, stdout, want)
	}
}

func TestMainRecordsThenVerifiesNamingEachPassBeforeItRunsAndItsSecondsAfter(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"UPDATE_GOLDEN=1"}, "./components/site/globalnav")
	ran := "go test -count=1 -tags browser -p 1 -json ./components/site/globalnav\nin " + physicalRoot(t) + "\n"
	wantStdout := "safari: record\n" + ran + "CIDERUI_SAFARI=1 UPDATE_GOLDEN=1\nsafari: record: 0 packages passed in Ns\nsafari: verify\n" + ran + "CIDERUI_SAFARI=1 UPDATE_GOLDEN=\nsafari: verify: 0 packages passed in Ns\n"
	if wantStderr := "go's stderr\ngo's stderr\n"; code != 0 || withoutSeconds(stdout) != wantStdout || stderr != wantStderr {
		t.Errorf("main(recording): got code=%d stdout=%q stderr=%q, want code=0 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

func TestMainStopsAtARecordingPassThatFailedNamingItAndExitsOne(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"UPDATE_GOLDEN=1", "FAKE_GO_EXIT=3"}, "./components/site/globalnav")
	wantStdout := "safari: record\ngo test -count=1 -tags browser -p 1 -json ./components/site/globalnav\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=1\n"
	if wantStderr := "go's stderr\nsafari: record: 0 packages passed in Ns\n"; code != 1 || stdout != wantStdout || withoutSeconds(stderr) != wantStderr {
		t.Errorf("main(recording, go exits 3): got code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

func TestMainExitsOneWithThePassesLineOnStderrWhenAVerifyingRoundFails(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"FAKE_GO_EXIT=3"}, "./components/site/globalnav")
	wantStdout := "go test -count=1 -tags browser -p 1 -json ./components/site/globalnav\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=\n"
	if wantStderr := "go's stderr\nsafari: verify: 0 packages passed in Ns\n"; code != 1 || stdout != wantStdout || withoutSeconds(stderr) != wantStderr {
		t.Errorf("main(go exits 3): got code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

// go test prints its own diagnostics; a go that does not start prints none, so main says the error
func TestMainPrintsTheErrorWhenGoDoesNotStartAndExitsOne(t *testing.T) {
	cmd := exec.Command(os.Args[0], "./components/site/globalnav")
	cmd.Env = append(os.Environ(), runSafariMain+"=1", "PATH="+t.TempDir())
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		t.Fatalf("run subprocess: %v", err)
	}
	want := "safari: exec: \"go\": executable file not found in $PATH\n"
	if code := cmd.ProcessState.ExitCode(); code != 1 || stdout.String() != "" || stderr.String() != want {
		t.Errorf("go not on PATH: got code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q", code, stdout.String(), stderr.String(), "", want)
	}
}

func TestMainRefusesUpdateGoldenButOneOnStderrAndExitsTwo(t *testing.T) {
	for _, value := range []string{"true", "0"} {
		cmd := exec.Command(os.Args[0], "./components/site/globalnav")
		// no go on the subprocess's PATH: were the refusal dropped, no Safari could start
		cmd.Env = append(os.Environ(), runSafariMain+"=1", "UPDATE_GOLDEN="+value, "PATH="+t.TempDir())
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		var exit *exec.ExitError
		if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
			t.Fatalf("run subprocess: %v", err)
		}
		want := "safari: UPDATE_GOLDEN=" + value + " is refused: a record is re-recorded by UPDATE_GOLDEN=1 go run ./scripts/safari [<package>...]\n"
		if code := cmd.ProcessState.ExitCode(); code != 2 || stdout.String() != "" || stderr.String() != want {
			t.Errorf("UPDATE_GOLDEN=%q: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q stderr=%q", value, code, stdout.String(), stderr.String(), "", want)
		}
	}
}

func TestSummarizePrintsAFailedCasesOutputTheRoundsOwnLinesAndWhatIsNoEventAndCountsThePackages(t *testing.T) {
	events := strings.Join([]string{
		`{"Action":"start","Package":"github.com/at-least/ciderui/components/site/btn"}`,
		`{"Action":"run","Package":"github.com/at-least/ciderui/components/site/btn","Test":"TestCases/rest"}`,
		`{"Action":"output","Package":"github.com/at-least/ciderui/components/site/btn","Test":"TestCases/rest","Output":"=== RUN   TestCases/rest\n"}`,
		`{"Action":"pass","Package":"github.com/at-least/ciderui/components/site/btn","Test":"TestCases/rest"}`,
		`{"Action":"output","Package":"github.com/at-least/ciderui/components/site/btn","Test":"TestCases","Output":"safari: btn: 2 state left to Chromium\n"}`,
		`{"Action":"output","Package":"github.com/at-least/ciderui/components/site/btn","Output":"ok  \tgithub.com/at-least/ciderui/components/site/btn\t3.1s\n"}`,
		`{"Action":"pass","Package":"github.com/at-least/ciderui/components/site/btn"}`,
		`{"Action":"output","Package":"github.com/at-least/ciderui/components/site/globalnav","Test":"TestCases/focused","Output":"    harness.go:1: globalnav | focused | 390 | color = red, want blue\n"}`,
		`{"Action":"fail","Package":"github.com/at-least/ciderui/components/site/globalnav","Test":"TestCases/focused"}`,
		`{"Action":"output","Package":"github.com/at-least/ciderui/components/site/globalnav","Output":"FAIL\tgithub.com/at-least/ciderui/components/site/globalnav\t2.0s\n"}`,
		`{"Action":"fail","Package":"github.com/at-least/ciderui/components/site/globalnav"}`,
		`go: a line that is no event`,
		``,
	}, "\n")
	var out strings.Builder
	passed, failed, err := summarize(strings.NewReader(events), &out)
	wantOut := "safari: btn: 2 state left to Chromium\n    harness.go:1: globalnav | focused | 390 | color = red, want blue\nFAIL\tgithub.com/at-least/ciderui/components/site/globalnav\t2.0s\ngo: a line that is no event\n"
	if err != nil || passed != 1 || !slices.Equal(failed, []string{"components/site/globalnav"}) || out.String() != wantOut {
		t.Errorf("summarize(btn passed, field failed) = (%d, %q, %v) printing %q, want (1, [components/site/globalnav], nil) printing %q", passed, failed, err, out.String(), wantOut)
	}
}

func TestPassLineCountsThePassedPackagesNamesTheFailedOnesAndEndsWithWholeSeconds(t *testing.T) {
	if got, want := passLine("verify", 39, nil, 130900*time.Millisecond), "safari: verify: 39 packages passed in 130s\n"; got != want {
		t.Errorf("passLine(verify, 39 passed, 130.9s) = %q, want %q", got, want)
	}
	if got, want := passLine("record", 37, []string{"components/site/btn", "components/site/globalnav"}, 95*time.Second), "safari: record: 37 packages passed, failed: components/site/btn components/site/globalnav, in 95s\n"; got != want {
		t.Errorf("passLine(record, 37 passed, two failed, 95s) = %q, want %q", got, want)
	}
}
