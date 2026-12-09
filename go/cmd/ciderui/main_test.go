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

func TestRunRefusesACommandLineWithItsReasonThenTheUsage(t *testing.T) {
	for _, row := range []struct {
		args       []string
		wantReason string
	}{
		{nil, "ciderui: needs a command, check or css"},
		{[]string{"./..."}, "ciderui: ./...: no such command"},
		{[]string{"lint", "./..."}, "ciderui: lint: no such command"},
		{[]string{"check"}, "ciderui check: needs the packages to check"},
		{[]string{"check", "-h"}, "ciderui: -h: ciderui takes no flags"},
		{[]string{"check", "-fix", "./..."}, "ciderui: -fix: ciderui takes no flags"},
		{[]string{"check", "-e", ".*", "./..."}, "ciderui: -e: ciderui takes no flags"},
		{[]string{"css"}, "ciderui css: needs <out.css> and a package directory"},
		{[]string{"css", "out.css"}, "ciderui css: needs <out.css> and a package directory"},
		{[]string{"css", "-h", "."}, "ciderui: -h: ciderui takes no flags"},
		{[]string{"css", "out.css", "-h"}, "ciderui: -h: ciderui takes no flags"},
		// go vet -vettool=ciderui asks the tool for its flags first
		{[]string{"-flags"}, "ciderui: -flags: ciderui takes no flags"},
	} {
		var stderr bytes.Buffer
		checkCalled := false
		cssCalled := false
		code := run(
			row.args,
			&stderr,
			func(io.Writer, []string) int {
				checkCalled = true
				return 0
			},
			func(string, string) error {
				cssCalled = true
				return nil
			},
		)
		if wantStderr := row.wantReason + "\n" + usage + "\n"; code != 2 || stderr.String() != wantStderr || checkCalled || cssCalled {
			t.Errorf("run(%q) = (code %d, stderr %q, checkCalled %t, cssCalled %t), want (2, %q, false, false)",
				row.args, code, stderr.String(), checkCalled, cssCalled, wantStderr)
		}
	}
}

func TestRunHandsCheckItsPatternsAndStderrAndExitsWithItsCode(t *testing.T) {
	var stderr bytes.Buffer
	var gotPatterns []string
	cssCalled := false
	code := run(
		[]string{"check", "./...", "./pages"},
		&stderr,
		func(w io.Writer, patterns []string) int {
			gotPatterns = patterns
			if _, err := fmt.Fprintln(w, "site.Btn is missing field FullWidth"); err != nil {
				t.Fatal(err)
			}
			return 3
		},
		func(string, string) error {
			cssCalled = true
			return nil
		},
	)
	wantPatterns := []string{"./...", "./pages"}
	const wantStderr = "site.Btn is missing field FullWidth\n"
	if code != 3 || stderr.String() != wantStderr || !slices.Equal(gotPatterns, wantPatterns) || cssCalled {
		t.Errorf("run(check ./..., ./pages) = (code %d, stderr %q, patterns %q, cssCalled %t), want (3, %q, %q, false)",
			code, stderr.String(), gotPatterns, cssCalled, wantStderr, wantPatterns)
	}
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

func TestNotCheckedLineNamesEachPackageTheAnalysisFailedOnOnceInOrderAndIsEmptyWhenEachWasChecked(t *testing.T) {
	failed := errors.New("analysis skipped due to errors in package")
	pages := &packages.Package{PkgPath: "example.com/site/pages"}
	admin := &packages.Package{PkgPath: "example.com/site/admin"}
	clean := &checker.Action{IsRoot: true, Package: &packages.Package{PkgPath: "example.com/site/clean"}}
	graph := &checker.Graph{Roots: []*checker.Action{
		{IsRoot: true, Package: pages, Err: failed, Deps: []*checker.Action{{Package: admin, Err: failed}}},
		clean,
		{IsRoot: true, Package: admin, Err: failed},
	}}
	if got, want := notCheckedLine(graph), "ciderui check: not checked: example.com/site/admin example.com/site/pages\n"; got != want {
		t.Errorf("notCheckedLine(pages and admin failed, admin twice, clean checked) = %q, want %q", got, want)
	}
	if got := notCheckedLine(&checker.Graph{Roots: []*checker.Action{clean}}); got != "" {
		t.Errorf("notCheckedLine(each package checked) = %q, want no line", got)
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

func TestCSSNamesADirectoryItCannotScanAndCompilesNothing(t *testing.T) {
	const noGoFiles = " holds no non-test Go files; name each package directory\n"
	for _, row := range []struct {
		name  string
		files []string
		arg   string
		want  string
	}{
		{"a ... pattern", []string{"page.go"}, "./...", "ciderui css: ./...: name each package directory, not a ... pattern\n"},
		{"a ... pattern under a directory", []string{"pages/page.go"}, "pages/...", "ciderui css: pages/...: name each package directory, not a ... pattern\n"},
		{"a directory that is not there", nil, "pages", ""},
		{"a directory that is not there under one that is", nil, "./sub/pages", ""},
		{"a file", []string{"page.go"}, "page.go", "ciderui css: page.go is not a directory; name each package directory\n"},
		{"a directory of test files alone", []string{"pages/page_test.go"}, "pages", "ciderui css: pages" + noGoFiles},
		{"a directory of another kind of file alone", []string{"pages/page.html"}, "pages", "ciderui css: pages" + noGoFiles},
		{"a directory whose Go files are in a subdirectory alone", []string{"pages/sub/page.go"}, "pages", "ciderui css: pages" + noGoFiles},
		{"the working directory, whose Go files are in a subdirectory alone", []string{"pages/page.go"}, ".", "ciderui css: ." + noGoFiles},
	} {
		t.Run(row.name, func(t *testing.T) {
			holdHere(t, row.files...)
			want := row.want
			if want == "" {
				_, statErr := os.Stat(row.arg)
				want = fmt.Sprintf("ciderui css: %v\n", statErr)
			}
			compiled := false
			code, gotStderr := runWithCompile(func(string, string) error {
				compiled = true
				return nil
			}, "css", "out.css", row.arg)
			if code != 1 || gotStderr != want || compiled {
				t.Errorf("run(css out.css %q) = (code %d, stderr %q, compiled %t), want (1, %q, false)", row.arg, code, gotStderr, compiled, want)
			}
		})
	}
}

func TestCSSHandsTailwindAnEntryNamingEachPackagesGoFiles(t *testing.T) {
	holdHere(t, "pages/page.go", "pages/page_test.go", "admin/admin.go", "admin/admin_test.go")
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	var gotOut, tempDir, gotEntry string
	var kitErr error
	code, gotStderr := runWithCompile(func(entry, out string) error {
		gotOut, tempDir = out, filepath.Dir(entry)
		for _, name := range []string{"utilities.css", "theme.css"} {
			if _, kitErr = os.Stat(filepath.Join(tempDir, name)); kitErr != nil {
				return kitErr
			}
		}
		entryBytes, readErr := os.ReadFile(entry)
		gotEntry = string(entryBytes)
		return readErr
	}, "css", "public/out.css", "pages", "admin")
	if code != 0 || gotStderr != "" {
		t.Fatalf("run(css public/out.css pages admin) = (code %d, stderr %q), want (0, \"\")", code, gotStderr)
	}
	if gotOut != "public/out.css" {
		t.Errorf("Tailwind was asked for %q, want %q", gotOut, "public/out.css")
	}
	wantEntry := fmt.Sprintf("@import %q;\n@source %q;\n@source not %q;\n@source %q;\n@source not %q;\n",
		filepath.Join(tempDir, "utilities.css"),
		filepath.Join(workingDir, "pages", "*.go"),
		filepath.Join(workingDir, "pages", "*_test.go"),
		filepath.Join(workingDir, "admin", "*.go"),
		filepath.Join(workingDir, "admin", "*_test.go"),
	)
	if gotEntry != wantEntry {
		t.Errorf("the entry Tailwind was given is %q, want %q", gotEntry, wantEntry)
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

func TestRunPrintsACssErrorAndExitsOne(t *testing.T) {
	holdHere(t, "pages/page.go")
	compileErr := errors.New("tailwindcss: exit status 1\nEISDIR: illegal operation on a directory")
	code, gotStderr := runWithCompile(func(string, string) error { return compileErr }, "css", "out.css", "pages")
	if want := "ciderui css: " + compileErr.Error() + "\n"; code != 1 || gotStderr != want {
		t.Errorf("run(css out.css pages) with Tailwind failing = (code %d, stderr %q), want (1, %q)", code, gotStderr, want)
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

func TestLoadErrorLinesLeavesOutGoBuildsReportOfWhatTheTypeCheckerFoundAndARepeatedLine(t *testing.T) {
	t.Parallel()
	built := packages.Error{Msg: "# example.com/site/bad\nbad/bad.go:3:13: cannot use \"s\"", Kind: packages.ListError}
	typed := packages.Error{Pos: "/site/bad/bad.go:3:13", Msg: "cannot use \"s\"", Kind: packages.TypeError}
	bad := &packages.Package{ID: "example.com/site/bad", Errors: []packages.Error{built, typed}}
	variant := &packages.Package{ID: "example.com/site/bad [example.com/site/bad.test]", Errors: []packages.Error{built, typed}, Imports: map[string]*packages.Package{"x": bad}}
	if got, want := loadErrorLines([]*packages.Package{variant}), []string{typed.Error()}; !slices.Equal(got, want) {
		t.Errorf("loadErrorLines(a package and its test variant, each with go build's report and the type checker's error) = %q, want %q", got, want)
	}
	missing := packages.Error{Msg: "no required module provides package example.com/gone", Kind: packages.ListError}
	compilerOnly := packages.Error{Msg: "# example.com/site/cgo\ncgo: C compiler not found", Kind: packages.ListError}
	listed := &packages.Package{ID: "example.com/site/cgo", Errors: []packages.Error{missing, compilerOnly}}
	if got, want := loadErrorLines([]*packages.Package{listed}), []string{missing.Error(), compilerOnly.Error()}; !slices.Equal(got, want) {
		t.Errorf("loadErrorLines(a package go list and go build refused, not type-checked) = %q, want %q", got, want)
	}
}

func TestNotCheckedLineLeavesOutATestBinarysGeneratedMain(t *testing.T) {
	failed := errors.New("analysis skipped due to errors in package")
	graph := &checker.Graph{Roots: []*checker.Action{
		{IsRoot: true, Package: &packages.Package{ID: "example.com/site/bad", PkgPath: "example.com/site/bad"}, Err: failed},
		{IsRoot: true, Package: &packages.Package{ID: "example.com/site/bad.test", PkgPath: "example.com/site/bad.test"}, Err: failed},
	}}
	if got, want := notCheckedLine(graph), "ciderui check: not checked: example.com/site/bad\n"; got != want {
		t.Errorf("notCheckedLine(a package and its test binary's main) = %q, want %q", got, want)
	}
}
