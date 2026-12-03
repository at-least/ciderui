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

type goldenVerifier struct {
	part   string
	values map[string]string
	used   map[string]bool
}

func newGoldenVerifier(part string, values map[string]string) *goldenVerifier {
	return &goldenVerifier{
		part:   part,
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
				name: fmt.Sprintf("%s %s has a golden value (UPDATE_GOLDEN=1)", label, prop),
				got:  "none",
				want: "recorded",
			}
			continue
		}
		out[i] = assertion{
			name: fmt.Sprintf("%s %s is golden (%s)", label, prop, chk.Golden),
			got:  got[prop],
			want: want,
		}
	}
	return out
}

func (v *goldenVerifier) unused() []assertion {
	var keys []string
	for key := range maps.Keys(v.values) {
		if !v.used[key] {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	out := make([]assertion, len(keys))
	for i, key := range keys {
		out[i] = assertion{
			name: fmt.Sprintf("%s golden.json's %q is read by a check", v.part, key),
			got:  "false",
			want: "true",
		}
	}
	return out
}
