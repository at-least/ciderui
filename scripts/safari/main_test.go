package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const runSafariMain = "CIDERUI_TEST_RUN_SAFARI_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runSafariMain) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// the round's command names the packages given, or every part with none, each run once with the
// browser tag, one package at a time
func TestRoundIsGoTestOnceWithTheBrowserTagOnePackageAtATimeOverThePackagesNamedOrEveryPart(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{name: "every part by default", packages: nil, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/..."}},
		{name: "one part", packages: []string{"./components/site/btn"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn"}},
		{name: "two parts", packages: []string{"./components/site/btn", "./components/console/console-btn"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn", "./components/console/console-btn"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := round(tc.packages); !slices.Equal(got, tc.want) {
				t.Errorf("round(%q) = %q, want %q", tc.packages, got, tc.want)
			}
		})
	}
}

// without UPDATE_GOLDEN the round is one verifying pass, in Safari
func TestPassesVerifiesOnceWhenNotRecording(t *testing.T) {
	got := passes(false, []string{"HOME=/Users/a"})
	if len(got) != 1 || got[0].name != "verify" || !slices.Equal(got[0].env, []string{"HOME=/Users/a", "CIDERUI_SAFARI=1"}) {
		t.Errorf("passes(verifying) = %+v, want one pass, verify, with HOME and CIDERUI_SAFARI=1", got)
	}
}

// a recording records, then verifies what it recorded: the second pass runs with no UPDATE_GOLDEN,
// the caller's included, or it would record again and verify nothing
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

// a variable is the caller's UPDATE_GOLDEN by its whole name: one that only starts with it stays
func TestPassesKeepsAVariableWhoseNameOnlyStartsWithUpdateGolden(t *testing.T) {
	got := passes(false, []string{"UPDATE_GOLDEN_NOTE=x", "UPDATE_GOLDEN=1"})
	if want := []string{"UPDATE_GOLDEN_NOTE=x", "CIDERUI_SAFARI=1"}; len(got) != 1 || !slices.Equal(got[0].env, want) {
		t.Errorf("passes(verifying, UPDATE_GOLDEN_NOTE and UPDATE_GOLDEN) = %+v, want one pass with %q", got, want)
	}
}

// a go that says what it was started with: its arguments, where, and the two variables a pass sets. It
// writes a line to stderr and exits as FAKE_GO_EXIT says
const fakeGo = `#!/bin/sh
echo "go $*"
echo "in $(pwd -P)"
echo "CIDERUI_SAFARI=$CIDERUI_SAFARI UPDATE_GOLDEN=$UPDATE_GOLDEN"
echo "go's stderr" >&2
exit "${FAKE_GO_EXIT:-0}"
`

// main in a subprocess whose PATH holds the fake go alone, with the caller's environment less
// UPDATE_GOLDEN and then extraEnv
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

func TestMainRunsTheRoundOnceInTheRootInSafariAndPassesGosOutputOn(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, nil, "./components/site/btn", "./components/site/card")
	wantStdout := "go test -count=1 -tags browser -p 1 -v ./components/site/btn ./components/site/card\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=\n"
	if wantStderr := "go's stderr\n"; code != 0 || stdout != wantStdout || stderr != wantStderr {
		t.Errorf("main(two packages): got code=%d stdout=%q stderr=%q, want code=0 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

func TestMainRecordsThenVerifiesNamingEachPassBeforeItRuns(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"UPDATE_GOLDEN=1"}, "./components/site/btn")
	ran := "go test -count=1 -tags browser -p 1 -v ./components/site/btn\nin " + physicalRoot(t) + "\n"
	wantStdout := "safari: record\n" + ran + "CIDERUI_SAFARI=1 UPDATE_GOLDEN=1\nsafari: verify\n" + ran + "CIDERUI_SAFARI=1 UPDATE_GOLDEN=\n"
	if wantStderr := "go's stderr\ngo's stderr\n"; code != 0 || stdout != wantStdout || stderr != wantStderr {
		t.Errorf("main(recording): got code=%d stdout=%q stderr=%q, want code=0 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

// go test said why it failed: main adds only which pass it was, and the verifying pass does not run
func TestMainStopsAtARecordingPassThatFailedNamingItAndExitsOne(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"UPDATE_GOLDEN=1", "FAKE_GO_EXIT=3"}, "./components/site/btn")
	wantStdout := "safari: record\ngo test -count=1 -tags browser -p 1 -v ./components/site/btn\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=1\n"
	if wantStderr := "go's stderr\nsafari: record failed\n"; code != 1 || stdout != wantStdout || stderr != wantStderr {
		t.Errorf("main(recording, go exits 3): got code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

// a verifying round whose go test failed adds nothing to what go test printed
func TestMainExitsOneWithGosOutputAloneWhenAVerifyingRoundFails(t *testing.T) {
	code, stdout, stderr := runMainWithFakeGo(t, []string{"FAKE_GO_EXIT=3"}, "./components/site/btn")
	wantStdout := "go test -count=1 -tags browser -p 1 -v ./components/site/btn\nin " + physicalRoot(t) + "\nCIDERUI_SAFARI=1 UPDATE_GOLDEN=\n"
	if wantStderr := "go's stderr\n"; code != 1 || stdout != wantStdout || stderr != wantStderr {
		t.Errorf("main(go exits 3): got code=%d stdout=%q stderr=%q, want code=1 stdout=%q stderr=%q", code, stdout, stderr, wantStdout, wantStderr)
	}
}

// go test prints its own diagnostics; a go that does not start prints none, so main says the error
func TestMainPrintsTheErrorWhenGoDoesNotStartAndExitsOne(t *testing.T) {
	cmd := exec.Command(os.Args[0], "./components/site/btn")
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
		cmd := exec.Command(os.Args[0], "./components/site/btn")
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
