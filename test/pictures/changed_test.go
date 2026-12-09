package pictures

import (
	"slices"
	"testing"
)

type picture struct{ name, hash string }

// compare holds a run's pictures to their record: the names whose hash is not the record's (one with no record
// too), in the order taken, and the record's names no picture took, sorted
func compare(recorded map[string]string, taken []picture) (changed, unseen []string) {
	took := make(map[string]bool, len(taken))
	for _, p := range taken {
		took[p.name] = true
		if p.hash != recorded[p.name] {
			changed = append(changed, p.name)
		}
	}
	for name := range recorded {
		if !took[name] {
			unseen = append(unseen, name)
		}
	}
	slices.Sort(unseen)
	return changed, unseen
}

func TestAPictureIsChangedWhenItsHashIsNotItsRecordsOrItHasNoRecordAndARecordNoPictureTookIsUnseen(t *testing.T) {
	for _, tc := range []struct {
		name        string
		recorded    map[string]string
		taken       []picture
		wantChanged []string
		wantUnseen  []string
	}{
		{name: "as recorded", recorded: map[string]string{"a": "a1"}, taken: []picture{{"a", "a1"}}, wantChanged: nil, wantUnseen: nil},
		{name: "unlike its record", recorded: map[string]string{"a": "a1"}, taken: []picture{{"a", "b2"}}, wantChanged: []string{"a"}, wantUnseen: nil},
		{name: "no record", recorded: map[string]string{}, taken: []picture{{"a", "b2"}}, wantChanged: []string{"a"}, wantUnseen: nil},
		{name: "changed in the order taken", recorded: map[string]string{"a": "a1", "b": "b1"}, taken: []picture{{"b", "x"}, {"a", "y"}}, wantChanged: []string{"b", "a"}, wantUnseen: nil},
		{name: "records no picture took, sorted", recorded: map[string]string{"c": "c1", "a": "a1", "b": "b1"}, taken: []picture{{"b", "b1"}}, wantChanged: nil, wantUnseen: []string{"a", "c"}},
	} {
		changed, unseen := compare(tc.recorded, tc.taken)
		if !slices.Equal(changed, tc.wantChanged) || !slices.Equal(unseen, tc.wantUnseen) {
			t.Errorf("%s: compare(%v, %v) = (%q, %q), want (%q, %q)", tc.name, tc.recorded, tc.taken, changed, unseen, tc.wantChanged, tc.wantUnseen)
		}
	}
}
