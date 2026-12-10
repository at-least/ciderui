package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"
)

type memoryImporter map[string]*types.Package

func (m memoryImporter) Import(importPath string) (*types.Package, error) {
	pkg, ok := m[importPath]
	if !ok {
		return nil, fmt.Errorf("unknown import %q", importPath)
	}
	return pkg, nil
}

type memoryChecker struct {
	fileSet *token.FileSet
	imports memoryImporter
}

func (c memoryChecker) check(t *testing.T, importPath, src string) (*ast.File, *types.Package, *types.Info) {
	t.Helper()
	filename := path.Base(importPath) + ".go"
	parsed, err := parser.ParseFile(c.fileSet, filename, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}
	config := types.Config{Importer: c.imports}
	pkg, err := config.Check(importPath, c.fileSet, []*ast.File{parsed}, info)
	if err != nil {
		t.Fatalf("typecheck %s: %v", importPath, err)
	}
	c.imports[importPath] = pkg
	return parsed, pkg, info
}

// analysistest.Run shells out to go list through go/packages; type-checking in memory runs no outside program.
func analyzeConsumerBody(t *testing.T, body string) []string {
	t.Helper()
	memory := memoryChecker{
		fileSet: token.NewFileSet(),
		imports: make(memoryImporter),
	}
	memory.check(t, "github.com/at-least/ciderui/go/site",
		"package site\n\ntype Btn struct {\n\tLabel string\n\tFullWidth bool\n}\n")
	memory.check(t, "github.com/at-least/ciderui/go/console",
		"package console\n\ntype ConsoleBanner struct {\n\tTitle string\n\tActions []string\n}\n")
	memory.check(t, "github.com/at-least/ciderui/internal/kit",
		"package kit\n\ntype Example struct {\n\tName string\n\tHTML string\n}\n")

	storeSrc := "package store\n\nimport (\n" +
		"\t\"github.com/at-least/ciderui/go/console\"\n" +
		"\t\"github.com/at-least/ciderui/go/site\"\n" +
		"\t\"github.com/at-least/ciderui/internal/kit\"\n" +
		")\n\n" +
		"var _ = []any{site.Btn{Label: \"\", FullWidth: false}, console.ConsoleBanner{Title: \"\", Actions: nil}, kit.Example{Name: \"\", HTML: \"\"}}\n\n" +
		"type order struct{ ID, Note string }\n\n" +
		"func render() {\n\t" + body + "\n}\n"
	parsed, pkg, info := memory.check(t, "example.com/store", storeSrc)

	exhaustruct, err := newExhaustructAnalyzer()
	if err != nil {
		t.Fatalf("newExhaustructAnalyzer() unexpected error: %v", err)
	}
	var diagnostics []string
	pass := &analysis.Pass{
		Analyzer:  exhaustruct,
		Fset:      memory.fileSet,
		Files:     []*ast.File{parsed},
		Pkg:       pkg,
		TypesInfo: info,
		ResultOf: map[*analysis.Analyzer]any{
			inspect.Analyzer: inspector.New([]*ast.File{parsed}),
		},
		Report: func(diag analysis.Diagnostic) {
			pos := memory.fileSet.Position(diag.Pos)
			diagnostics = append(diagnostics, fmt.Sprintf("%s:%d:%d: %s", pos.Filename, pos.Line, pos.Column, diag.Message))
		},
	}
	if _, err := exhaustruct.Run(pass); err != nil {
		t.Fatalf("exhaustruct.Run: %v", err)
	}
	return diagnostics
}

func runWithCompile(compile func(entry, out string) error, args ...string) (int, string) {
	var stderr bytes.Buffer
	code := run(args, &stderr, func(io.Writer, []string) int { return 0 }, compile)
	return code, stderr.String()
}

// holdHere makes each file under a directory of its own and makes it the working directory: css names
// the directories it reads as given
func holdHere(t *testing.T, files ...string) {
	t.Helper()
	dir := t.TempDir()
	for _, file := range files {
		target := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("package pages\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
}

func TestExitCodeIsThreeForADiagnosticAndOneForAFailure(t *testing.T) {
	failed := errors.New("analysis skipped due to errors in package")
	missing := []analysis.Diagnostic{{Message: "site.Btn is missing field FullWidth"}}
	for _, row := range []struct {
		name       string
		loadErrors int
		roots      []*checker.Action
		want       int
	}{
		{"a package with each field", 0, []*checker.Action{{IsRoot: true}}, 0},
		{"a diagnostic on a package named", 0, []*checker.Action{{IsRoot: true, Diagnostics: missing}}, 3},
		{"a diagnostic on a dependency alone", 0, []*checker.Action{{IsRoot: true, Deps: []*checker.Action{{Diagnostics: missing}}}}, 0},
		{"a package that did not load", 1, nil, 1},
		{"a package the analysis failed on", 0, []*checker.Action{{IsRoot: true, Err: failed}}, 1},
		{"a dependency the analysis failed on", 0, []*checker.Action{{IsRoot: true, Deps: []*checker.Action{{Err: failed}}}}, 1},
		{"a diagnostic and a package the analysis failed on", 0, []*checker.Action{{IsRoot: true, Diagnostics: missing}, {IsRoot: true, Err: failed}}, 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			graph := &checker.Graph{Roots: row.roots}
			if got := exitCode(row.loadErrors, graph); got != row.want {
				t.Errorf("exitCode(%d, a graph of %s) = %d, want %d", row.loadErrors, row.name, got, row.want)
			}
		})
	}
}

func TestExhaustructFlagsEachKitLiteralThatLeavesAFieldOutAndNoOtherLiteral(t *testing.T) {
	for _, row := range []struct {
		name string
		body string
		want []string
	}{
		{"a site literal with each field", `_ = site.Btn{Label: "Buy", FullWidth: false}`, nil},
		{"a site literal without one", `_ = site.Btn{Label: "Buy"}`, []string{"store.go:14:6: site.Btn is missing field FullWidth"}},
		{"a console literal with each field", `_ = console.ConsoleBanner{Title: "Paid", Actions: nil}`, nil},
		{"a console literal without one", `_ = console.ConsoleBanner{Title: "Paid"}`, []string{"store.go:14:6: console.ConsoleBanner is missing field Actions"}},
		{"a literal of the repository's own tooling, which leaves out what it does not use", `_ = kit.Example{Name: "primary"}`, nil},
		{"a literal of the site's own type", `_ = order{ID: "1"}`, nil},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := analyzeConsumerBody(t, row.body); !slices.Equal(got, row.want) {
				t.Errorf("the check on %s reported %q, want %q", row.body, got, row.want)
			}
		})
	}
}

func TestCSSLeavesNoTempDirBehindWhetherTailwindSucceedsOrFails(t *testing.T) {
	for _, row := range []struct {
		name    string
		compile error
	}{
		{"succeeds", nil},
		{"fails", errors.New("tailwindcss: exit status 1")},
	} {
		t.Run(row.name, func(t *testing.T) {
			holdHere(t, "pages/page.go")
			var tempDir string
			_, _ = runWithCompile(func(entry, _ string) error {
				tempDir = filepath.Dir(entry)
				return row.compile
			}, "css", "out.css", "pages")
			if _, statErr := os.Stat(tempDir); !errors.Is(statErr, os.ErrNotExist) {
				t.Errorf("os.Stat(%q) after Tailwind %s = %v, want os.ErrNotExist", tempDir, row.name, statErr)
			}
		})
	}
}

func TestRunExitsOneWhenItCannotWriteStderr(t *testing.T) {
	if code := run(nil, failingWriter{}, nil, nil); code != 1 {
		t.Errorf("run(nil) to a stderr that cannot be written exited %d, want 1", code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed pipe") }

func TestLoadErrorLinesGivesEachPackagesErrorsDependenciesFirstAndAModulesErrorOnce(t *testing.T) {
	t.Parallel()
	broken := &packages.Module{Path: "example.com/broken", Error: &packages.ModuleError{Err: "example.com/broken: no go.mod"}}
	dependency := &packages.Package{PkgPath: "example.com/broken/dep", Module: broken, Errors: []packages.Error{{Pos: "dep.go:1:1", Msg: "undefined: x", Kind: packages.TypeError}}}
	root := &packages.Package{
		PkgPath: "example.com/broken/root",
		Module:  broken,
		Errors:  []packages.Error{{Pos: "root.go:2:1", Msg: "undefined: y", Kind: packages.TypeError}},
		Imports: map[string]*packages.Package{"example.com/broken/dep": dependency},
	}
	got := loadErrorLines([]*packages.Package{root})
	want := []string{"dep.go:1:1: undefined: x", "example.com/broken: no go.mod", "root.go:2:1: undefined: y"}
	if !slices.Equal(got, want) {
		t.Errorf("loadErrorLines(root importing dep, one broken module) = %q, want %q", got, want)
	}
	if got := loadErrorLines(nil); len(got) != 0 {
		t.Errorf("loadErrorLines(nil) = %q, want none", got)
	}
}

// a file of a package with tests is in two packages, so one diagnostic reaches two actions; a dependency's and a
// failed package's are no package's the site named, checked
func TestDiagnosticLinesGivesADiagnosticOfAPackageNamedOnceWithItsRelatedLines(t *testing.T) {
	fset := token.NewFileSet()
	file := fset.AddFile("page.go", -1, 10)
	file.SetLines([]int{0, 5})
	page := &packages.Package{PkgPath: "example.com/site/page", Fset: fset}
	missing := []analysis.Diagnostic{{
		Pos:     file.Pos(0),
		Message: "site.Btn is missing field FullWidth",
		Related: []analysis.RelatedInformation{{Pos: file.Pos(5), Message: "the literal's type"}},
	}}
	other := []analysis.Diagnostic{{Pos: file.Pos(5), Message: "a dependency's or a failed package's"}}
	graph := &checker.Graph{Roots: []*checker.Action{
		{IsRoot: true, Package: page, Diagnostics: missing, Deps: []*checker.Action{{Package: page, Diagnostics: other}}},
		{IsRoot: true, Package: page, Diagnostics: missing},
		{IsRoot: true, Package: page, Diagnostics: other, Err: errors.New("analysis skipped due to errors in package")},
	}}
	want := []string{"page.go:1:1: site.Btn is missing field FullWidth\npage.go:2:1: \tthe literal's type"}
	if got := diagnosticLines(graph); !slices.Equal(got, want) {
		t.Errorf("diagnosticLines(a diagnostic on a package and its test variant, another on a dependency and on a failed package) = %q, want %q", got, want)
	}
}
