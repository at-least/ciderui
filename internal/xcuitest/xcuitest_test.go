package xcuitest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// the runtime is the one of the version named, wherever simctl lists it among the others; a
// version not listed, not available or without the device type is refused
func TestSelectRuntimeGivesTheRuntimeOfTheVersionNamed(t *testing.T) {
	t.Parallel()
	runtime := func(identifier, version string, available bool, deviceType string) string {
		return fmt.Sprintf(`{"identifier":%q,"version":%q,"isAvailable":%t,"supportedDeviceTypes":[{"identifier":%q}]}`, identifier, version, available, deviceType)
	}
	const otherType = "com.apple.CoreSimulator.SimDeviceType.iPhone-Duo"
	for _, tc := range []struct {
		name     string
		runtimes []string
		wantID   string
		wantErr  string
	}{
		{name: "the version named, listed before a newer one", runtimes: []string{runtime("r-27-2", "27.2", true, simulatorType), runtime("r-27-3", "27.3", true, simulatorType)}, wantID: "r-27-2"},
		{name: "the version named, listed after an older one", runtimes: []string{runtime("r-27-0", "27.0", true, simulatorType), runtime("r-27-2", "27.2", true, simulatorType)}, wantID: "r-27-2"},
		{name: "the version named is not listed", runtimes: []string{runtime("r-27-0", "27.0", true, simulatorType), runtime("r-27-3", "27.3", true, simulatorType)}, wantErr: "no available iOS 27.2 runtime has the device type " + simulatorType},
		{name: "the version named is not available", runtimes: []string{runtime("r-27-2", "27.2", false, simulatorType), runtime("r-27-3", "27.3", true, simulatorType)}, wantErr: "no available iOS 27.2 runtime has the device type " + simulatorType},
		{name: "the version named has not the device type", runtimes: []string{runtime("r-27-2", "27.2", true, otherType), runtime("r-27-3", "27.3", true, simulatorType)}, wantErr: "no available iOS 27.2 runtime has the device type " + simulatorType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := selectRuntime([]byte(`{"runtimes":[`+strings.Join(tc.runtimes, ",")+`]}`), simulatorType, "27.2")
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("selectRuntime(%s) = (%q, %v), want the error %q", tc.name, got, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.wantID {
				t.Errorf("selectRuntime(%s) = (%q, %v), want (%q, nil)", tc.name, got, err, tc.wantID)
			}
		})
	}
	if got, err := selectRuntime([]byte(`{not json`), simulatorType, "27.2"); err == nil || !strings.Contains(err.Error(), "simctl list runtimes") {
		t.Errorf("selectRuntime(malformed JSON) = (%q, %v), want an error naming simctl list runtimes", got, err)
	}
}

// the log says which way Safari's tip went: closed, or none shown
func TestTipReadsTheResultLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		log  string
		want string
	}{
		{name: "closed", log: "Test Case '-[TapUITests.TapTests testTaps]' started.\n" + tipClosed + "\nTest Suite passed", want: "closed"},
		{name: "not shown", log: tipNotShown + "\nExecuted 1 test", want: "none"},
	} {
		if got, err := tip(tc.log); err != nil || got != tc.want {
			t.Errorf("tip(a log saying the tip was %s) = (%q, %v), want (%q, nil)", tc.name, got, err, tc.want)
		}
	}
}

// a log with no result line, a reworded one, or both fails: no result can rest on it, where the
// old reading took any log without the line as no tip
func TestTipFailsOnALogWithNoResultLineOrTwo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		log  string
	}{
		{name: "no result line", log: "Test Suite 'TapUITests' passed"},
		{name: "a result line reworded", log: "ciderui-tap: Safari's tip was closed"},
		{name: "both result lines", log: tipClosed + "\n" + tipNotShown},
	} {
		want := `the tap test's log holds not one of "ciderui-tap: Safari's tip closed" and "ciderui-tap: Safari's tip was not shown"`
		if got, err := tip(tc.log); err == nil || err.Error() != want {
			t.Errorf("tip(a log with %s) = (%q, %v), want (%q, %q)", tc.name, got, err, "", want)
		}
	}
}

// TapTests.swift prints the result lines Taps reads, and no other: a line reworded on one side
// would fail every run
func TestTapTestsPrintsTheResultLinesTapsReads(t *testing.T) {
	t.Parallel()
	source, err := os.ReadFile(filepath.Join("..", "..", "reference", "xcuitest", "UITests", "TapTests.swift"))
	if err != nil {
		t.Fatalf("read TapTests.swift: %v", err)
	}
	printed := regexp.MustCompile(`print\("(ciderui-tap:[^"]*)"\)`).FindAllStringSubmatch(string(source), -1)
	var got []string
	for _, match := range printed {
		got = append(got, match[1])
	}
	if want := []string{tipClosed, tipNotShown}; !slices.Equal(got, want) {
		t.Errorf("TapTests.swift's result lines = %q, want %q", got, want)
	}
}

// simctl as a test answers it: each call is kept, and the subcommand named in fail fails
type simctlDouble struct {
	calls   []string
	fail    map[string]error
	devices string
}

func (d *simctlDouble) call(args ...string) (string, error) {
	d.calls = append(d.calls, strings.Join(args, " "))
	if err := d.fail[args[0]]; err != nil {
		return "", err
	}
	if args[0] == "list" {
		return `{"devices":{"r":[` + d.devices + `]}}`, nil
	}
	return "", nil
}

// a booted simulator is shut down, then deleted, and the directory removed
func TestCleanUpShutsDownDeletesAndRemoves(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	simctl := &simctlDouble{fail: map[string]error{}, devices: `{"udid":"SIM-1","state":"Booted"}`}
	if err := cleanUp(simctl.call, "SIM-1", dir); err != nil {
		t.Fatalf("cleanUp(booted) error = %v, want nil", err)
	}
	if want := []string{"list devices -j", "shutdown SIM-1", "delete SIM-1"}; !slices.Equal(simctl.calls, want) {
		t.Errorf("cleanUp(booted) called simctl %q, want %q", simctl.calls, want)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("after cleanUp Stat(%s) error = %v, want %v", dir, err, os.ErrNotExist)
	}
}

// one not booted is deleted without a shutdown
func TestCleanUpDeletesASimulatorThatIsNotBooted(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	simctl := &simctlDouble{fail: map[string]error{}, devices: `{"udid":"SIM-1","state":"Shutdown"}`}
	if err := cleanUp(simctl.call, "SIM-1", dir); err != nil {
		t.Fatalf("cleanUp(not booted) error = %v, want nil", err)
	}
	if want := []string{"list devices -j", "delete SIM-1"}; !slices.Equal(simctl.calls, want) {
		t.Errorf("cleanUp(not booted) called simctl %q, want %q", simctl.calls, want)
	}
}

// a step that fails is joined with the others' errors, and the steps after it run: the simulator
// is still deleted and the directory removed
func TestCleanUpRunsEachStepThoughAnEarlierOneFails(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		fail    string
		devices string
		want    []string
	}{
		{name: "the shutdown", fail: "shutdown", devices: `{"udid":"SIM-1","state":"Booted"}`, want: []string{"list devices -j", "shutdown SIM-1", "delete SIM-1"}},
		{name: "the list", fail: "list", want: []string{"list devices -j", "delete SIM-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			simctl := &simctlDouble{fail: map[string]error{tc.fail: errors.New("simctl is not answering")}, devices: tc.devices}
			err := cleanUp(simctl.call, "SIM-1", dir)
			if err == nil || !strings.Contains(err.Error(), "simctl is not answering") {
				t.Errorf("cleanUp with %s failing error = %v, want it", tc.name, err)
			}
			if !slices.Equal(simctl.calls, tc.want) {
				t.Errorf("cleanUp with %s failing called simctl %q, want %q", tc.name, simctl.calls, tc.want)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("after cleanUp Stat(%s) error = %v, want %v", dir, err, os.ErrNotExist)
			}
		})
	}
}

// no simulator made: nothing is asked of simctl, and the directory alone is removed
func TestCleanUpRemovesTheDirectoryAloneWhenNoSimulatorWasMade(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	simctl := &simctlDouble{fail: map[string]error{}}
	if err := cleanUp(simctl.call, "", dir); err != nil {
		t.Fatalf("cleanUp(no simulator) error = %v, want nil", err)
	}
	if len(simctl.calls) != 0 {
		t.Errorf("cleanUp(no simulator) called simctl %q, want nothing", simctl.calls)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("after cleanUp Stat(%s) error = %v, want %v", dir, err, os.ErrNotExist)
	}
}

// a device is booted where simctl lists it under that udid in the state Booted: shut down, or another
// udid, is not
func TestIsDeviceBootedIsTrueForADeviceBootedAlone(t *testing.T) {
	t.Parallel()

	simctlJSON := []byte(`{
		"devices": {
			"com.apple.CoreSimulator.SimRuntime.iOS-26-0": [
				{"udid": "UDID-BOOTED", "state": "Booted"},
				{"udid": "UDID-SHUTDOWN", "state": "Shutdown"}
			]
		}
	}`)

	for _, tc := range []struct {
		name string
		udid string
		want bool
	}{
		{name: "booted", udid: "UDID-BOOTED", want: true},
		{name: "shutdown", udid: "UDID-SHUTDOWN", want: false},
		{name: "missing", udid: "UDID-MISSING", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := isDeviceBooted(simctlJSON, tc.udid)
			if err != nil {
				t.Fatalf("isDeviceBooted(%s) error = %v, want nil", tc.udid, err)
			}
			if got != tc.want {
				t.Errorf("isDeviceBooted(a list with %s) = %v, want %v", tc.udid, got, tc.want)
			}
		})
	}
}

// a list simctl wrote that is no JSON is the error, naming simctl's command
func TestIsDeviceBootedNamesSimctlsCommandForAListItCannotRead(t *testing.T) {
	t.Parallel()
	if _, err := isDeviceBooted([]byte(`{not json`), "UDID-BOOTED"); err == nil || !strings.HasPrefix(err.Error(), "simctl list devices: ") {
		t.Errorf("isDeviceBooted(a list that is no JSON) = %v, want an error starting %q", err, "simctl list devices: ")
	}
}

// run gives what a command wrote to its output and its error as one, the command running in the
// environment it was given
func TestRunGivesACommandsOutputAndErrorAsOneInTheEnvironmentGiven(t *testing.T) {
	got, err := run([]string{"TAP_ONLY=kept"}, "/bin/sh", "-c", `printf 'first\n%s\n' "[$TAP_ONLY]"; printf 'second\n' >&2`)
	if want := "first\n[kept]\nsecond\n"; err != nil || got != want {
		t.Errorf("run(sh -c …) in an environment of TAP_ONLY alone = (%q, %v), want (%q, nil)", got, err, want)
	}
}

// a command that fails fails run naming it, its arguments, its exit code and the last of what it wrote
func TestRunFailsNamingTheCommandItsExitCodeAndItsOutput(t *testing.T) {
	_, err := run(nil, "/bin/sh", "-c", `i=0; while [ $i -lt 7000 ]; do printf x; i=$((i+1)); done; printf 'the tail\n'; exit 3`)
	want := "/bin/sh -c " + `i=0; while [ $i -lt 7000 ]; do printf x; i=$((i+1)); done; printf 'the tail\n'; exit 3` + " exited 3:\n"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("run(sh -c … exiting 3) error = %v, want one starting %q", err, want)
	} else if output := strings.TrimPrefix(err.Error(), want); len(output) != 6000 || !strings.HasSuffix(output, strings.Repeat("x", 5991)+"the tail\n") {
		t.Errorf("run(sh -c … writing 7000 characters and a tail) kept %d characters ending %q, want the last 6000", len(output), output[max(0, len(output)-12):])
	}
}
