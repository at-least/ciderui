package lintconfig

import (
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
	"honnef.co/go/tools/simple"
	"honnef.co/go/tools/staticcheck"
	"honnef.co/go/tools/stylecheck"
)

// TestStaticcheckChecksAreItsDefaultsLessST1005 fails if a staticcheck upgrade adds new NonDefault checks silently under "all".
func TestStaticcheckChecksAreItsDefaultsLessST1005(t *testing.T) {
	b, err := os.ReadFile("../../.golangci.yml")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Linters struct {
			Settings struct {
				Staticcheck struct {
					Checks []string `yaml:"checks"`
				} `yaml:"staticcheck"`
			} `yaml:"settings"`
		} `yaml:"linters"`
	}
	if err := yaml.Unmarshal(b, &config); err != nil {
		t.Fatal(err)
	}
	want := []string{"all", "-QF*"}
	for _, a := range slices.Concat(simple.Analyzers, staticcheck.Analyzers, stylecheck.Analyzers) {
		if a.Doc.NonDefault && a.Analyzer.Name != "ST1003" && a.Analyzer.Name != "ST1016" {
			want = append(want, "-"+a.Analyzer.Name)
		}
	}
	want = append(want, "-ST1005")
	got := config.Linters.Settings.Staticcheck.Checks
	if !slices.Equal(got, want) {
		t.Errorf("staticcheck checks = %q, want %q", got, want)
	}
}
