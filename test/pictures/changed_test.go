package pictures

import "testing"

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
