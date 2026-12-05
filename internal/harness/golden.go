package harness

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/at-least/ciderui/internal/ojson"
)

type assertion struct {
	name string
	got  string
	want string
}

func parseGolden(path string, raw []byte) (map[string]string, error) {
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return values, nil
}

// @invariant: golden.json matches JSON.stringify(values, null, 1) plus newline, updating existing keys in place (decision 53).
type goldenRecorder struct {
	entries ojson.Object
}

func (r *goldenRecorder) record(key, val string) {
	r.entries = r.entries.With(ojson.Member{Key: key, Value: ojson.String(val)})
}

func (r *goldenRecorder) bytes() []byte {
	return append(ojson.Marshal(r.entries), '\n')
}

// @external: goldenVerifier holds the record's file, to name it, and the hint that records it.
type goldenVerifier struct {
	part   string
	file   string
	hint   string
	values map[string]string
	used   map[string]bool
}

func newGoldenVerifier(part string, values map[string]string, file, hint string) *goldenVerifier {
	return &goldenVerifier{
		part:   part,
		file:   file,
		hint:   hint,
		values: values,
		used:   make(map[string]bool, len(values)),
	}
}

func (v *goldenVerifier) check(caseName string, chk Check, width int, got map[string]string) []assertion {
	label := checkLabel(v.part, caseName, chk, width)
	out := make([]assertion, len(chk.Props))
	for i, prop := range chk.Props {
		key := goldenKey(caseName, chk, width, prop)
		v.used[key] = true
		want, ok := v.values[key]
		if !ok {
			out[i] = assertion{
				name: fmt.Sprintf("%s %s has a value recorded in %s (%s)", label, prop, v.file, v.hint),
				got:  "none",
				want: "recorded",
			}
			continue
		}
		out[i] = assertion{
			name: fmt.Sprintf("%s %s is held to its recorded value in %s (%s)", label, prop, v.file, chk.Golden),
			got:  got[prop],
			want: want,
		}
	}
	return out
}

// @invariant: unused names each recorded value no check read, with the command that records the file anew: a
// stale record's failure is the one place its reader learns that a check was removed or renamed
func (v *goldenVerifier) unused() []string {
	var messages []string
	for key := range maps.Keys(v.values) {
		if v.used[key] {
			continue
		}
		messages = append(messages, fmt.Sprintf("%s %s holds %q, which no check reads (a check was removed or renamed): re-record the file with %s", v.part, v.file, key, v.hint))
	}
	slices.Sort(messages)
	return messages
}
