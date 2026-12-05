package pictures

import "testing"

// @invariant: a picture whose hash is not its record's is kept for a reader to see, a new one (no record) too.
// Verifying, it fails the run; recording, it is the record's change, shown and not refused
func judge(recorded, hash string, recording bool) (keep, fail bool) {
	keep = hash != recorded
	return keep, keep && !recording
}

func TestJudgeKeepsAPictureUnlikeItsRecordAndFailsItWhenVerifying(t *testing.T) {
	for _, tc := range []struct {
		name               string
		recorded, hash     string
		recording          bool
		wantKeep, wantFail bool
	}{
		{name: "as recorded, verifying", recorded: "a1", hash: "a1", recording: false, wantKeep: false, wantFail: false},
		{name: "as recorded, recording", recorded: "a1", hash: "a1", recording: true, wantKeep: false, wantFail: false},
		{name: "changed, verifying", recorded: "a1", hash: "b2", recording: false, wantKeep: true, wantFail: true},
		{name: "changed, recording", recorded: "a1", hash: "b2", recording: true, wantKeep: true, wantFail: false},
		{name: "no record, verifying", recorded: "", hash: "b2", recording: false, wantKeep: true, wantFail: true},
		{name: "no record, recording", recorded: "", hash: "b2", recording: true, wantKeep: true, wantFail: false},
	} {
		if keep, fail := judge(tc.recorded, tc.hash, tc.recording); keep != tc.wantKeep || fail != tc.wantFail {
			t.Errorf("%s: judge(%q, %q, %t) = (keep %t, fail %t), want (keep %t, fail %t)", tc.name, tc.recorded, tc.hash, tc.recording, keep, fail, tc.wantKeep, tc.wantFail)
		}
	}
}
