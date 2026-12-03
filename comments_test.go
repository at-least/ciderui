package ciderui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var decisionTag = regexp.MustCompile(`^@(invariant|trap|external): `)

var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func TestCommentsCarryDecisionTags(t *testing.T) {
	for _, file := range repositoryFiles(t) {
		if file == "go/lucide/lucide.go" || file == "scripts/build-lucide/main.go" || strings.HasPrefix(file, "dist/") || strings.HasPrefix(file, "zola/static/") {
			continue
		}
		var problems []string
		switch {
		case path.Ext(file) == ".go":
			var err error
			problems, err = goCommentTags(file, readOrFatal(t, file))
			if err != nil {
				t.Fatal(err)
			}
		case path.Ext(file) == ".css":
			for _, comment := range cssComment.FindAllString(readOrFatal(t, file), -1) {
				first := strings.TrimSpace(strings.TrimPrefix(comment, "/*"))
				if !decisionTag.MatchString(first) {
					problems = append(problems, fmt.Sprintf("%s: %q carries no @invariant/@trap/@external tag", file, first))
				}
			}
		case path.Ext(file) == ".js":
			problems = lineCommentTags(file, readOrFatal(t, file), "//")
		case strings.HasSuffix(file, "Dockerfile"):
			problems = lineCommentTags(file, readOrFatal(t, file), "#")
		}
		for _, problem := range problems {
			t.Error(problem)
		}
	}
}

func readOrFatal(t *testing.T, file string) string {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// @invariant: a doc above an unexported declaration is a decision and carries
// its tag itself
func goCommentTags(file, src string) ([]string, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	if ast.IsGenerated(parsed) {
		return nil, nil
	}
	free := map[*ast.CommentGroup]bool{parsed.Doc: true}
	specNames := func(spec ast.Spec) []*ast.Ident {
		switch typed := spec.(type) {
		case *ast.TypeSpec:
			return []*ast.Ident{typed.Name}
		case *ast.ValueSpec:
			return typed.Names
		}
		return nil
	}
	hasExported := func(idents []*ast.Ident) bool {
		for _, ident := range idents {
			if ident.IsExported() {
				return true
			}
		}
		return false
	}
	for _, decl := range parsed.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Doc == nil {
			continue
		}
		var idents []*ast.Ident
		for _, spec := range genDecl.Specs {
			idents = append(idents, specNames(spec)...)
		}
		if hasExported(idents) {
			free[genDecl.Doc] = true
		}
	}
	ast.Inspect(parsed, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			if typed.Doc != nil && typed.Name.IsExported() {
				free[typed.Doc] = true
			}
		case *ast.TypeSpec:
			if typed.Doc != nil && typed.Name.IsExported() {
				free[typed.Doc] = true
			}
		case *ast.ValueSpec:
			if typed.Doc != nil && hasExported(typed.Names) {
				free[typed.Doc] = true
			}
		case *ast.Field:
			if typed.Doc != nil && hasExported(typed.Names) {
				free[typed.Doc] = true
			}
		}
		return true
	})
	var problems []string
	for _, group := range parsed.Comments {
		if free[group] {
			continue
		}
		first := strings.TrimSpace(group.List[0].Text[2:])
		// @external: an Example's Output comment is the test framework's
		// assertion, not a comment
		if strings.HasPrefix(first, "Output:") {
			continue
		}
		// @external: a build constraint is the toolchain's line, not a comment
		if strings.HasPrefix(group.List[0].Text, "//go:build ") {
			continue
		}
		if !decisionTag.MatchString(first) {
			problems = append(problems, fmt.Sprintf("%s: %q carries no @invariant/@trap/@external tag", fset.Position(group.Pos()), first))
		}
	}
	return problems, nil
}

// @invariant: lines inside template literals or block comments are page-JS payload, and unclosed ones fail.
func lineCommentTags(file, text, mark string) []string {
	var problems []string
	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(file+": "+format, args...))
	}
	scanner, inComment, tagged := scan{inTemplate: false, inBlockComment: false}, false, false
	for i, line := range strings.Split(text, "\n") {
		wasPayload := scanner.inTemplate || scanner.inBlockComment
		scanner = scanner.line(line)
		if wasPayload {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, mark) {
			if !inComment {
				inComment, tagged = true, decisionTag.MatchString(strings.TrimSpace(strings.TrimPrefix(trimmed, mark)))
			}
			continue
		}
		if trimmed == "" {
			continue
		}
		if inComment && !tagged {
			fail("line %d: a comment carries no @invariant/@trap/@external tag", i+1)
		}
		inComment = false
	}
	if scanner.inTemplate || scanner.inBlockComment {
		fail("a template literal or block comment left open, or backticks the scanner misread")
	}
	if inComment && !tagged {
		fail("a comment at the end carries no @invariant/@trap/@external tag")
	}
	return problems
}

// @external: only backticks outside strings, regexes, and comments toggle template literals; slashes open regexes only in expression-start position.
type scan struct{ inTemplate, inBlockComment bool }

func (s scan) line(text string) scan {
	const (
		code = iota
		single
		double
		template
		block
		regular
	)
	state := code
	switch {
	case s.inTemplate:
		state = template
	case s.inBlockComment:
		state = block
	}
	last := byte(' ')
	for i := 0; i < len(text); i++ {
		char := text[i]
		switch state {
		case block:
			if char == '*' && i+1 < len(text) && text[i+1] == '/' {
				state = code
				i++
			}
		case single:
			if char == '\\' {
				i++
			} else if char == '\'' {
				state = code
			}
		case double:
			if char == '\\' {
				i++
			} else if char == '"' {
				state = code
			}
		case template:
			if char == '\\' {
				i++
			} else if char == '`' {
				state = code
			}
		case regular:
			if char == '\\' {
				i++
			} else if char == '/' {
				state = code
				for i+1 < len(text) && text[i+1] >= 'a' && text[i+1] <= 'z' {
					i++
				}
			}
		case code:
			switch {
			case char == '\'':
				state = single
			case char == '"':
				state = double
			case char == '`':
				state = template
			case char == '/' && i+1 < len(text) && text[i+1] == '/':
				return scan{inTemplate: false, inBlockComment: false}
			case char == '/' && i+1 < len(text) && text[i+1] == '*':
				state = block
			case char == '/' && !(last == ')' || last == ']' || last == '}' || last == '.' ||
				last == '\'' || last == '"' || last == '`' || last >= '0' && last <= '9' ||
				last >= 'A' && last <= 'Z' || last == '_' || last >= 'a' && last <= 'z'):
				state = regular
			}
			if state == code && char != ' ' && char != '\t' {
				last = char
			}
		}
	}
	return scan{inTemplate: state == template, inBlockComment: state == block}
}

func TestLineCommentTagsFail(t *testing.T) {
	if got := lineCommentTags("a.js", "// @trap: a rejected way\nconst x = 1;\n", "//"); got != nil {
		t.Errorf("a tagged comment: %q", got)
	}
	if got := lineCommentTags("a.js", "// plain\nconst x = 1;\n", "//"); len(got) != 1 {
		t.Errorf("an untagged comment: %q", got)
	}
	payload := "const page = `<script>\n// the page's own comment, payload\n</script>`;\n// @external: after it\n"
	if got := lineCommentTags("probe.js", payload, "//"); got != nil {
		t.Errorf("a template literal's comment lines: %q", got)
	}
	if got := lineCommentTags("a.js", "// plain\nconst s = `open\n", "//"); len(got) != 2 {
		t.Errorf("an open template literal: %q", got)
	}
	if got := lineCommentTags("Dockerfile", "# @external: the image\nRUN x\n", "#"); got != nil {
		t.Errorf("a Dockerfile's tagged comment: %q", got)
	}
	regex := "// @invariant: before it\nconst paths = [...html.matchAll(/['`](\\.{1,2}\\/[^'`\\n]*)['`]/g)];\n"
	if got := lineCommentTags("probes.js", regex, "//"); got != nil {
		t.Errorf("backticks inside a regular expression: %q", got)
	}
	interpolated := "const run = `(async () => {\n  const w = ${frame('tabs')};\n  // payload\n})();`;\n"
	if got := lineCommentTags("run.js", interpolated, "//"); got != nil {
		t.Errorf("an interpolation inside a template literal: %q", got)
	}
	block := "/* a block comment with a ` inside */\n// @trap: after it\n"
	if got := lineCommentTags("a.js", block, "//"); got != nil {
		t.Errorf("a block comment on one line: %q", got)
	}
	division := "const half = width / 2 / 1;\n// @external: after it\n"
	if got := lineCommentTags("a.js", division, "//"); got != nil {
		t.Errorf("division read as a regular expression: %q", got)
	}
}

func TestGoCommentTags(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "package doc and exported godoc allowed untagged",
			src: "// Package sample documents the package.\n" +
				"package sample\n\n" +
				"// ExportedType holds an exported field.\n" +
				"type ExportedType struct {\n" +
				"\t// ExportedField needs no tag.\n" +
				"\tExportedField int\n" +
				"}\n\n" +
				"type (\n" +
				"\t// GroupedType needs no tag.\n" +
				"\tGroupedType int\n" +
				")\n\n" +
				"// ExportedVar needs no tag.\n" +
				"var ExportedVar = 1\n\n" +
				"var (\n" +
				"\t// GroupedVar needs no tag.\n" +
				"\tGroupedVar = 2\n" +
				")\n\n" +
				"// ExportedFunc needs no tag.\n" +
				"func ExportedFunc() {}\n",
			want: nil,
		},
		{
			name: "unexported declarations with decision tags allowed",
			src: "package sample\n\n" +
				"// @invariant: tagged unexported type doc.\n" +
				"type hiddenType struct {\n" +
				"\t// @trap: tagged unexported field doc.\n" +
				"\thiddenField int\n" +
				"}\n\n" +
				"// @external: tagged unexported var doc.\n" +
				"var hiddenVar = 1\n\n" +
				"// @invariant: tagged unexported func doc.\n" +
				"func hiddenFunc() {\n" +
				"\t// @trap: tagged body comment.\n" +
				"}\n",
			want: nil,
		},
		{
			name: "unexported declaration docs and body comment without tag flagged",
			src: "package sample\n\n" +
				"// plain type doc\n" +
				"type hiddenType struct {\n" +
				"\t// plain field doc\n" +
				"\thiddenField int\n" +
				"}\n\n" +
				"// plain var doc\n" +
				"var hiddenVar = 1\n\n" +
				"// plain func doc\n" +
				"func hiddenFunc() {}\n\n" +
				"func ExportedFunc() {\n" +
				"\t// plain body comment\n" +
				"}\n",
			want: []string{
				`sample.go:3:1: "plain type doc" carries no @invariant/@trap/@external tag`,
				`sample.go:5:2: "plain field doc" carries no @invariant/@trap/@external tag`,
				`sample.go:9:1: "plain var doc" carries no @invariant/@trap/@external tag`,
				`sample.go:12:1: "plain func doc" carries no @invariant/@trap/@external tag`,
				`sample.go:16:2: "plain body comment" carries no @invariant/@trap/@external tag`,
			},
		},
		{
			name: "generated file header exempts untagged comments",
			src: "// Code generated by tool; DO NOT EDIT.\n\n" +
				"package sample\n\n" +
				"// plain comment in generated file\n" +
				"func hiddenFunc() {\n" +
				"\t// plain body comment in generated file\n" +
				"}\n",
			want: nil,
		},
		{
			name: "build constraint and example output comments exempt",
			src: "//go:build linux\n\n" +
				"package sample\n\n" +
				"func Example() {\n" +
				"\t// Output: ok\n" +
				"}\n",
			want: nil,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := goCommentTags("sample.go", testCase.src)
			if err != nil {
				t.Fatalf("goCommentTags(%q) unexpected error: %v", testCase.name, err)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("goCommentTags(%q) = %q, want %q", testCase.name, got, testCase.want)
			}
		})
	}

	if got, err := goCommentTags("broken.go", "package"); err == nil {
		t.Errorf("goCommentTags(\"broken.go\", \"package\") = (%q, nil), want parse error", got)
	}
}
