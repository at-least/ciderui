package records

import (
	"slices"
	"testing"
)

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

func TestTheSwitchesTheSafariCommandAndTheDirectoryKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	got := []string{ChromeEnv, SafariEnv, ContainerEnv, SafariRecord, ChangedPicturesDir}
	want := []string{"CIDERUI_CHROME", "CIDERUI_SAFARI", "CIDERUI_CONTAINER", "UPDATE_GOLDEN=1 go run ./scripts/safari", "test/pictures-changed"}
	if !slices.Equal(got, want) {
		t.Errorf("ChromeEnv, SafariEnv, ContainerEnv, SafariRecord and ChangedPicturesDir are %q, want %q", got, want)
	}
}

func TestInImageRefusesAValueButOneNamingTheImage(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value, err string
		want       bool
	}{
		{value: "", want: false},
		{value: "1", want: true},
		{value: "true", err: "CIDERUI_CONTAINER=true is refused: test/Dockerfile's image sets it to 1"},
	} {
		got, err := InImage(tc.value)
		if got != tc.want || errText(err) != tc.err {
			t.Errorf("InImage(%q) = (%v, %v), want (%v, %q)", tc.value, got, err, tc.want, tc.err)
		}
	}
}
