package harness

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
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

// a recording holds no read to the record it replaces
func (r partRound) judge(tb testing.TB, readings []reading) {
	tb.Helper()
	for _, read := range readings {
		want, held := r.recorded[read.key]
		switch {
		case read.key == "":
			check.Equal(tb, read.name, r.compared(read.got), r.compared(read.want))
		case r.recording:
		case !held:
			check.Equal(tb, fmt.Sprintf("%s has a value recorded in %s (%s)", read.name, r.file, r.hint), "none", "recorded")
		default:
			check.Equal(tb, fmt.Sprintf("%s is held to its recorded value in %s (%s)", read.name, r.file, read.reason), r.compared(read.got), r.compared(want))
		}
	}
}

// a key read again keeps its first place and takes its last value
func recordOf(readings []reading) ojson.Object {
	var record ojson.Object
	for _, read := range readings {
		if read.key != "" {
			record = record.With(ojson.Member{Key: read.key, Value: ojson.String(read.got)})
		}
	}
	return record
}

// a stale record's failure is the one place its reader learns that a check was removed or renamed
func staleLines(part, file, hint string, recorded map[string]string, record ojson.Object) []string {
	var lines []string
	for key := range maps.Keys(recorded) {
		if record.Get(key) != nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %s holds %q, which no check reads (a check was removed or renamed): re-record the file with %s", part, file, key, hint))
	}
	slices.Sort(lines)
	return lines
}

func (r partRound) end(tb testing.TB, ran []casePlan, failed int, readings []reading) {
	tb.Helper()
	record := recordOf(readings)
	switch planRecord(len(ran), failed, r.runFilter, r.recording) {
	case refusedRun:
		tb.Fatalf("components: -run %s matches no case's name", r.runFilter)
	case holdRecord:
		tb.Errorf("components: %s not written: %d case(s) failed", r.file, failed)
	case writeRecord:
		// golden.json keeps the shape the Node probes wrote, JSON.stringify(values, null, 1) plus a newline, so a record is rewritten byte for byte (decision 53).
		must(tb, os.WriteFile(r.path, append(ojson.Marshal(record), '\n'), 0o644))
	case readStale:
		for _, line := range staleLines(r.part, r.file, r.hint, r.recorded, record) {
			check.Hold(tb, false, line)
		}
	case leaveRecord:
	}
}
