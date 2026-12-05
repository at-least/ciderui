package harness

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/ojson"
)

func parseGolden(path string, raw []byte) (map[string]string, error) {
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return values, nil
}

// @invariant: a golden check's reads are kept under their keys, recording or not: a key read again keeps its place
// and takes the later value. A verification alone holds each to the record
func (r *run) holdToRecord(tb testing.TB, label, caseName string, chk Check, width int, got map[string]string) {
	tb.Helper()
	for _, prop := range chk.Props {
		key := goldenKey(caseName, chk, width, prop)
		r.read = r.read.With(ojson.Member{Key: key, Value: ojson.String(got[prop])})
		if r.recording {
			continue
		}
		want, held := r.recorded[key]
		if !held {
			check.Equal(tb, fmt.Sprintf("%s %s has a value recorded in %s (%s)", label, prop, r.file, r.hint), "none", "recorded")
			continue
		}
		check.Equal(tb, fmt.Sprintf("%s %s is held to its recorded value in %s (%s)", label, prop, r.file, chk.Golden), r.compared(got[prop]), r.compared(want))
	}
}

// @invariant: staleLines names each recorded value no check read, with the command that records the file anew: a
// stale record's failure is the one place its reader learns that a check was removed or renamed
func staleLines(part, file, hint string, recorded map[string]string, read ojson.Object) []string {
	var lines []string
	for key := range maps.Keys(recorded) {
		if read.Get(key) != nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %s holds %q, which no check reads (a check was removed or renamed): re-record the file with %s", part, file, key, hint))
	}
	slices.Sort(lines)
	return lines
}

func (r *run) end(tb testing.TB, ran, failed int, runFilter, path string) {
	tb.Helper()
	switch planRecord(ran, failed, runFilter, r.recording) {
	case refusedRun:
		tb.Fatalf("components: -run %s matches no case's name", runFilter)
	case holdRecord:
		tb.Errorf("components: %s not written: %d case(s) failed", filepath.Base(path), failed)
	case writeRecord:
		// @invariant: golden.json keeps the shape the Node probes wrote, JSON.stringify(values, null, 1) plus a newline, so a record is rewritten byte for byte (decision 53).
		must(tb, os.WriteFile(path, append(ojson.Marshal(r.read), '\n'), 0o644))
	case readStale:
		for _, line := range staleLines(r.part, r.file, r.hint, r.recorded, r.read) {
			check.Hold(tb, false, line)
		}
	case leaveRecord:
	}
}
