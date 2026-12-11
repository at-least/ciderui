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

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestTheSwitchesAndTheImagesCommandKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	got := []string{ChromeEnv, ContainerEnv, ImageTest}
	want := []string{"CIDERUI_CHROME", "CIDERUI_CONTAINER", "go run ./scripts/docker go test -count=1 -tags browser"}
	if !slices.Equal(got, want) {
		t.Errorf("ChromeEnv, ContainerEnv and ImageTest are %q, want %q", got, want)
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
