package example

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	markup "github.com/at-least/ciderui/internal/example"
	"github.com/at-least/ciderui/internal/kit"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type recorder struct {
	testing.TB
	failures int
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.failures++
}

func TestCheckFailsWhereThePartDoesNotRenderAsTheExampleAtPath(t *testing.T) {
	const path = "site/footer/examples/footer.html"
	raw, err := os.ReadFile(filepath.Join(kit.Root, "components", path))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name     string
		got      string
		failures int
	}{
		{"the example's lines trimmed and joined", markup.Trimmed(string(raw)), 0},
		{"markup the example does not have", markup.Trimmed(string(raw)) + "x", 1},
		{"markup as long as the example's, not it", strings.TrimSuffix(markup.Trimmed(string(raw)), ">") + "?", 1},
	} {
		var rec recorder
		Check(&rec, g.Raw(row.got), path)
		if rec.failures != row.failures {
			t.Errorf("%s: Check of %s failed %d times, want %d", row.name, row.got, rec.failures, row.failures)
		}
	}
}

func TestDifferenceNamesTheExampleBothMarkupsAndWhereTheyFirstDiffer(t *testing.T) {
	const path = "site/btn/examples/btn.html"
	const short = "<p><b>a b</b></p>"
	digits := strings.Repeat("0123456789", 10)
	for _, row := range []struct {
		name, got, want, difference string
	}{
		{"the same markup", short, short, ""},
		{"a byte of another value", "<p><b>a c</b></p>", short, path + "\n got: <p><b>a c</b></p>\nwant: <p><b>a b</b></p>\nfirst differs at byte 8:\n got: \"<p><b>a c</b></p>\"\nwant: \"<p><b>a b</b></p>\""},
		{"the first byte", "a", short, path + "\n got: a\nwant: <p><b>a b</b></p>\nfirst differs at byte 0:\n got: \"a\"\nwant: \"<p><b>a b</b></p>\""},
		{"markup that ends where the example goes on", "<p><b>a b</b>", short, path + "\n got: <p><b>a b</b>\nwant: <p><b>a b</b></p>\nfirst differs at byte 13:\n got: \"<p><b>a b</b>\"\nwant: \"<p><b>a b</b></p>\""},
		{"long markup, 40 bytes each side of the difference", digits[:50] + "x" + digits[51:], digits, path + "\n got: " + digits[:50] + "x" + digits[51:] + "\nwant: " + digits + "\nfirst differs at byte 50:\n got: " + strconv.Quote(digits[10:50]+"x"+digits[51:90]) + "\nwant: " + strconv.Quote(digits[10:90])},
	} {
		if got := difference(path, row.got, row.want); got != row.difference {
			t.Errorf("difference(%q, %s, %s) =\n%s\nwant\n%s", path, row.got, row.want, got, row.difference)
		}
	}
}

func TestCheckPanicsOnAnExampleThatIsNotThere(t *testing.T) {
	var rec recorder
	if got, panicked := panicOf(func() { Check(&rec, g.Raw(""), "no-such/example.html") }); !panicked || !strings.Contains(got, "no-such/example.html") {
		t.Errorf("Check of an example that is not there panicked with %q, want the missing file named", got)
	}
}

func TestRenderWritesQuotesAsTheExamplesDo(t *testing.T) {
	got := Render(h.P(h.Title(`it's "a"`), g.Text(`it's "a"`)))
	if want := `<p title="it's &quot;a&quot;">it's &quot;a&quot;</p>`; got != want {
		t.Errorf("Render wrote %s, want %s", got, want)
	}
}

func TestRenderPanicsWithEachProblemCheckMarkupFinds(t *testing.T) {
	for html, count := range map[string]int{
		`<p class="cui-no-such"></p>`:                             1,
		`<p class="cui-no-such"></p><p class="cui-nor-this"></p>`: 2,
	} {
		problems := ciderui.CheckMarkup(html)
		if len(problems) != count {
			t.Fatalf("CheckMarkup found %d problems in %s, want %d: %q", len(problems), html, count, problems)
		}
		want := "example.Render, refused by ciderui.CheckMarkup under go test: " + strings.Join(problems, "\n")
		if got, panicked := panicOf(func() { Render(g.Raw(html)) }); !panicked || got != want {
			t.Errorf("Render of %s panicked with %q, want %q", html, got, want)
		}
	}
}

type failing struct{}

func (failing) Render(io.Writer) error { return errors.New("disk full") }

func TestRenderPanicsWithTheNodesError(t *testing.T) {
	if got, panicked := panicOf(func() { Render(failing{}) }); !panicked || got != "disk full" {
		t.Errorf("Render of a node that cannot write panicked with %q, want its error", got)
	}
}

func panicOf(fn func()) (message string, panicked bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message, panicked = fmt.Sprint(recovered), true
		}
	}()
	fn()
	return "", false
}

type Classed struct{ Class string }

func (c Classed) Render(w io.Writer) error {
	return h.P(g.Attr("class", "root large "+c.Class)).Render(w)
}

func TestPagesClassFailsOnAPartWithoutThePagesClassAfterItsRootOrARow(t *testing.T) {
	dir := t.TempDir()
	for name, source := range map[string]string{
		"p.go":      "package p\n\ntype Classed struct{ Class string }\n\ntype hidden struct{ Class string }\n\ntype Plain struct{ Name string }\n",
		"p_test.go": "package p\n\ntype TestOnly struct{ Class string }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writes := ClassRow{Root: "root large", Node: Classed{Class: PageClass}}
	row := func(class string) []ClassRow {
		return []ClassRow{{Root: writes.Root, Node: Classed{Class: class}}}
	}
	for _, testCase := range []struct {
		name     string
		rows     []ClassRow
		failures int
	}{
		{"each exported struct of the package a row's part", []ClassRow{writes}, 0},
		{"a part that writes a class of its own where the page's goes", row("small"), 1},
		{"a part that writes a class of its own after the page's", row(PageClass + " small"), 1},
		{"a part that writes the page's class after more classes than its Root", []ClassRow{{Root: "large", Node: writes.Node}}, 1},
		{"a struct with a Class and no row", nil, 1},
	} {
		var rec recorder
		PagesClass(&rec, dir, testCase.rows)
		if rec.failures != testCase.failures {
			t.Errorf("%s: PagesClass failed %d times, want %d", testCase.name, rec.failures, testCase.failures)
		}
	}
}

func TestPagesClassPanicsOnADirectoryThatIsNotThere(t *testing.T) {
	var rec recorder
	missing := filepath.Join(t.TempDir(), "no-such")
	if got, panicked := panicOf(func() { PagesClass(&rec, missing, nil) }); !panicked || !strings.Contains(got, missing) {
		t.Errorf("PagesClass(%q) panicked with %q, want the missing directory named", missing, got)
	}
}
