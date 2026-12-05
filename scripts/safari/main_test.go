package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"slices"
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

// @invariant: the round's command names the packages given, or every part with none, each run once with the
// browser tag, one package at a time
func TestRoundCommand(t *testing.T) {
	cases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{name: "every part by default", packages: nil, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/..."}},
		{name: "one part", packages: []string{"./components/site/btn"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn"}},
		{name: "two parts", packages: []string{"./components/site/btn", "./components/console/console-switch"}, want: []string{"go", "test", "-count=1", "-tags", "browser", "-p", "1", "-v", "./components/site/btn", "./components/console/console-switch"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := round(tc.packages); !slices.Equal(got, tc.want) {
				t.Errorf("round(%q) = %q, want %q", tc.packages, got, tc.want)
			}
		})
	}
}

// @invariant: without UPDATE_GOLDEN the round is one verifying pass, in Safari
func TestPassesVerifiesOnceWhenNotRecording(t *testing.T) {
	got := passes(false, []string{"HOME=/Users/a"})
	if len(got) != 1 || got[0].name != "verify" || !slices.Equal(got[0].env, []string{"HOME=/Users/a", "CIDERUI_SAFARI=1"}) {
		t.Errorf("passes(verifying) = %+v, want one pass, verify, with HOME and CIDERUI_SAFARI=1", got)
	}
}

// @invariant: a recording records, then verifies what it recorded: the second pass runs with no UPDATE_GOLDEN,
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

func TestMainRefusesUpdateGoldenButOneOnStderrAndExitsTwo(t *testing.T) {
	for _, value := range []string{"true", "0"} {
		cmd := exec.Command(os.Args[0], "./components/site/btn")
		// @external: no go on the subprocess's PATH: were the refusal dropped, no Safari could start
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
