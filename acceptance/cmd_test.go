package acceptance

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// the command's directory, made as the package loads and removed by TestMain once every test ran
var cliDir, cliDirErr = os.MkdirTemp("", "ciderui-acceptance-")

// built once for the package: each build links the command anew
var builtCLI = sync.OnceValues(func() (string, error) {
	if cliDirErr != nil {
		return "", cliDirErr
	}
	bin := filepath.Join(cliDir, "ciderui")
	if out, err := exec.Command("go", "build", "-o", bin, "../go/cmd/ciderui").CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build ../go/cmd/ciderui: %w\n%s", err, out)
	}
	return bin, nil
})

func TestMain(m *testing.M) {
	code := m.Run()
	if cliDirErr == nil {
		if err := os.RemoveAll(cliDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			code = max(code, 1)
		}
	}
	os.Exit(code)
}

func buildCLI(t *testing.T) string {
	t.Helper()
	bin, err := builtCLI()
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

// where the command runs: the binary, the directory and the environment it is given
type cliEnv struct {
	bin, dir string
	environ  []string
}

// consumerEnviron is the test's environment for a run in a module of makeConsumerModule's: -mod=mod, for its
// go.mod names ciderui alone and has no go.sum
func consumerEnviron() []string {
	return append(os.Environ(), "GOFLAGS=-mod=mod")
}

func runCLI(t *testing.T, env cliEnv, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(env.bin, args...)
	cmd.Dir = env.dir
	cmd.Env = env.environ
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run ciderui %v: %v", args, err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func makeConsumerModule(t *testing.T, body string) string {
	t.Helper()
	checkout, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// thtml is the version ciderui's own go.mod requires: the build list takes it from there
	goMod := "module example.com/consumer\n\ngo 1.26.0\n\nrequire github.com/at-least/ciderui v0.0.0\n\nreplace github.com/at-least/ciderui => " + checkout + "\n"
	mainGo := "package main\n\nimport (\n\t\"os\"\n\n\t\"github.com/at-least/ciderui/go/site\"\n\t\"github.com/newlix/thtml\"\n)\n\nfunc main() {\n\t" + body + "\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// what a site's build prints under the reason a command line is refused for
const cideruiUsage = "usage: go tool ciderui check ./...: fails a ciderui struct literal that leaves a field out, and what thtml's analyzer refuses\n       go tool ciderui css <out.css> <package dir>...: writes the utilities the directories' Go files use to <out.css>\n"

func TestCideruiCommandRefusesACommandLineWithItsReasonAndChecksStructLiterals(t *testing.T) {
	bin := buildCLI(t)
	literal := `site.Btn[thtml.A]{Element: thtml.A{Href: "/buy"}, Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}.Render(os.Stdout)`
	complete := cliEnv{bin: bin, dir: makeConsumerModule(t, literal), environ: consumerEnviron()}

	for _, tc := range []struct {
		args       []string
		wantReason string
	}{
		{[]string{"check", "-h"}, "ciderui: -h: ciderui takes no flags\n"},
		{nil, "ciderui: needs a command, check or css\n"},
		{[]string{"check"}, "ciderui check: needs the packages to check\n"},
		{[]string{"css", "out.css"}, "ciderui css: needs <out.css> and a package directory\n"},
		{[]string{"fmt", "./..."}, "ciderui: fmt: no such command\n"},
	} {
		if code, stdout, stderr := runCLI(t, complete, tc.args...); code != 2 || stdout != "" || stderr != tc.wantReason+cideruiUsage {
			t.Errorf("ciderui %v = (code %d, stdout %q, stderr %q), want (2, \"\", %q then the usage)", tc.args, code, stdout, stderr, tc.wantReason)
		}
	}
	if code, stdout, stderr := runCLI(t, complete, "check", "./..."); code != 0 || stdout != "" || stderr != "" {
		t.Errorf("ciderui check(complete) = (code %d, stdout %q, stderr %q), want (0, \"\", \"\")", code, stdout, stderr)
	}

	incomplete := cliEnv{bin: bin, dir: makeConsumerModule(t, strings.Replace(literal, ", FullWidth: false", "", 1)), environ: consumerEnviron()}
	if code, stdout, stderr := runCLI(t, incomplete, "check", "./..."); code == 0 || stdout != "" || !strings.Contains(stderr, "is missing field FullWidth") {
		t.Errorf("ciderui check(incomplete) = (code %d, stdout %q, stderr %q), want non-zero and missing FullWidth message", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, complete, "check", "nomatch/..."); code != 1 || stdout != "" || stderr != "ciderui check: nomatch/... matched no packages\n" {
		t.Errorf("ciderui check(nomatch/...) = (code %d, stdout %q, stderr %q), want (1, \"\", \"ciderui check: nomatch/... matched no packages\\n\")", code, stdout, stderr)
	}
}

// with no cache directory the command still checks and still says its usage: css alone reads a tool, and the
// cache it cannot name comes under pinned's prefix
func TestCideruiCommandNeedsNoCacheDirectoryToCheckOrToSayItsUsage(t *testing.T) {
	bin := buildCLI(t)
	complete := `site.Btn[thtml.A]{Element: thtml.A{Href: "/buy"}, Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}.Render(os.Stdout)`
	dir := makeConsumerModule(t, complete)
	// go finds its own build cache and module directory through the home directory
	for _, name := range []string{"GOCACHE", "GOPATH"} {
		out, err := exec.Command("go", "env", name).Output()
		if err != nil {
			t.Fatalf("go env %s: %v (%s)", name, err, out)
		}
		t.Setenv(name, strings.TrimSpace(string(out)))
	}
	t.Setenv("HOME", "")
	_, cacheErr := os.UserCacheDir()
	if cacheErr == nil {
		t.Fatal("os.UserCacheDir() with no HOME = nil, want the error css prints")
	}
	// read once HOME is unset and GOCACHE and GOPATH are set
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	for _, tc := range []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"the usage", []string{"fmt", "./..."}, 2, "ciderui: fmt: no such command\n" + cideruiUsage},
		{"a check", []string{"check", "./..."}, 0, ""},
		{"css", []string{"css", "out.css", "."}, 1, "ciderui css: pinned: " + cacheErr.Error() + "\n"},
	} {
		if code, stdout, stderr := runCLI(t, cli, tc.args...); code != tc.wantCode || stdout != "" || stderr != tc.wantStderr {
			t.Errorf("ciderui %v with no cache directory (%s) = (code %d, stdout %q, stderr %q), want (%d, \"\", %q)", tc.args, tc.name, code, stdout, stderr, tc.wantCode, tc.wantStderr)
		}
	}
}

func TestCideruiCommandCSSCompilesUtilitiesAndRefusesInvalidInputs(t *testing.T) {
	bin := buildCLI(t)
	dir := t.TempDir()
	for file, content := range map[string]string{
		"pages/page.go":      "package pages\nconst c = \"px-8 md:px-8 cui-btn cui-headline\"\n",
		"pages/page_test.go": "package pages\nconst t = \"px-9\"\n",
		"admin/admin.go":     "package admin\nconst a = \"py-7\"\n",
		"onlytest/a_test.go": "package onlytest\n",
	} {
		full := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	if code, stdout, stderr := runCLI(t, cli, "css", "out.css", "./..."); code != 1 || stdout != "" || stderr != "ciderui css: ./...: name each package directory, not a ... pattern\n" {
		t.Errorf("ciderui css ./... = (code %d, stdout %q, stderr %q), want (1, \"\", css: ... pattern message)", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cli, "css", "out.css", "pages", "missing"); code != 1 || stdout != "" || !strings.HasPrefix(stderr, "ciderui css: stat missing: ") {
		t.Errorf("ciderui css pages missing = (code %d, stdout %q, stderr %q), want (1, \"\", stderr that begins \"ciderui css: stat missing: \")", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cli, "css", "out.css", "onlytest"); code != 1 || stdout != "" || stderr != "ciderui css: onlytest holds no non-test Go files; name each package directory\n" {
		t.Errorf("ciderui css onlytest = (code %d, stdout %q, stderr %q), want (1, \"\", no non-test Go files message)", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cli, "css", "out.css", "pages/page.go"); code != 1 || stdout != "" || stderr != "ciderui css: pages/page.go is not a directory; name each package directory\n" {
		t.Errorf("ciderui css pages/page.go = (code %d, stdout %q, stderr %q), want (1, \"\", is not a directory message)", code, stdout, stderr)
	}

	if code, stdout, stderr := runCLI(t, cli, "css", "out.css", "pages", "admin"); code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("ciderui css pages admin = (code %d, stdout %q, stderr %q), want (0, \"\", \"\")", code, stdout, stderr)
	}
	outCSS, err := os.ReadFile(filepath.Join(dir, "out.css"))
	if err != nil {
		t.Fatal(err)
	}
	built := string(outCSS)
	for _, want := range []string{".px-8{", `.md\:px-8{`, ".py-7{"} {
		if !strings.Contains(built, want) {
			t.Errorf("ciderui css out.css = %.240q, missing %s", built, want)
		}
	}
	for _, unwanted := range []string{".px-9", ".cui-btn", ".cui-headline", "{\n"} {
		if strings.Contains(built, unwanted) {
			t.Errorf("ciderui css out.css = %.240q, contains %q", built, unwanted)
		}
	}
}

func TestCideruiCommandNamesThePackageItCouldNotCheck(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, `site.Btn[thtml.A]{}.Render(os.Stdout); undefinedName()`)
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "ciderui check: not checked: example.com/consumer\n"; code != 1 || stdout != "" || !strings.HasSuffix(stderr, want) {
		t.Errorf("ciderui check(a package that does not compile) = (code %d, stdout %q, stderr %q), want (1, \"\", ending in %q)", code, stdout, stderr, want)
	}
	if want := "undefined: undefinedName"; !strings.Contains(stderr, want) {
		t.Errorf("ciderui check(a package that does not compile) stderr = %q, want the compiler's error %q", stderr, want)
	}
}

// the compiler's error once, though the package has tests and so is loaded twice, at the path a diagnostic has, then
// the package named: no line of go build's or of an analyzer the site never named
func TestCideruiCheckPrintsACompileErrorOnceThenNamesThePackage(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, `site.Btn[thtml.A]{}.Render(os.Stdout)`)
	for file, content := range map[string]string{
		"bad/bad.go":      "package bad\n\nvar x int = \"s\"\n",
		"bad/bad_test.go": "package bad\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = x }\n",
	} {
		full := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./bad")
	// go reads the working directory with its links resolved: /var/folders is /private/var/folders on macOS
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(resolved, "bad", "bad.go") + ":3:13: cannot use \"s\" (untyped string constant) as int value in variable declaration\n" +
		"ciderui check: not checked: example.com/consumer/bad\n"
	if code != 1 || stdout != "" || stderr != want {
		t.Errorf("ciderui check(a package with tests that does not compile) = (code %d, stdout %q, stderr %q), want (1, \"\", %q)", code, stdout, stderr, want)
	}
}

func TestCideruiCommandRefusesAFlagWhereverItIsWritten(t *testing.T) {
	bin := buildCLI(t)
	dir := t.TempDir()
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	for _, tc := range []struct {
		args       []string
		wantReason string
	}{
		{[]string{"-h"}, "ciderui: -h: ciderui takes no flags\n"},
		{[]string{"check", "./...", "-v"}, "ciderui: -v: ciderui takes no flags\n"},
		{[]string{"css", "out.css", ".", "-h"}, "ciderui: -h: ciderui takes no flags\n"},
	} {
		if code, stdout, stderr := runCLI(t, cli, tc.args...); code != 2 || stdout != "" || stderr != tc.wantReason+cideruiUsage {
			t.Errorf("ciderui %v = (code %d, stdout %q, stderr %q), want (2, \"\", %q then the usage)", tc.args, code, stdout, stderr, tc.wantReason)
		}
	}
}

// main.go's body is its line 11, a tab in
const missingFullWidth = `site.Btn[thtml.A]{Element: thtml.A{Href: "/buy"}, Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium}.Render(os.Stdout)`

// 3 is the code go vet's drivers exit with for a diagnostic, which a site's build tells from 1, a package not checked
func TestCideruiCheckExitsThreeWithTheFileAndLineOfALiteralThatLeavesAFieldOut(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, missingFullWidth)
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "main.go:11:2: site.Btn is missing field FullWidth\n"; code != 3 || stdout != "" || !strings.HasSuffix(stderr, string(filepath.Separator)+want) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("ciderui check(a literal with no FullWidth) = (code %d, stdout %q, stderr %q), want (3, \"\", one line ending in %q)", code, stdout, stderr, want)
	}
}

func TestCideruiCheckReadsAPackagesTestFiles(t *testing.T) {
	bin := buildCLI(t)
	complete := `site.Btn[thtml.A]{Element: thtml.A{Href: "/buy"}, Label: "Buy", Icon: nil, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false}.Render(os.Stdout)`
	dir := makeConsumerModule(t, complete)
	testGo := "package main\n\nimport (\n\t\"testing\"\n\n\t\"github.com/at-least/ciderui/go/console\"\n)\n\nfunc TestBadge(t *testing.T) {\n\t_ = console.ConsoleBadge{Label: \"Live\"}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(testGo), 0o644); err != nil {
		t.Fatal(err)
	}
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "main_test.go:10:6: console.ConsoleBadge is missing field Color\n"; code != 3 || stdout != "" || !strings.HasSuffix(stderr, string(filepath.Separator)+want) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("ciderui check(a test file's literal with no Color) = (code %d, stdout %q, stderr %q), want (3, \"\", one line ending in %q)", code, stdout, stderr, want)
	}
}

// a package not checked outranks a diagnostic: the build must not read 3 as every literal having been read
func TestCideruiCheckExitsOneNamingEachPackageItCouldNotCheckInOrderThoughAnotherIsDiagnosed(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, missingFullWidth)
	for file, content := range map[string]string{
		"zeta/zeta.go": "package zeta\n\nfunc Zeta() { undefinedName() }\n",
		// not checked for the package it imports: the analysis meets zeta under alpha before alpha itself
		"alpha/alpha.go": "package alpha\n\nimport \"example.com/consumer/zeta\"\n\nfunc Alpha() { zeta.Zeta() }\n",
	} {
		full := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "ciderui check: not checked: example.com/consumer/alpha example.com/consumer/zeta\n"; code != 1 || stdout != "" || !strings.HasSuffix(stderr, want) {
		t.Errorf("ciderui check(a package that does not compile, one that imports it and one diagnosed) = (code %d, stdout %q, stderr %q), want (1, \"\", ending in %q)", code, stdout, stderr, want)
	}
	if want := "main.go:11:2: site.Btn is missing field FullWidth\n"; !strings.Contains(stderr, want) {
		t.Errorf("ciderui check(a package that does not compile, one that imports it and one diagnosed) printed %q, want the checked package's line %q too", stderr, want)
	}
}

// thtml's analyzer runs on a package that does not compile, and its line, which names the fix, comes before the
// compiler's lines for the same child
func TestCideruiCheckPrintsThtmlsRefusalOfAChildBeforeTheCompilersError(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, `site.Message[thtml.P]{Element: thtml.P{Children: []thtml.Phrasing{thtml.Div{}}}, Error: false}.Render(os.Stdout)`)
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	refusal := strings.Index(stderr, "main.go:11:68: thtml.P takes Phrasing children; thtml.Div is Flow: put it beside the thtml.P, or use thtml.Span\n")
	compiler := strings.Index(stderr, "main.go:11:68: cannot use thtml.Div{}")
	if code != 1 || stdout != "" || refusal < 0 || compiler < refusal {
		t.Errorf("ciderui check(a Div in a P) = (code %d, stdout %q, stderr %q), want 1 and thtml's refusal before the compiler's error", code, stdout, stderr)
	}
}

// a refusal of thtml's on a package that compiles is a diagnostic, as exhaustruct's is
func TestCideruiCheckExitsThreeWithThtmlsRefusalOfAFieldAPartOwns(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, `site.Message[thtml.P]{Element: thtml.P{Role: thtml.RoleAlert}, Error: false}.Render(os.Stdout)`)
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "main.go:11:41: site.Message[thtml.P] writes its Element's Role itself: leave Role out, and set what the part's own fields offer\n"; code != 3 || stdout != "" || !strings.HasSuffix(stderr, string(filepath.Separator)+want) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("ciderui check(a Message whose p has a Role) = (code %d, stdout %q, stderr %q), want (3, \"\", one line ending in %q)", code, stdout, stderr, want)
	}
}

// a package with tests is loaded twice, its own files in both: a literal's line is printed once
func TestCideruiCheckPrintsALiteralsLineOnceThoughItsPackageHasTests(t *testing.T) {
	bin := buildCLI(t)
	dir := makeConsumerModule(t, missingFullWidth)
	testGo := "package main\n\nimport \"testing\"\n\nfunc TestHome(t *testing.T) {}\n"
	if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(testGo), 0o644); err != nil {
		t.Fatal(err)
	}
	cli := cliEnv{bin: bin, dir: dir, environ: consumerEnviron()}
	code, stdout, stderr := runCLI(t, cli, "check", "./...")
	if want := "main.go:11:2: site.Btn is missing field FullWidth\n"; code != 3 || stdout != "" || !strings.HasSuffix(stderr, string(filepath.Separator)+want) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("ciderui check(a literal with no FullWidth in a package with tests) = (code %d, stdout %q, stderr %q), want (3, \"\", one line ending in %q)", code, stdout, stderr, want)
	}
}
