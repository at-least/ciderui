package ciderui

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func partStylesheets(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("components/*/*/*.css")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("the repository holds no part's stylesheet")
	}
	return paths
}

// a stylesheet read from the working tree, where the sources alone are: the module embeds theme.css,
// utilities.css and the built dist, which every test reads through css or Assets
func source(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestNoPartHasAHeader(t *testing.T) {
	for _, p := range partStylesheets(t) {
		if strings.HasPrefix(strings.TrimSpace(source(t, p)), "/*") {
			t.Errorf("%s opens with a comment", p)
		}
	}
}

func TestTypeStepsAtTheMdBreakpoint(t *testing.T) {
	md := regexp.MustCompile(`--breakpoint-md: (\d+px);`).FindStringSubmatch(css("theme.css"))[1]
	steps := regexp.MustCompile(`width >= (\d+px)`).FindAllStringSubmatch(source(t, "type.css"), -1)
	if len(steps) == 0 {
		t.Fatal("type.css has no step")
	}
	for _, step := range steps {
		if step[1] != md {
			t.Errorf("type.css steps at %s, md: at %s", step[1], md)
		}
	}
}

func TestNoPartResetsItsMarginOverAContainer(t *testing.T) {
	for _, path := range partStylesheets(t) {
		text := source(t, path)
		part := strings.TrimSuffix(filepath.Base(path), ".css")
		at := strings.Index(text, "\n  .cui-"+part+" {\n")
		if at < 0 {
			continue
		}
		block, _, _ := strings.Cut(text[at+1:], "\n  }\n")
		for _, line := range strings.Split(block, "\n") {
			if line == "    margin: 0;" {
				t.Errorf("%s: .cui-%s sets %s", path, part, strings.TrimSpace(line))
			}
		}
	}
}

func TestBtnIconRuleAddsNoSpecificity(t *testing.T) {
	if !strings.Contains(source(t, "components/site/btn/btn.css"), ":where(.cui-btn) > :where(*)") {
		t.Error("components/site/btn/btn.css: .cui-btn's child fallback must sit behind :where(.cui-btn) > :where(*) (rule 4)")
	}
}

func TestReadSelectorTakesAValueOfADataAttributeAlone(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		selector string
		want     []taking
	}{
		{".cui-a[data-v]", []taking{{class: "cui-a", attr: "data-v", value: "", anyValue: true}}},
		{".cui-a[datav],.cui-a[title]", nil},
	} {
		if _, got, err := readSelector(row.selector); err != nil || !slices.Equal(got, row.want) {
			t.Errorf("readSelector(%s) takes %+v (%v), want %+v: only a data-* attribute's value is a class's to take", row.selector, got, err, row.want)
		}
	}
}

func TestReadSelectorNamesTheKitsClassesAlone(t *testing.T) {
	t.Parallel()

	for _, row := range []struct {
		selector string
		want     []string
	}{
		{".cui-a .cui-b", []string{"cui-a", "cui-b"}},
		{".cuix", nil},
		{".cui-a_b", nil},
		{`.cui-a\:hover`, nil},
	} {
		if got, _, err := readSelector(row.selector); err != nil || !slices.Equal(got, row.want) {
			t.Errorf("readSelector(%s) names %q (%v), want %q: a kit class is cui- and a name of letters, digits and dashes", row.selector, got, err, row.want)
		}
	}
}

func TestReadSelectorTakesAnEscapedBracketInAValue(t *testing.T) {
	t.Parallel()

	const selector = `.cui-a[data-v=a\]b]`
	want := []taking{{class: "cui-a", attr: "data-v", value: "a]b", anyValue: false}}
	if _, got, err := readSelector(selector); err != nil || !slices.Equal(got, want) {
		t.Errorf("readSelector(%s) takes %+v (%v), want %+v: an escaped ] is the value's, not the selector's end", selector, got, err, want)
	}
}

func TestClipQuotesUpTo120BytesWhole(t *testing.T) {
	t.Parallel()

	whole := strings.Repeat("x", 120)
	if got := clip(whole); got != whole {
		t.Errorf("clip of 120 bytes = %q, want them whole", got)
	}
	if got, want := clip(whole+"y"), whole+"…"; got != want {
		t.Errorf("clip of 121 bytes = %q, want the first 120 and …", got)
	}
}
