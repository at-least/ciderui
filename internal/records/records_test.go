package records

import (
	"slices"
	"testing"
)

// a switch is off unset or empty and on at "1"; any other value is refused with its name, the value
// and what the switch is for, never read as off
func TestSwitchRefusesAValueThatIsNeitherEmptyNorOne(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value   string
		want    bool
		wantErr string
	}{
		{value: "", want: false, wantErr: ""},
		{value: "1", want: true, wantErr: ""},
		{value: "true", want: false, wantErr: "CIDERUI_CHROME=true is refused: the image with Chrome"},
		{value: "0", want: false, wantErr: "CIDERUI_CHROME=0 is refused: the image with Chrome"},
		{value: " 1", want: false, wantErr: "CIDERUI_CHROME= 1 is refused: the image with Chrome"},
	} {
		got, err := Switch("CIDERUI_CHROME", tc.value, "the image with Chrome")
		if gotErr := errText(err); got != tc.want || gotErr != tc.wantErr {
			t.Errorf("Switch(CIDERUI_CHROME, %q) = (%t, %q), want (%t, %q)", tc.value, got, gotErr, tc.want, tc.wantErr)
		}
	}
}

// UPDATE_GOLDEN=true verifies nothing in silence: the refusal names the command that re-records
func TestRecordingRefusesAValueButOneWithTheCommandThatRecords(t *testing.T) {
	t.Parallel()
	command := ChromiumRecord + " ./components/site/btn"
	for _, tc := range []struct {
		value   string
		want    bool
		wantErr string
	}{
		{value: "", want: false, wantErr: ""},
		{value: "1", want: true, wantErr: ""},
		{value: "true", want: false, wantErr: "UPDATE_GOLDEN=true is refused: a record is re-recorded by UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./components/site/btn"},
	} {
		got, err := Recording(tc.value, command)
		if gotErr := errText(err); got != tc.want || gotErr != tc.wantErr {
			t.Errorf("Recording(%q) = (%t, %q), want (%t, %q)", tc.value, got, gotErr, tc.want, tc.wantErr)
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// a command line and the docs spell these: scripts/safari and scripts/gate read the switches by them
func TestTheSwitchesTheSafariCommandAndTheDirectoryKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	got := []string{ChromeEnv, SafariEnv, SafariRecord, ChangedPicturesDir}
	want := []string{"CIDERUI_CHROME", "CIDERUI_SAFARI", "UPDATE_GOLDEN=1 go run ./scripts/safari", "test/pictures-changed"}
	if !slices.Equal(got, want) {
		t.Errorf("ChromeEnv, SafariEnv, SafariRecord and ChangedPicturesDir are %q, want %q", got, want)
	}
}
