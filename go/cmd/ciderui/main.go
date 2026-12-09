// Command ciderui is the kit's command a site runs, one `tool` line in its go.mod:
//
//	go get -tool github.com/at-least/ciderui/go/cmd/ciderui
//	go tool ciderui check ./...
//	go tool ciderui css public/utilities.css ./pages
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/GaijinEntertainment/go-exhaustruct/v3/analyzer"
	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/internal/pinned"
	thtmlcheck "github.com/newlix/thtml/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

const usage = `usage: go tool ciderui check ./...: fails a ciderui struct literal that leaves a field out, and what thtml's analyzer refuses
       go tool ciderui css <out.css> <package dir>...: writes the utilities the directories' Go files use to <out.css>`

func main() {
	os.Exit(run(os.Args[1:], os.Stderr, check, compile))
}

// compile runs the pinned Tailwind on the entry: check and the usage read no tool, so a machine with no cache
// directory hears of it on css's path alone
func compile(entry, out string) error {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("pinned: %w", err)
	}
	tailwind, err := pinned.New(cacheDir, os.Environ(), http.DefaultClient).FetchTailwind()
	if err != nil {
		return err
	}
	return tailwind.Run(entry, out)
}

func run(args []string, stderr io.Writer, check func(stderr io.Writer, patterns []string) int, compile func(entry, out string) error) int {
	if reason := refusal(args); reason != "" {
		return writeStderr(stderr, 2, reason+"\n"+usage)
	}
	if args[0] == "check" {
		return check(stderr, args[1:])
	}
	if err := css(args[1], args[2:], compile); err != nil {
		return writeStderr(stderr, 1, "ciderui css:", err)
	}
	return 0
}

// why a command line is refused, or "" for one that is run. No flags: an option of the check would be a second
// way to run it, and a flag given to css would be a file named -h
func refusal(args []string) string {
	if at := slices.IndexFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "-") }); at >= 0 {
		return "ciderui: " + args[at] + ": ciderui takes no flags"
	}
	switch {
	case len(args) == 0:
		return "ciderui: needs a command, check or css"
	case args[0] == "check" && len(args) < 2:
		return "ciderui check: needs the packages to check"
	case args[0] == "css" && len(args) < 3:
		return "ciderui css: needs <out.css> and a package directory"
	case args[0] != "check" && args[0] != "css":
		return "ciderui: " + args[0] + ": no such command"
	}
	return ""
}

func writeStderr(stderr io.Writer, code int, values ...any) int {
	if _, err := fmt.Fprintln(stderr, values...); err != nil {
		return 1
	}
	return code
}

func newExhaustructAnalyzer() (*analysis.Analyzer, error) {
	// the repository's own test tooling (internal/) is no kit type a site
	// writes: a case leaves out what it does not use
	return analyzer.NewAnalyzer(
		[]string{`github\.com/at-least/ciderui/.*`},
		[]string{`github\.com/at-least/ciderui/internal/.*`},
	)
}

// check runs exhaustruct and thtml's analyzer; thtml's runs on a package that does not compile too, so its refusals,
// which name the fix (a child of the wrong kind), are printed before the compiler's errors
func check(stderr io.Writer, patterns []string) int {
	exhaustruct, err := newExhaustructAnalyzer()
	if err != nil {
		panic(err)
	}
	analyzers := []*analysis.Analyzer{exhaustruct, thtmlcheck.Analyzer}
	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadSyntax | packages.NeedModule, Tests: true}, patterns...)
	if err == nil && len(loaded) == 0 {
		err = fmt.Errorf("%s matched no packages", strings.Join(patterns, " "))
	}
	if err != nil {
		return writeStderr(stderr, 1, "ciderui check:", err)
	}
	graph, err := checker.Analyze(analyzers, loaded, nil)
	if err != nil {
		return writeStderr(stderr, 1, "ciderui check:", err)
	}
	loadErrors := loadErrorLines(loaded)
	for _, line := range slices.Concat(diagnosticLines(graph), loadErrors) {
		if _, writeErr := fmt.Fprintln(stderr, line); writeErr != nil {
			return 1
		}
	}
	if _, err := io.WriteString(stderr, notCheckedLine(graph)); err != nil {
		return 1
	}
	return exitCode(len(loadErrors), graph)
}

// the lines checker.Graph.PrintText writes for the packages named, each once (a file of a package with tests is in
// two packages), less the "<analyzer>: analysis skipped due to errors in package" it writes for a package not
// checked: that names an analyzer a site never named, once an analyzer, and notCheckedLine says it once
func diagnosticLines(graph *checker.Graph) []string {
	var lines []string
	for act := range graph.All() {
		if !act.IsRoot || act.Err != nil {
			continue
		}
		fset := act.Package.Fset
		for _, diag := range act.Diagnostics {
			parts := []string{fmt.Sprintf("%s: %s", fset.Position(diag.Pos), diag.Message)}
			for _, related := range diag.Related {
				parts = append(parts, fmt.Sprintf("%s: \t%s", fset.Position(related.Pos), related.Message))
			}
			if line := strings.Join(parts, "\n"); !slices.Contains(lines, line) {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

// the lines packages.PrintErrors writes, which writes them to os.Stderr alone: each package's errors, dependencies
// first, and a module's error once; each line once, for a package with tests is loaded twice, and go build's
// report of a package the type checker found errors in left out, for it is the same errors under a "# <package>"
// line with paths relative to the working directory, where the type checker's are absolute as a diagnostic's are
func loadErrorLines(loaded []*packages.Package) []string {
	var lines []string
	modules := map[*packages.Module]bool{}
	for pkg := range packages.Postorder(loaded) {
		typeChecked := slices.ContainsFunc(pkg.Errors, func(err packages.Error) bool { return err.Kind == packages.TypeError })
		for _, err := range pkg.Errors {
			if typeChecked && err.Kind == packages.ListError && strings.HasPrefix(err.Msg, "# ") {
				continue
			}
			if line := err.Error(); !slices.Contains(lines, line) {
				lines = append(lines, line)
			}
		}
		if mod := pkg.Module; mod != nil && mod.Error != nil && !modules[mod] {
			modules[mod] = true
			lines = append(lines, mod.Error.Err)
		}
	}
	return lines
}

// each package not checked, named once: checker.Graph.PrintText says "analysis skipped due to errors in package"
// once an analyzer and names none
func notCheckedLine(graph *checker.Graph) string {
	var paths []string
	for act := range graph.All() {
		// a test binary's generated main (ID "<package>.test") fails for its package alone, which is named
		if act.Err != nil && !strings.HasSuffix(act.Package.ID, ".test") {
			paths = append(paths, act.Package.PkgPath)
		}
	}
	if len(paths) == 0 {
		return ""
	}
	slices.Sort(paths)
	return "ciderui check: not checked: " + strings.Join(slices.Compact(paths), " ") + "\n"
}

// the codes go vet's drivers exit with, which a site's build reads
const (
	exitClean      = 0
	exitNotChecked = 1
	exitDiagnosed  = 3
)

func exitCode(loadErrorCount int, graph *checker.Graph) int {
	failed := loadErrorCount > 0
	diagnosed := false
	for act := range graph.All() {
		failed = failed || act.Err != nil
		diagnosed = diagnosed || act.IsRoot && len(act.Diagnostics) > 0
	}
	switch {
	case failed:
		return exitNotChecked
	case diagnosed:
		return exitDiagnosed
	}
	return exitClean
}

func cssSources(dirs []string) ([]string, error) {
	// each directory checked here: Tailwind scans a missing one, or one of no Go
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
