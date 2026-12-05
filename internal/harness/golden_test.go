package harness

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/records"
)

// @external: btnHint is the hint btn's failures carry: the command that re-records it, at its package
const btnHint = "UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./components/console/btn"

func TestRecordHintNamesTheCommandAtThePartsPackage(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(kit.Root, "components", "console", "btn")
	if got := recordHint(records.ChromiumRecord, dir); got != btnHint {
		t.Errorf("recordHint(%s) = %q, want %q", dir, got, btnHint)
	}
}

func TestGoldenRecorderWritesAKeyRecordedAgainInItsPlace(t *testing.T) {
	t.Parallel()
	var recorder goldenRecorder
	recorder.record("icon | .cui-btn > svg & path | 1200 | fill", "currentColor")
	recorder.record("type | .cui-btn | 1200 | font-family", "\"Noto Sans TC\", 繁體")
	// @invariant: recording an existing key again updates its value in place without moving its key position
	recorder.record("icon | .cui-btn > svg & path | 1200 | fill", "rgb(29, 29, 31)")
	want := "{\n" +
		" \"icon | .cui-btn > svg & path | 1200 | fill\": \"rgb(29, 29, 31)\",\n" +
		" \"type | .cui-btn | 1200 | font-family\": \"\\\"Noto Sans TC\\\", 繁體\"\n" +
		"}\n"
	if got := string(recorder.bytes()); got != want {
		t.Errorf("goldenRecorder.bytes() =\n%s\nwant:\n%s", got, want)
	}
}

func TestParseGoldenReadsTheRecordsValues(t *testing.T) {
	t.Parallel()
	raw := []byte("{\n \"a | .cui-btn | 1200 | color\": \"red\",\n \"a | .cui-btn | 900 | display\": \"flex\"\n}\n")
	want := map[string]string{"a | .cui-btn | 1200 | color": "red", "a | .cui-btn | 900 | display": "flex"}
	got, err := parseGolden("btn/golden.json", raw)
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("parseGolden(two values) = (%v, %v), want (%v, nil)", got, err, want)
	}
}

func TestParseGoldenNamesTheFileInItsError(t *testing.T) {
	t.Parallel()
	_, err := parseGolden("/tmp/btn/golden.json", []byte("{bad"))
	if err == nil || !strings.HasPrefix(err.Error(), "/tmp/btn/golden.json: ") {
		t.Errorf("parseGolden({bad) = %v, want an error naming /tmp/btn/golden.json", err)
	}
}

func TestLoadGoldenTreatsAMissingFileAsAnEmptyRecord(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	got, err := loadGolden(filepath.Join(dir, "golden.json"))
	if err != nil || len(got) != 0 {
		t.Errorf("loadGolden(missing) = (%v, %v), want (empty map, nil)", got, err)
	}
}

// @invariant: recording keeps each value under its key and holds none
func TestTakeRecordingKeepsEachReadValueUnderItsGoldenKey(t *testing.T) {
	t.Parallel()
	rec := newRecord(true, "btn", nil, chromiumGolden, btnHint)
	chk := Check{Target: ".cui-btn", Props: []string{"color", "display"}}
	holds := rec.take("default", chk, 1200, map[string]string{"color": "red", "display": "flex", "gap": "8px"})
	if len(holds) != 0 {
		t.Errorf("take(recording) = %+v, want nothing held", holds)
	}
	want := ojson.Object{
		{Key: "default | .cui-btn | 1200 | color", Value: ojson.String("red")},
		{Key: "default | .cui-btn | 1200 | display", Value: ojson.String("flex")},
	}
	if !slices.Equal(rec.recorder.entries, want) {
		t.Errorf("take(recording) recorded %+v, want %+v", rec.recorder.entries, want)
	}
}

// @invariant: verifying holds each prop read to the record's value, and a prop with none recorded to the command
// that records it
func TestTakeVerifyingHoldsEachReadValueToTheRecord(t *testing.T) {
	t.Parallel()
	rec := newRecord(false, "btn", map[string]string{"default | .cui-btn | 1200 | display": "inline-flex"}, chromiumGolden, btnHint)
	chk := Check{Target: ".cui-btn", Props: []string{"display", "gap"}}
	got := rec.take("default", chk, 1200, map[string]string{"display": "flex", "gap": "8px"})
	want := []assertion{
		{
			name: "btn default: .cui-btn at 1200px display is held to its recorded value in golden.json (" + chk.Golden + ")",
			got:  "flex",
			want: "inline-flex",
		},
		{
			name: "btn default: .cui-btn at 1200px gap has a value recorded in golden.json (" + btnHint + ")",
			got:  "none",
			want: "recorded",
		},
	}
	if !slices.Equal(got, want) {
		t.Errorf("take(verifying) = %+v, want %+v", got, want)
	}
}

// @invariant: unused names each recorded value no check read, with the command that records the file anew: a
// stale record's failure is the one place its reader learns that a check was removed or renamed
func TestGoldenVerifierNamesEachValueNoCheckRead(t *testing.T) {
	t.Parallel()
	verifier := newGoldenVerifier("btn", map[string]string{
		"z-unused | .cui-btn | 1200 | color":    "rgb(0, 0, 0)",
		"default | .cui-btn | 1200 | display":   "inline-flex",
		"a-unused | .cui-btn | 390 | font-size": "14px",
		"m-unused | .cui-btn | 900 | gap":       "8px",
	}, chromiumGolden, btnHint)
	verifier.check("default", Check{Target: ".cui-btn", Props: []string{"display"}}, 1200, map[string]string{"display": "flex"})
	want := []string{
		`btn golden.json holds "a-unused | .cui-btn | 390 | font-size", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "m-unused | .cui-btn | 900 | gap", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "z-unused | .cui-btn | 1200 | color", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
	}
	// @invariant: a map's keys come in any order, so one sorted answer may be luck: twenty are not (one in six each, of three)
	for range 20 {
		if got := verifier.unused(); !slices.Equal(got, want) {
			t.Errorf("unused() = %q, want %q in that order", got, want)
			break
		}
	}
}

// @invariant: a recording's run writes what its cases read to the record's path
func TestEndRunRecordingWritesWhatTheCasesRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "golden.json")
	rec := newRecord(true, "btn", nil, chromiumGolden, btnHint)
	rec.take("default", Check{Target: ".cui-btn", Props: []string{"color"}}, 1200, map[string]string{"color": "red"})
	rec.endRun(t, 1, 0, "", path)
	got, err := os.ReadFile(path)
	want := rec.recorder.bytes()
	if err != nil || string(got) != string(want) {
		t.Errorf("endRun(recording, one case passed) wrote (%q, %v) to %s, want %q", got, err, path, want)
	}
}

// @invariant: a verification that read every recorded value ends without a failure, the whole of it or under -run
func TestEndRunVerificationPassesWhenEveryValueWasRead(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "golden.json")
	chk := Check{Target: ".cui-btn", Props: []string{"color"}}
	for _, tc := range []struct {
		name      string
		runFilter string
	}{
		{name: "whole"},
		{name: "under -run", runFilter: "TestCases/default"},
	} {
		rec := newRecord(false, "btn", map[string]string{"default | .cui-btn | 1200 | color": "red"}, chromiumGolden, btnHint)
		rec.take("default", chk, 1200, map[string]string{"color": "red"})
		rec.endRun(t, 1, 0, tc.runFilter, path)
	}
}
