package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

type memoryImporter map[string]*types.Package

func (packages memoryImporter) Import(importPath string) (*types.Package, error) {
	pkg, ok := packages[importPath]
	if !ok {
		return nil, fmt.Errorf("unknown import %q", importPath)
	}
	return pkg, nil
}

type memoryChecker struct {
	fileSet *token.FileSet
	imports memoryImporter
}

func (checker memoryChecker) check(t *testing.T, importPath, src string) (*ast.File, *types.Package, *types.Info) {
	t.Helper()
	filename := path.Base(importPath) + ".go"
	parsed, err := parser.ParseFile(checker.fileSet, filename, src, parser.ParseComments)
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
	config := types.Config{Importer: checker.imports}
	pkg, err := config.Check(importPath, checker.fileSet, []*ast.File{parsed}, info)
	if err != nil {
		t.Fatalf("typecheck %s: %v", importPath, err)
	}
	checker.imports[importPath] = pkg
	return parsed, pkg, info
}

// @trap: analysistest.Run shells out to go list through go/packages; type-checking in memory runs no outside program.
func analyzeConsumerBody(t *testing.T, body string) []string {
	t.Helper()
	checker := memoryChecker{
		fileSet: token.NewFileSet(),
		imports: make(memoryImporter),
	}
	checker.check(t, "github.com/at-least/ciderui/go/site",
		"package site\n\ntype Btn struct {\n\tLabel string\n\tFullWidth bool\n}\n")
	checker.check(t, "github.com/at-least/ciderui/go/console",
		"package console\n\ntype ConsoleBanner struct {\n\tTitle string\n\tActions []string\n}\n")
	checker.check(t, "github.com/at-least/ciderui/internal/kit",
		"package kit\n\ntype Example struct {\n\tName string\n\tHTML string\n}\n")

	storeSrc := "package store\n\nimport (\n" +
		"\t\"github.com/at-least/ciderui/go/console\"\n" +
		"\t\"github.com/at-least/ciderui/go/site\"\n" +
		"\t\"github.com/at-least/ciderui/internal/kit\"\n" +
		")\n\n" +
		"var _ = []any{site.Btn{Label: \"\", FullWidth: false}, console.ConsoleBanner{Title: \"\", Actions: nil}, kit.Example{Name: \"\", HTML: \"\"}}\n\n" +
		"type order struct{ ID, Note string }\n\n" +
		"func render() {\n\t" + body + "\n}\n"
	parsed, pkg, info := checker.check(t, "example.com/store", storeSrc)

	exhaustruct, err := newExhaustructAnalyzer()
	if err != nil {
		t.Fatalf("newExhaustructAnalyzer() unexpected error: %v", err)
	}
	var diagnostics []string
	pass := &analysis.Pass{
		Analyzer:  exhaustruct,
		Fset:      checker.fileSet,
		Files:     []*ast.File{parsed},
		Pkg:       pkg,
		TypesInfo: info,
		ResultOf: map[*analysis.Analyzer]any{
			inspect.Analyzer: inspector.New([]*ast.File{parsed}),
		},
		Report: func(diag analysis.Diagnostic) {
			pos := checker.fileSet.Position(diag.Pos)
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
	code := run(
		args,
		&stderr,
		func([]string) {},
		func(out string, dirs []string) error {
			return css(out, dirs, compile)
		},
	)
	return code, stderr.String()
}

func TestRunWithoutVerbArgumentsOrWithFlagExitsTwoWithUsage(t *testing.T) {
	wantStderr := usage + "\n"
	invalidArgs := [][]string{
		nil,
		{"./..."},
		{"check"},
		{"check", "-h"},
		{"check", "-fix", "./..."},
		{"check", "-e", ".*", "./..."},
		{"css"},
		{"css", "out.css"},
		{"css", "-h", "."},
		{"css", "out.css", "-h"},
		{"lint", "./..."},
	}
	for _, args := range invalidArgs {
		var stderr bytes.Buffer
		checkCalled := false
		cssCalled := false
		code := run(
			args,
			&stderr,
			func([]string) { checkCalled = true },
			func(string, []string) error {
				cssCalled = true
				return nil
			},
		)
		if code != 2 || stderr.String() != wantStderr || checkCalled || cssCalled {
			t.Errorf("run(%q) = (code %d, stderr %q, checkCalled %t, cssCalled %t), want (2, %q, false, false)",
				args, code, stderr.String(), checkCalled, cssCalled, wantStderr)
		}
	}
}

func TestRunDispatchesCheckWithPackageArguments(t *testing.T) {
	var stderr bytes.Buffer
	var gotPackages []string
	cssCalled := false
	code := run(
		[]string{"check", "./...", "./pages"},
		&stderr,
		func(packages []string) { gotPackages = packages },
		func(string, []string) error {
			cssCalled = true
			return nil
		},
	)
	wantPackages := []string{"./...", "./pages"}
	if code != 0 || stderr.String() != "" || !slices.Equal(gotPackages, wantPackages) || cssCalled {
		t.Errorf("run(check ./..., ./pages) = (code %d, stderr %q, packages %q, cssCalled %t), want (0, \"\", %q, false)",
			code, stderr.String(), gotPackages, cssCalled, wantPackages)
	}
}

func TestExhaustructAnalyzerPassesCompleteKitLiteralsInternalTypesAndConsumerTypes(t *testing.T) {
	body := strings.Join([]string{
		`_ = site.Btn{Label: "Buy", FullWidth: false}`,
		`_ = console.ConsoleBanner{Title: "Paid", Actions: nil}`,
		`_ = kit.Example{Name: "primary"}`,
		`_ = order{ID: "1"}`,
	}, "; ")
	if got := analyzeConsumerBody(t, body); len(got) != 0 {
		t.Errorf("analyzeConsumerBody(%q) = %q, want no diagnostics", body, got)
	}
}

func TestExhaustructAnalyzerFailsKitLiteralsMissingFields(t *testing.T) {
	cases := []struct {
		body string
		want []string
	}{
		{
			body: `_ = site.Btn{Label: "Buy"}`,
			want: []string{"store.go:14:6: site.Btn is missing field FullWidth"},
		},
		{
			body: `_ = console.ConsoleBanner{Title: "Paid"}`,
			want: []string{"store.go:14:6: console.ConsoleBanner is missing field Actions"},
		},
	}
	for _, row := range cases {
		if got := analyzeConsumerBody(t, row.body); !slices.Equal(got, row.want) {
			t.Errorf("analyzeConsumerBody(%q) = %q, want %q", row.body, got, row.want)
		}
	}
}

func TestCSSOfEllipsisPatternExitsOneWithoutCompiling(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, "page.go"), []byte("package pages\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"./...", "pages/..."} {
		compiled := false
		code, gotStderr := runWithCompile(func(string, string) error {
			compiled = true
			return nil
		}, "css", "out.css", pattern)
		wantStderr := "css: " + pattern + ": name each package directory, not a ... pattern\n"
		if code != 1 || gotStderr != wantStderr || compiled {
			t.Errorf("run(css out.css %q) = (code %d, stderr %q, compiled %t), want (1, %q, false)",
				pattern, code, gotStderr, compiled, wantStderr)
		}
	}
}

func TestCSSOfMissingDirectoryExitsOneNamingRelativeArgument(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, rel := range []string{"pages", "./sub/pages"} {
		compiled := false
		code, gotStderr := runWithCompile(func(string, string) error {
			compiled = true
			return nil
		}, "css", "out.css", rel)
		if code != 1 || !strings.HasPrefix(gotStderr, "css: ") || !strings.Contains(gotStderr, rel) || strings.Contains(gotStderr, dir) || compiled {
			t.Errorf("run(css out.css %q) = (code %d, stderr %q, compiled %t), want (1, prefix \"css: \" naming %q without %q, false)",
				rel, code, gotStderr, compiled, rel, dir)
		}
	}
}

func TestCSSOfFileExitsOneNamingIt(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, "page.go"), []byte("package pages\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	compiled := false
	code, gotStderr := runWithCompile(func(string, string) error {
		compiled = true
		return nil
	}, "css", "out.css", "page.go")
	wantStderr := "css: page.go is not a directory; name each package directory\n"
	if code != 1 || gotStderr != wantStderr || compiled {
		t.Errorf("run(css out.css page.go) = (code %d, stderr %q, compiled %t), want (1, %q, false)",
			code, gotStderr, compiled, wantStderr)
	}
}

func TestCSSOfDirectoryWithNoNonTestGoFilesExitsOneNamingIt(t *testing.T) {
	cases := []struct {
		arg  string
		file string
	}{
		{arg: "pages", file: "pages/page_test.go"},
		{arg: "pages", file: "pages/page.html"},
		{arg: "pages", file: "pages/sub/page.go"},
		{arg: ".", file: "pages/page.go"},
	}
	for _, row := range cases {
		dir := t.TempDir()
		t.Chdir(dir)
		target := filepath.Join(dir, row.file)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("package pages\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		compiled := false
		code, gotStderr := runWithCompile(func(string, string) error {
			compiled = true
			return nil
		}, "css", "out.css", row.arg)
		wantStderr := "css: " + row.arg + " holds no non-test Go files; name each package directory\n"
		if code != 1 || gotStderr != wantStderr || compiled {
			t.Errorf("run(css out.css %q) holding %s = (code %d, stderr %q, compiled %t), want (1, %q, false)",
				row.arg, row.file, code, gotStderr, compiled, wantStderr)
		}
	}
}

func TestCSSWritesEmbeddedKitAndUtilitiesEntryAndRemovesTempDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for file, content := range map[string]string{
		"pages/page.go":      "package pages\n",
		"pages/page_test.go": "package pages\n",
		"admin/admin.go":     "package admin\n",
	} {
		target := filepath.Join(workingDir, file)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var (
		gotOut       string
		tempDir      string
		gotEntry     string
		gotUtilities string
		gotTheme     string
	)
	code, gotStderr := runWithCompile(func(entry, out string) error {
		gotOut = out
		tempDir = filepath.Dir(entry)
		entryBytes, readErr := os.ReadFile(entry)
		if readErr != nil {
			return readErr
		}
		utilitiesBytes, readErr := os.ReadFile(filepath.Join(tempDir, "utilities.css"))
		if readErr != nil {
			return readErr
		}
		themeBytes, readErr := os.ReadFile(filepath.Join(tempDir, "theme.css"))
		if readErr != nil {
			return readErr
		}
		gotEntry = string(entryBytes)
		gotUtilities = string(utilitiesBytes)
		gotTheme = string(themeBytes)
		return nil
	}, "css", "public/out.css", "pages", "admin")
	if code != 0 || gotStderr != "" {
		t.Fatalf("run(css public/out.css pages admin) = (code %d, stderr %q), want (0, \"\")", code, gotStderr)
	}
	if gotOut != "public/out.css" {
		t.Errorf("css compile out = %q, want %q", gotOut, "public/out.css")
	}
	wantEntry := fmt.Sprintf("@import %q;\n@source %q;\n@source not %q;\n@source %q;\n@source not %q;\n",
		filepath.Join(tempDir, "utilities.css"),
		filepath.Join(workingDir, "pages", "*.go"),
		filepath.Join(workingDir, "pages", "*_test.go"),
		filepath.Join(workingDir, "admin", "*.go"),
		filepath.Join(workingDir, "admin", "*_test.go"),
	)
	if gotEntry != wantEntry {
		t.Errorf("css entry.css = %q, want %q", gotEntry, wantEntry)
	}
	if !strings.Contains(gotUtilities, `@import "./theme.css";`) || strings.Contains(gotUtilities, `@import "./type.css"`) {
		t.Errorf("css utilities.css = %.120q, want embedded @import \"./theme.css\"; without @import \"./type.css\"", gotUtilities)
	}
	if !strings.Contains(gotTheme, "@theme") {
		t.Errorf("css theme.css = %.120q, want embedded @theme block", gotTheme)
	}
	if _, statErr := os.Stat(tempDir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("os.Stat(%q) after css returned = %v, want os.ErrNotExist", tempDir, statErr)
	}
}

func TestCSSPropagatesCompilerErrorOnStderrAndCleansUpTempDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	target := filepath.Join(dir, "pages", "page.go")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("package pages\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var tempDir string
	code, gotStderr := runWithCompile(func(entry, _ string) error {
		tempDir = filepath.Dir(entry)
		return errors.New("tailwindcss: exit status 1\nEISDIR: illegal operation on a directory")
	}, "css", "out.css", "pages")
	wantStderr := "css: tailwindcss: exit status 1\nEISDIR: illegal operation on a directory\n"
	if code != 1 || gotStderr != wantStderr {
		t.Errorf("run(css failing compile) = (code %d, stderr %q), want (1, %q)", code, gotStderr, wantStderr)
	}
	if _, statErr := os.Stat(tempDir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("os.Stat(%q) after failed compile = %v, want os.ErrNotExist", tempDir, statErr)
	}
}
