package ciderui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestNoPartHasAHeader(t *testing.T) {
	for _, p := range cssFiles() {
		if strings.HasPrefix(p, "components/") && strings.HasPrefix(strings.TrimSpace(css(p)), "/*") {
			t.Errorf("%s opens with a comment", p)
		}
	}
}

func TestTypeStepsAtTheMdBreakpoint(t *testing.T) {
	md := regexp.MustCompile(`--breakpoint-md: (\d+px);`).FindStringSubmatch(css("theme.css"))[1]
	steps := regexp.MustCompile(`width >= (\d+px)`).FindAllStringSubmatch(css("type.css"), -1)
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
	for _, path := range cssFiles() {
		if !strings.HasPrefix(path, "components/") {
			continue
		}
		text := css(path)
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
	if !strings.Contains(css("components/site/btn/btn.css"), ":where(.cui-btn) > :where(*)") {
		t.Error("components/site/btn/btn.css: .cui-btn's child fallback must sit behind :where(.cui-btn) > :where(*) (rule 4)")
	}
}
