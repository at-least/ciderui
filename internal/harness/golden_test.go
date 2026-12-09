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

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/records"
)

var btnHint = records.ChromiumRecord + " ./components/console/btn"

func TestRecordHintNamesTheCommandAtThePartsPackage(t *testing.T) {
	t.Parallel()
	root := filepath.FromSlash("/a/checkout")
	dir := filepath.Join(root, "components", "console", "btn")
	if got := recordHint(records.ChromiumRecord, root, dir); got != btnHint {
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

func TestTakeCaseVerifyingFailsAReadUnlikeItsRecordAndAReadWithNone(t *testing.T) {
	t.Parallel()
	testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{{Target: ".cui-btn", Props: []string{"display", "gap", "color"}, Golden: "kit layout"}}}
	recorded := map[string]string{
		"default | .cui-btn | 1200 | display": "inline-flex",
		"default | .cui-btn | 1200 | color":   "red",
	}
	_, heard := takeOn(t, partRound{part: "btn", file: chromiumGolden, hint: btnHint, recorded: recorded}, testCase, &fakePage{read: map[string]string{"display": "flex", "gap": "8px", "color": "red"}})
	want := []string{
		"btn default: .cui-btn at 1200px display is held to its recorded value in golden.json (kit layout): flex (want inline-flex)",
		"btn default: .cui-btn at 1200px gap has a value recorded in golden.json (" + btnHint + "): none (want recorded)",
	}
	if !slices.Equal(heard, want) {
		t.Errorf("takeCase(verifying display, gap, color) failed with %q, want %q", heard, want)
	}
}

func TestStaleLinesNamesEachRecordedValueNoCheckRead(t *testing.T) {
	t.Parallel()
	recorded := map[string]string{
		"z-unused | .cui-btn | 1200 | color":    "rgb(0, 0, 0)",
		"default | .cui-btn | 1200 | display":   "inline-flex",
		"a-unused | .cui-btn | 390 | font-size": "14px",
		"m-unused | .cui-btn | 900 | gap":       "8px",
	}
	record := ojson.Object{{Key: "default | .cui-btn | 1200 | display", Value: ojson.String("")}}
	want := []string{
		`btn golden.json holds "a-unused | .cui-btn | 390 | font-size", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "m-unused | .cui-btn | 900 | gap", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
		`btn golden.json holds "z-unused | .cui-btn | 1200 | color", which no check reads (a check was removed or renamed): re-record the file with ` + btnHint,
	}
	// a map's keys come in any order, so one sorted answer may be luck: twenty are not (one in six each, of three)
	for range 20 {
		if got := staleLines("btn", chromiumGolden, btnHint, recorded, record); !slices.Equal(got, want) {
			t.Errorf("staleLines(four recorded, one read) = %q, want %q in that order", got, want)
			break
		}
	}
}

func TestEndRecordingWritesTheRecordedReadsAKeyReadAgainInItsPlace(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "golden.json")
	readings := []reading{
		{propWant: propWant{key: "icon | .cui-btn > svg & path | 1200 | fill"}, got: "currentColor"},
		{propWant: propWant{name: "btn icon: .cui-btn at 1200px width is apple.com's", want: "12px"}, got: "12px"},
		{propWant: propWant{key: "type | .cui-btn | 1200 | font-family"}, got: "\"Noto Sans TC\", 繁體"},
		{propWant: propWant{key: "icon | .cui-btn > svg & path | 1200 | fill"}, got: "rgb(29, 29, 31)"},
	}
	partRound{part: "btn", recording: true, file: chromiumGolden, hint: btnHint, path: path}.end(t, []casePlan{{}, {}}, 0, readings)
	want := "{\n" +
		" \"icon | .cui-btn > svg & path | 1200 | fill\": \"rgb(29, 29, 31)\",\n" +
		" \"type | .cui-btn | 1200 | font-family\": \"\\\"Noto Sans TC\\\", 繁體\"\n" +
		"}\n"
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("end(recording, two cases passed) wrote (%q, %v) to %s, want %q", got, err, path, want)
	}
}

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
		round := partRound{
			part: "btn", recording: tc.recording, runFilter: tc.runFilter, file: chromiumGolden, hint: btnHint, path: path,
			recorded: map[string]string{"default | .cui-btn | 1200 | color": "red", "removed | .cui-btn | 1200 | color": "red"},
		}
		readings := []reading{{propWant: propWant{key: "default | .cui-btn | 1200 | color"}, got: "red"}}
		heard := &failures{}
		halt := panicOf(func() { round.end(heard, make([]casePlan, tc.ran), tc.failed, readings) })
		if stopped := halt == any(halted); !slices.Equal(heard.lines, tc.want) || stopped != tc.wantHalt {
			t.Errorf("end(%s) told the test %q (stopped it: %t), want %q (stopped it: %t)", tc.name, heard.lines, stopped, tc.want, tc.wantHalt)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("end(%s) left a record at %s (stat: %v), want none written", tc.name, path, err)
		}
	}
}
