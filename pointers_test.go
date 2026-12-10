package ciderui

import (
	"maps"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const pathExtension = `\.(?:md|css|go|mjs|js|json|html|swift|yml|ts)`

var (
	backtickedPath = regexp.MustCompile("`([\\w./@*-]+(?:" + pathExtension + `|/))` + "`")
	repositoryPath = regexp.MustCompile(`(?:^|[^\w./-])((?:components|reference|scripts|test|go|swift)/[\w./-]*` + pathExtension + `)\b`)
	designCite     = regexp.MustCompile(`(TypedHTML(?:'s)? )?\b([Dd]ecision|[Rr]ule)s? (\d{1,3}(?:(?:, | and )\d{1,3}\b)*)`)
	namedClass     = regexp.MustCompile(`(?:^|[^\w/-])(cui-[a-z][\w-]*)(\*?)`)
	citedNumber    = regexp.MustCompile(`\d+`)
	numberedItem   = regexp.MustCompile(`(?m)^(\d+)\. \*\*(Withdrawn)?`)
)

func number(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		panic(err)
	}
	return n
}

// git ls-files skips .claude/worktrees, and --others catches untracked files before git add.
func repositoryFiles(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// backticked paths in documents must exist on disk, so removed files are written without backticks.
func stalePaths(file, text string, names, exists map[string]bool) []string {
	var stale []string
	check := func(target string) {
		if strings.HasPrefix(target, "/") || strings.Contains(target, "@") {
			return
		}
		clean := strings.TrimSuffix(target, "/")
		if strings.Contains(clean, "*") {
			matches := func(pattern string) bool {
				for name := range exists {
					if ok, err := path.Match(pattern, name); err != nil {
						panic(err)
					} else if ok {
						return true
					}
				}
				return false
			}
			if !matches(path.Join(path.Dir(file), clean)) && !matches(path.Clean(clean)) && !slices.Contains(stale, target) {
				stale = append(stale, target)
			}
			return
		}
		if exists[path.Join(path.Dir(file), clean)] || exists[path.Clean(clean)] {
			return
		}
		if !strings.Contains(clean, "/") && names[clean] {
			return
		}
		if !slices.Contains(stale, target) {
			stale = append(stale, target)
		}
	}
	if strings.HasSuffix(file, ".md") {
		for _, m := range backtickedPath.FindAllStringSubmatch(text, -1) {
			check(m[1])
		}
	}
	for _, m := range repositoryPath.FindAllStringSubmatch(text, -1) {
		check(m[1])
	}
	return stale
}

type designCounts struct {
	decisions int
	rules     int
	withdrawn []int
}

func staleCites(text string, counts designCounts) []string {
	var stale []string
	for line := range strings.Lines(text) {
		saysWithdrawn := strings.Contains(strings.ToLower(line), "withdrawn")
		for _, m := range designCite.FindAllStringSubmatch(line, -1) {
			// swift-typed-html's DESIGN.md, not this one, cited in one form so that none is read as this one's
			if m[1] == "TypedHTML's " {
				stale = append(stale, m[0]+` (write "TypedHTML decision")`)
			}
			if m[1] != "" {
				continue
			}
			isDecision := strings.EqualFold(m[2], "decision")
			limit := counts.rules
			if isDecision {
				limit = counts.decisions
			}
			for _, digits := range citedNumber.FindAllString(m[3], -1) {
				n := number(digits)
				gone := isDecision && slices.Contains(counts.withdrawn, n) && !saysWithdrawn
				if n < 1 || n > limit || gone {
					stale = append(stale, m[0])
				}
			}
		}
	}
	return stale
}

func staleClasses(text string, classes map[string]bool) []string {
	var stale []string
	for line := range strings.Lines(text) {
		if strings.Contains(strings.ToLower(line), "withdrawn") {
			continue
		}
		for _, m := range namedClass.FindAllStringSubmatch(line, -1) {
			held := classes[m[1]]
			if m[2] != "" {
				held = slices.ContainsFunc(slices.Collect(maps.Keys(classes)), func(class string) bool { return strings.HasPrefix(class, m[1]) })
			}
			if !held {
				stale = append(stale, m[1]+m[2])
			}
		}
	}
	return stale
}

func TestStalePathsAndCitesFail(t *testing.T) {
	exists := map[string]bool{"a/here.css": true, "here.css": true}
	names := map[string]bool{"elsewhere.html": true}
	got := stalePaths("a/doc.md", "`here.css` `elsewhere.html` `/v/url.css` `pkg@1/x.js` `gone.css` `a/gone/` `*.css` `a/*.css` `gone/*.css` test/gone.mjs", names, exists)
	if want := []string{"gone.css", "a/gone/", "gone/*.css", "test/gone.mjs"}; !slices.Equal(got, want) {
		t.Errorf("stalePaths: %q, want %q", got, want)
	}
	if got = stalePaths("a/code.go", "`gone.css`", names, exists); got != nil {
		t.Errorf("stalePaths outside a document reads a backticked name: %q", got)
	}
	got = staleCites("decision 3\nrule 2\ndecision 25, 2026-11-06\nrule 15\nsee decision 7\ndecisions 7 and 8 withdrawn\nTypedHTML decision 40\ndecision 100\nTypedHTML's decision 3\n", designCounts{decisions: 25, rules: 14, withdrawn: []int{7}})
	if want := []string{"rule 15", "decision 7", "decision 100", `TypedHTML's decision 3 (write "TypedHTML decision")`}; !slices.Equal(got, want) {
		t.Errorf("staleCites: %q, want %q", got, want)
	}
	got = staleClasses("`cui-btn` `cui-btn-*` `--cui-gone` `cui-tile` `cui-docs-*`\n`cui-gone` withdrawn\n", map[string]bool{"cui-btn": true, "cui-btn-icon": true})
	if want := []string{"cui-tile", "cui-docs-*"}; !slices.Equal(got, want) {
		t.Errorf("staleClasses: %q, want %q", got, want)
	}
}

func TestOneReadme(t *testing.T) {
	for _, file := range repositoryFiles(t) {
		if path.Base(file) == "README.md" && file != "README.md" {
			t.Errorf("%s: an agent's document takes another name", file)
		}
	}
}

func TestPathsAndCitesResolve(t *testing.T) {
	raw, err := os.ReadFile("DESIGN.md")
	if err != nil {
		t.Fatal(err)
	}
	design := string(raw)
	decisionsAt := strings.Index(design, "## Decisions")
	rulesAt := strings.Index(design, "## Rules")
	tokensAt := strings.Index(design, "## The token contract")
	if decisionsAt < 0 || rulesAt < 0 || tokensAt < 0 {
		t.Fatal("DESIGN.md lost a heading this test finds its numbers by")
	}
	items := numberedItem.FindAllStringSubmatch(design[decisionsAt:], -1)
	decisions := len(items)
	rules := len(numberedItem.FindAllString(design[rulesAt:tokensAt], -1))
	var withdrawn []int
	for _, m := range items {
		if m[2] != "" {
			withdrawn = append(withdrawn, number(m[1]))
		}
	}
	if decisions == 0 || rules == 0 || len(withdrawn) == 0 {
		t.Fatalf("read %d decisions, %d rules, %d withdrawn from DESIGN.md", decisions, rules, len(withdrawn))
	}

	files := repositoryFiles(t)
	names := map[string]bool{}
	exists := map[string]bool{}
	for _, file := range files {
		names[path.Base(file)] = true
		for at := file; at != "."; at = path.Dir(at) {
			exists[at] = true
		}
	}
	classes := embeddedKit().sets[setBoth].classSet
	for _, file := range files {
		switch {
		case file == "pointers_test.go", strings.HasPrefix(file, "dist/"), strings.Contains(file, "/results/"), strings.Contains(file, "/records/"):
			continue
		case !slices.Contains([]string{".md", ".go", ".css", ".js", ".swift", ".sh", ".ts"}, path.Ext(file)):
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		for _, p := range stalePaths(file, text, names, exists) {
			t.Errorf("%s names %s, which does not exist", file, p)
		}
		for _, cite := range staleCites(text, designCounts{decisions: decisions, rules: rules, withdrawn: withdrawn}) {
			t.Errorf("%s cites %s: not in DESIGN.md, or withdrawn", file, cite)
		}
		if file == "DESIGN.md" || file == "README.md" {
			for _, class := range staleClasses(text, classes) {
				t.Errorf("%s names %s, which the kit does not hold", file, class)
			}
		}
	}
}
