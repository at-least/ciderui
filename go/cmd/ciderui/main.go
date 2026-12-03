// Command ciderui is the kit's command a site runs, one `tool` line in its go.mod:
//
//	go get -tool github.com/at-least/ciderui/go/cmd/ciderui
//	go tool ciderui check ./...
//	go tool ciderui css public/utilities.css ./pages
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/GaijinEntertainment/go-exhaustruct/v3/analyzer"
	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/internal/pinned"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

const usage = `usage: go tool ciderui check ./...: fails a ciderui struct literal that leaves a field out
       go tool ciderui css <out.css> <package dir>...: writes the utilities the directories' Go files use to <out.css>`

func main() {
	os.Exit(run(os.Args[1:], os.Stderr, check, func(out string, dirs []string) error {
		return css(out, dirs, pinned.RunTailwind)
	}))
}

func run(args []string, stderr io.Writer, runCheck func([]string), runCSS func(string, []string) error) int {
	// @trap: no flags: singlechecker's (-e, -fix, -test=false) would each be a second
	// way to run the one check, and a flag given to css would be a file named -h
	flagged := slices.ContainsFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "-") })
	switch {
	case !flagged && len(args) >= 2 && args[0] == "check":
		runCheck(args[1:])
		return 0
	case !flagged && len(args) >= 3 && args[0] == "css":
		if err := runCSS(args[1], args[2:]); err != nil {
			return writeStderr(stderr, 1, "css:", err)
		}
		return 0
	default:
		return writeStderr(stderr, 2, usage)
	}
}

func writeStderr(stderr io.Writer, code int, values ...any) int {
	if _, err := fmt.Fprintln(stderr, values...); err != nil {
		return 1
	}
	return code
}

func newExhaustructAnalyzer() (*analysis.Analyzer, error) {
	// @invariant: the repository's own test tooling (internal/) is no kit type a site
	// writes: a case leaves out what it does not use
	return analyzer.NewAnalyzer(
		[]string{`github\.com/at-least/ciderui/.*`},
		[]string{`github\.com/at-least/ciderui/internal/.*`},
	)
}

func check(packages []string) {
	exhaustruct, err := newExhaustructAnalyzer()
	if err != nil {
		panic(err)
	}
	// @external: singlechecker reads os.Args itself
	os.Args = append([]string{os.Args[0]}, packages...)
	singlechecker.Main(exhaustruct)
}

func cssSources(dirs []string) ([]string, error) {
	// @trap: each directory checked here: Tailwind scans a missing one, or one of no Go
	// files, as empty, and the sheet would lack every utility its pages use, silently
	var sources []string
	for _, dir := range dirs {
		if strings.Contains(dir, "...") {
			return nil, fmt.Errorf("%s: name each package directory, not a ... pattern", dir)
		}
		info, err := os.Stat(dir)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s is not a directory; name each package directory", dir)
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		glob := filepath.Join(abs, "*.go")
		files, err := filepath.Glob(glob)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(files, func(file string) bool { return !strings.HasSuffix(file, "_test.go") }) {
			return nil, fmt.Errorf("%s holds no non-test Go files; name each package directory", dir)
		}
		sources = append(sources, fmt.Sprintf("%q", glob), fmt.Sprintf("not %q", filepath.Join(abs, "*_test.go")))
	}
	return sources, nil
}

func css(out string, dirs []string, compile func(entry, out string) error) error {
	sources, err := cssSources(dirs)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "ciderui-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := ciderui.WriteCSS(tmp); err != nil {
		return err
	}
	entry := filepath.Join(tmp, "entry.css")
	if err := os.WriteFile(entry, []byte(pinned.UtilitiesEntry(filepath.Join(tmp, "utilities.css"), sources...)), 0o644); err != nil {
		return err
	}
	return compile(entry, out)
}
