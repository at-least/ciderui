package pictures

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/records"
)

const recordCommand = records.ChromiumRecord + " ./test/pictures"

// file: where the picture is saved, relative to the repository's root, when it is unlike its record
type picture struct{ name, hash, file string }

// compare holds a run's pictures to their record: the names whose hash is not the record's (one with no record
// too), in the order taken, and the record's names no picture took, sorted
func compare(recorded map[string]string, taken []picture) (changed []picture, unseen []string) {
	took := make(map[string]bool, len(taken))
	for _, p := range taken {
		took[p.name] = true
		if p.hash != recorded[p.name] {
			changed = append(changed, p)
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

type recordPlan struct {
	save     []picture // each written to its file
	failures []string
	notes    []string
	record   []byte // pictures.json anew; nil when verifying
}

// planRecord decides what a run writes and says. Every changed picture is saved, recording or not; a recording
// writes the record from the pictures taken, dropping a name with no example, which only a verifying run holds
// against it
func planRecord(recording bool, recorded map[string]string, taken []picture) recordPlan {
	changed, unseen := compare(recorded, taken)
	plan := recordPlan{save: changed, failures: nil, notes: nil, record: nil}
	if recording {
		for _, p := range changed {
			plan.notes = append(plan.notes, fmt.Sprintf("%spx: recorded anew, see %s", p.name, p.file))
		}
		seen := make(ojson.Object, 0, len(taken))
		for _, p := range taken {
			seen = append(seen, ojson.Member{Key: p.name, Value: ojson.String(p.hash)})
		}
		plan.record = append(ojson.Marshal(seen), '\n')
		return plan
	}
	for _, p := range changed {
		plan.failures = append(plan.failures, fmt.Sprintf("%spx: the picture changed, see %s (if meant: %s)", p.name, p.file, recordCommand))
	}
	if len(unseen) > 0 {
		plan.failures = append(plan.failures, fmt.Sprintf("every name in pictures.json has an example: %s (want )", strings.Join(unseen, " ")))
	}
	return plan
}

func names(pictures []picture) []string {
	var got []string
	for _, p := range pictures {
		got = append(got, p.name)
	}
	return got
}

func TestAPictureIsChangedWhenItsHashIsNotItsRecordsOrItHasNoRecordAndARecordNoPictureTookIsUnseen(t *testing.T) {
	for _, tc := range []struct {
		name        string
		recorded    map[string]string
		taken       []picture
		wantChanged []string
		wantUnseen  []string
	}{
		{name: "as recorded", recorded: map[string]string{"a": "a1"}, taken: []picture{{"a", "a1", ""}}, wantChanged: nil, wantUnseen: nil},
		{name: "unlike its record", recorded: map[string]string{"a": "a1"}, taken: []picture{{"a", "b2", ""}}, wantChanged: []string{"a"}, wantUnseen: nil},
		{name: "no record", recorded: map[string]string{}, taken: []picture{{"a", "b2", ""}}, wantChanged: []string{"a"}, wantUnseen: nil},
		{name: "changed in the order taken", recorded: map[string]string{"a": "a1", "b": "b1"}, taken: []picture{{"b", "x", ""}, {"a", "y", ""}}, wantChanged: []string{"b", "a"}, wantUnseen: nil},
		{name: "records no picture took, sorted", recorded: map[string]string{"c": "c1", "a": "a1", "b": "b1"}, taken: []picture{{"b", "b1", ""}}, wantChanged: nil, wantUnseen: []string{"a", "c"}},
	} {
		changed, unseen := compare(tc.recorded, tc.taken)
		if !slices.Equal(names(changed), tc.wantChanged) || !slices.Equal(unseen, tc.wantUnseen) {
			t.Errorf("%s: compare(%v, %v) = (%q, %q), want (%q, %q)", tc.name, tc.recorded, tc.taken, names(changed), unseen, tc.wantChanged, tc.wantUnseen)
		}
	}
}

func TestARecordingSavesEachChangedPictureAndWritesTheRecordOfThePicturesTakenWithoutFailing(t *testing.T) {
	recorded := map[string]string{"a": "a1", "gone": "g1"}
	taken := []picture{{"b", "b1", "changed/b.png"}, {"a", "a2", "changed/a.png"}}
	plan := planRecord(true, recorded, taken)
	if got, want := names(plan.save), []string{"b", "a"}; !slices.Equal(got, want) {
		t.Errorf("save = %q, want %q", got, want)
	}
	if plan.failures != nil {
		t.Errorf("failures = %q, want none", plan.failures)
	}
	if want := []string{"bpx: recorded anew, see changed/b.png", "apx: recorded anew, see changed/a.png"}; !slices.Equal(plan.notes, want) {
		t.Errorf("notes = %q, want %q", plan.notes, want)
	}
	if got, want := string(plan.record), string(ojson.Marshal(ojson.Object{{Key: "b", Value: ojson.String("b1")}, {Key: "a", Value: ojson.String("a2")}}))+"\n"; got != want {
		t.Errorf("record = %q, want %q", got, want)
	}
}

func TestAVerifyingRunSavesEachChangedPictureAndFailsOnItAndOnARecordNoPictureTook(t *testing.T) {
	recorded := map[string]string{"a": "a1", "c": "c1", "b": "b1"}
	taken := []picture{{"a", "a2", "changed/a.png"}}
	plan := planRecord(false, recorded, taken)
	if got, want := names(plan.save), []string{"a"}; !slices.Equal(got, want) {
		t.Errorf("save = %q, want %q", got, want)
	}
	want := []string{
		"apx: the picture changed, see changed/a.png (if meant: " + recordCommand + ")",
		"every name in pictures.json has an example: b c (want )",
	}
	if !slices.Equal(plan.failures, want) {
		t.Errorf("failures = %q, want %q", plan.failures, want)
	}
	if plan.notes != nil || plan.record != nil {
		t.Errorf("notes = %q, record = %q, want neither", plan.notes, plan.record)
	}
}

func TestAVerifyingRunAsRecordedSavesNothingAndPasses(t *testing.T) {
	plan := planRecord(false, map[string]string{"a": "a1"}, []picture{{"a", "a1", "changed/a.png"}})
	if plan.save != nil || plan.failures != nil || plan.notes != nil || plan.record != nil {
		t.Errorf("planRecord = %+v, want nothing to do", plan)
	}
}
