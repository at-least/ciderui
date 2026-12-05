package pictures

import "testing"

// @invariant: a picture whose hash is not its record's is changed, a new one (no record) too: it is kept for a
// reader to see. Whether it fails the run is the run's: a verifying one fails, a recording one shows it
func changed(recorded, hash string) bool {
	return hash != recorded
}

func TestAPictureIsChangedWhenItsHashIsNotItsRecordsOrItHasNoRecord(t *testing.T) {
	for _, tc := range []struct {
		name           string
		recorded, hash string
		want           bool
	}{
		{name: "as recorded", recorded: "a1", hash: "a1", want: false},
		{name: "unlike its record", recorded: "a1", hash: "b2", want: true},
		{name: "no record", recorded: "", hash: "b2", want: true},
	} {
		if got := changed(tc.recorded, tc.hash); got != tc.want {
			t.Errorf("%s: changed(%q, %q) = %t, want %t", tc.name, tc.recorded, tc.hash, got, tc.want)
		}
	}
}
