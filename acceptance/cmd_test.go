package acceptance

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ciderui")
	cmd := exec.Command("go", "build", "-o", bin, "../go/cmd/ciderui")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ../go/cmd/ciderui: %v\n%s", err, out)
	}
	return bin
}

type cliEnv struct {
	bin, dir string
}

func runCLI(t *testing.T, env cliEnv, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(env.bin, args...)
	cmd.Dir = env.dir
	// @trap: -mod=mod: the temporary module's go.mod names ciderui alone and has no go.sum
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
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
	goMod := "module example.com/consumer\n\ngo 1.26.0\n\nrequire github.com/at-least/ciderui v0.0.0\n\nreplace github.com/at-least/ciderui => " + checkout + "\n"
	mainGo := "package main\n\nimport (\n\t\"os\"\n\n\t\"github.com/at-least/ciderui/go/site\"\n)\n\nfunc main() {\n\t" + body + "\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// @external: the command's usage and its refusals are what a site's build prints
const cideruiUsage = "usage: go tool ciderui check ./...: fails a ciderui struct literal that leaves a field out\n       go tool ciderui css <out.css> <package dir>...: writes the utilities the directories' Go files use to <out.css>\n"

func TestCideruiCommandRefusesFlagsAndChecksStructLiterals(t *testing.T) {
	bin := buildCLI(t)
	complete := `site.Btn{Href: "", Label: "Buy", Icon: nil, Submit: false, Variant: site.BtnVariantPrimary, Size: site.BtnSizeMedium, FullWidth: false, Attrs: nil, Class: ""}.Render(os.Stdout)`
	completeDir := makeConsumerModule(t, complete)

	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: completeDir}, "check", "-h"); code != 2 || stdout != "" || stderr != cideruiUsage {
		t.Errorf("ciderui check -h = (code %d, stdout %q, stderr %q), want (2, \"\", usage)", code, stdout, stderr)
	}
	for _, args := range [][]string{nil, {"check"}, {"css", "out.css"}, {"fmt", "./..."}} {
		if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: completeDir}, args...); code != 2 || stdout != "" || stderr != cideruiUsage {
			t.Errorf("ciderui %v = (code %d, stdout %q, stderr %q), want (2, \"\", usage)", args, code, stdout, stderr)
		}
	}
	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: completeDir}, "check", "./..."); code != 0 || stdout != "" || stderr != "" {
		t.Errorf("ciderui check(complete) = (code %d, stdout %q, stderr %q), want (0, \"\", \"\")", code, stdout, stderr)
	}

	incompleteDir := makeConsumerModule(t, strings.Replace(complete, " FullWidth: false,", "", 1))
	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: incompleteDir}, "check", "./..."); code == 0 || stdout != "" || !strings.Contains(stderr, "site.Btn is missing field FullWidth") {
		t.Errorf("ciderui check(incomplete) = (code %d, stdout %q, stderr %q), want non-zero and missing FullWidth message", code, stdout, stderr)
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

	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: dir}, "css", "out.css", "./..."); code != 1 || stdout != "" || stderr != "css: ./...: name each package directory, not a ... pattern\n" {
		t.Errorf("ciderui css ./... = (code %d, stdout %q, stderr %q), want (1, \"\", css: ... pattern message)", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: dir}, "css", "out.css", "pages", "missing"); code != 1 || stdout != "" || !strings.HasPrefix(stderr, "css: stat missing: ") {
		t.Errorf("ciderui css pages missing = (code %d, stdout %q, stderr %q), want (1, \"\", stderr that begins \"css: stat missing: \")", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: dir}, "css", "out.css", "onlytest"); code != 1 || stdout != "" || stderr != "css: onlytest holds no non-test Go files; name each package directory\n" {
		t.Errorf("ciderui css onlytest = (code %d, stdout %q, stderr %q), want (1, \"\", no non-test Go files message)", code, stdout, stderr)
	}
	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: dir}, "css", "out.css", "pages/page.go"); code != 1 || stdout != "" || stderr != "css: pages/page.go is not a directory; name each package directory\n" {
		t.Errorf("ciderui css pages/page.go = (code %d, stdout %q, stderr %q), want (1, \"\", is not a directory message)", code, stdout, stderr)
	}

	if code, stdout, stderr := runCLI(t, cliEnv{bin: bin, dir: dir}, "css", "out.css", "pages", "admin"); code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("ciderui css pages admin = (code %d, stdout %q, stderr %q), want (0, \"\", \"\")", code, stdout, stderr)
	}
	cssBytes, err := os.ReadFile(filepath.Join(dir, "out.css"))
	if err != nil {
		t.Fatal(err)
	}
	built := string(cssBytes)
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
