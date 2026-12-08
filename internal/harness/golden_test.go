package harness

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/records"
)

// btnHint is the hint btn's failures carry: the command that re-records it, at its package
var btnHint = records.ChromiumRecord + " ./components/console/btn"

func TestRecordHintNamesTheCommandAtThePartsPackage(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(kit.Root, "components", "console", "btn")
	if got := recordHint(records.ChromiumRecord, dir); got != btnHint {
		t.Errorf("recordHint(%s) = %q, want %q", dir, got, btnHint)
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

// a record that cannot be read is the read's error: an empty record would fail every check as unrecorded
func TestLoadGoldenGivesTheReadSErrorForARecordItCannotRead(t *testing.T) {
	t.Parallel()
	got, err := loadGolden(t.TempDir())
	if got != nil || !errors.Is(err, syscall.EISDIR) {
		t.Errorf("loadGolden(a directory) = (%v, %v), want (nil, the read's error: it is a directory)", got, err)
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

// a verification holds each prop read to the record's value, and a prop with none recorded to the
// command that records it: the two lines a person reads
func TestCheckVerifyingFailsAReadUnlikeItsRecordAndAReadWithNone(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"display", "gap", "color"}, Golden: "kit layout"}
	current := &run{part: "btn", file: chromiumGolden, hint: btnHint, recorded: map[string]string{
		"default | .cui-btn | 1200 | display": "inline-flex",
		"default | .cui-btn | 1200 | color":   "red",
	}}
	heard := &failures{}
	current.check(heard, &fakePage{read: map[string]string{"display": "flex", "gap": "8px", "color": "red"}}, Case{Name: "default"}, chk, 1200)
	want := []string{
		"btn default: .cui-btn at 1200px display is held to its recorded value in golden.json (kit layout): flex (want inline-flex)",
		"btn default: .cui-btn at 1200px gap has a value recorded in golden.json (" + btnHint + "): none (want recorded)",
	}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("check(verifying display, gap, color) failed with %q, want %q", heard.lines, want)
	}
}

// staleLines names each recorded value no check read, with the command that records the file anew: a
// stale record's failure is the one place its reader learns that a check was removed or renamed
func TestStaleLinesNamesEachRecordedValueNoCheckRead(t *testing.T) {
	t.Parallel()
	recorded := map[string]string{
		"z-unused | .cui-btn | 1200 | color":    "rgb(0, 0, 0)",
		"default | .cui-btn | 1200 | display":   "inline-flex",
		"a-unused | .cui-btn | 390 | font-size": "14px",
		"m-unused | .cui-btn | 900 | gap":       "8px",
	}
	read := ojson.Object{{Key: "default | .cui-btn | 1200 | display", Value: ojson.String("")}}
	want := []string{
		`btn golden.json holds "a-unused | .cui-btn | 390 | font-size", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "m-unused | .cui-btn | 900 | gap", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "z-unused | .cui-btn | 1200 | color", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
	}
	// a map's keys come in any order, so one sorted answer may be luck: twenty are not (one in six each, of three)
	for range 20 {
		if got := staleLines("btn", chromiumGolden, btnHint, recorded, read); !slices.Equal(got, want) {
			t.Errorf("staleLines(four recorded, one read) = %q, want %q in that order", got, want)
			break
		}
	}
}

// a recording's run writes what its cases read to the record's path, in JSON.stringify(values, null, 1)'s
// shape with a newline: a key read again keeps its place and takes the later value
func TestEndRecordingWritesWhatTheCasesReadAKeyReadAgainInItsPlace(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "golden.json")
	current := &run{part: "btn", recording: true, file: chromiumGolden, hint: btnHint}
	icon := Check{Target: ".cui-btn > svg & path", Props: []string{"fill"}, Golden: "kit icon"}
	face := Check{Target: ".cui-btn", Props: []string{"font-family"}, Golden: "kit type"}
	current.holdToRecord(t, "", "icon", icon, 1200, map[string]string{"fill": "currentColor"})
	current.holdToRecord(t, "", "type", face, 1200, map[string]string{"font-family": "\"Noto Sans TC\", 繁體"})
	current.holdToRecord(t, "", "icon", icon, 1200, map[string]string{"fill": "rgb(29, 29, 31)"})
	current.end(t, 2, 0, "", path)
	want := "{\n" +
		" \"icon | .cui-btn > svg & path | 1200 | fill\": \"rgb(29, 29, 31)\",\n" +
		" \"type | .cui-btn | 1200 | font-family\": \"\\\"Noto Sans TC\\\", 繁體\"\n" +
		"}\n"
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("end(recording, two cases passed) wrote (%q, %v) to %s, want %q", got, err, path, want)
	}
}

// what a run's end tells its test and leaves on disk: a whole verification fails each stale value, one
// under -run fails none, a recording that lost a case writes nothing and says how many, and -run matching no case
// stops the test
func TestEndTellsTheTestWhatBecameOfTheRecord(t *testing.T) {
	t.Parallel()
	stale := `btn golden.json holds "removed | .cui-btn | 1200 | color", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint
	for _, tc := range []struct {
		name      string
		recording bool
		ran       int
		failed    int
		runFilter string
		want      []string
		wantHalt  bool
	}{
		{name: "whole verification", ran: 2, want: []string{stale}},
		{name: "verification under -run", ran: 1, runFilter: "TestCases/default"},
		{name: "recording, two cases failed", recording: true, ran: 3, failed: 2, want: []string{"components: golden.json not written: 2 case(s) failed"}},
		{name: "-run matching no case", runFilter: "TestCases/defualt", want: []string{"components: -run TestCases/defualt matches no case's name"}, wantHalt: true},
	} {
		path := filepath.Join(t.TempDir(), "golden.json")
		current := &run{
			part: "btn", recording: tc.recording, file: chromiumGolden, hint: btnHint,
			recorded: map[string]string{"default | .cui-btn | 1200 | color": "red", "removed | .cui-btn | 1200 | color": "red"},
			read:     ojson.Object{{Key: "default | .cui-btn | 1200 | color", Value: ojson.String("red")}},
		}
		heard := &failures{}
		halt := panicOf(func() { current.end(heard, tc.ran, tc.failed, tc.runFilter, path) })
		if stopped := halt == any(halted); !slices.Equal(heard.lines, tc.want) || stopped != tc.wantHalt {
			t.Errorf("end(%s) told the test %q (stopped it: %t), want %q (stopped it: %t)", tc.name, heard.lines, stopped, tc.want, tc.wantHalt)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("end(%s) left a record at %s (stat: %v), want none written", tc.name, path, err)
		}
	}
}
