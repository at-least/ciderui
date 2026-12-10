package example

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	markup "github.com/at-least/ciderui/internal/example"
	"github.com/newlix/thtml"
)

type recorder struct {
	testing.TB
	messages []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.messages = append(r.messages, fmt.Sprintf(format, args...))
}

func TestCheckFailsWhereThePartDoesNotRenderAsTheExampleAtPath(t *testing.T) {
	const path = "../../../components/site/footer/examples/footer.html"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	example := markup.Trimmed(string(raw))
	for _, row := range []struct {
		name     string
		got      string
		failures int
	}{
		{"the example's lines trimmed and joined", example, 0},
		{"markup the example does not have", example + "x", 1},
		{"markup as long as the example's, not it", strings.TrimSuffix(example, ">") + "?", 1},
		{"the example's markup with blank lines around it", example + "\n\n", 1},
	} {
		var rec recorder
		Check(&rec, thtml.Raw(row.got), path) //thtml:raw the markup Check is held to
		if len(rec.messages) != row.failures {
			t.Errorf("Check of %s failed %d times, want %d", row.name, len(rec.messages), row.failures)
		}
		for _, message := range rec.messages {
			if !strings.HasPrefix(message, path+"\n got: ") || !strings.Contains(message, "\nfirst differs at byte ") {
				t.Errorf("Check of %s failed with %q, want the example's path, both markups and the byte where they first differ", row.name, message)
			}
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
	if got, panicked := panicOf(func() { Check(&rec, thtml.Text(""), "no-such/example.html") }); !panicked || !strings.Contains(got, "no-such/example.html") {
		t.Errorf("Check of an example that is not there panicked with %q, want the missing file named", got)
	}
}

func TestRenderWritesQuotesAsTheExamplesDo(t *testing.T) {
	got := Render(thtml.P{Title: new(`it's "a"`), Children: []thtml.Phrasing{thtml.Text(`it's "a"`)}})
	if want := `<p title="it's &quot;a&quot;">it's "a"</p>`; got != want {
		t.Errorf("Render wrote %s, want %s", got, want)
	}
}

func TestRenderPanicsWhenCheckMarkupRefusesTheMarkup(t *testing.T) {
	const html = `<p class="cui-no-such"></p>`
	refused := thtml.Raw(html) //thtml:raw markup CheckMarkup refuses, which no typed part writes
	if got, panicked := panicOf(func() { Render(refused) }); !panicked || !strings.HasPrefix(got, "example.Render, refused by ciderui.CheckMarkup") {
		t.Errorf("Render of %s panicked with %q, want example.Render named as refused by ciderui.CheckMarkup", html, got)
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

// Classed and Also stand for parts that decorate the caller's element: the kit's classes, then the page's.
type Classed struct{ Element thtml.P }

func (c Classed) Render(w io.Writer) error {
	p := c.Element
	p.Class = append([]thtml.Class{"root", "large"}, p.Class...)
	return p.Render(w)
}

type Also struct{ Element thtml.P }

func (a Also) Render(w io.Writer) error {
	p := a.Element
	p.Class = append([]thtml.Class{"root", "large"}, p.Class...)
	return p.Render(w)
}

func page(classes ...thtml.Class) thtml.P { return thtml.P{Class: classes} }

func TestPagesClassFailsOnAPartWithoutThePagesClassAfterItsRootOrARow(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"p.go":       "package p\n\ntype Classed struct {\n\tElement thtml.P `thtml:\"owns=Children\"`\n}\n\ntype Also struct {\n\tName  string\n\tInput thtml.Input `thtml:\"owns=Type,ID\"`\n}\n\ntype hidden struct {\n\tElement thtml.P `thtml:\"owns=Children\"`\n}\n\ntype Plain struct {\n\tName string\n\tHref thtml.URL\n\tbody thtml.P\n}\n",
		"p_test.go":  "package p\n\ntype TestOnly struct {\n\tElement thtml.P `thtml:\"owns=Children\"`\n}\n",
		"readme.txt": "A package's folder holds files that are not Go.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writes := ClassRow{Root: "root large", Node: Classed{Element: page(PageClass)}}
	alsoWrites := ClassRow{Root: "root large", Node: Also{Element: page(PageClass)}}
	row := func(classes ...thtml.Class) []ClassRow {
		return []ClassRow{{Root: writes.Root, Node: Classed{Element: page(classes...)}}, alsoWrites}
	}
	for _, testCase := range []struct {
		name     string
		rows     []ClassRow
		messages []string
	}{
		{"each exported struct of the package a row's part", []ClassRow{writes, alsoWrites}, nil},
		{"a part that writes a class of its own where the page's goes", row("small"), []string{`Classed: got <p class="root large small"></p>, want class="root large page-class"`}},
		{"a part that writes a class of its own after the page's", row(PageClass, "small"), []string{`Classed: got <p class="root large page-class small"></p>, want class="root large page-class"`}},
		{"a part that writes the page's class after more classes than its Root", []ClassRow{{Root: "large", Node: writes.Node}, alsoWrites}, []string{`Classed: got <p class="root large page-class"></p>, want class="large page-class"`}},
		{"each decorating struct and no row", nil, []string{"Classed decorates the caller's element and has no ClassRow", "Also decorates the caller's element and has no ClassRow"}},
		{"the second decorating struct and no row", []ClassRow{writes}, []string{"Also decorates the caller's element and has no ClassRow"}},
	} {
		var rec recorder
		PagesClass(&rec, dir, testCase.rows)
		if !slices.Equal(rec.messages, testCase.messages) {
			t.Errorf("PagesClass of %s failed with\n%s\nwant\n%s", testCase.name, strings.Join(rec.messages, "\n"), strings.Join(testCase.messages, "\n"))
		}
	}
}

// Generic stands for a part with a type parameter, whose %T carries its type arguments.
type Generic[E any] struct{ Element thtml.P }

func (g Generic[E]) Render(w io.Writer) error {
	p := g.Element
	p.Class = append([]thtml.Class{"root"}, p.Class...)
	return p.Render(w)
}

func TestPagesClassHoldsAGenericPartByItsNameWithoutTypeArguments(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte("package p\n\ntype Generic[E any] struct {\n\tElement thtml.P\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var rec recorder
	PagesClass(&rec, dir, []ClassRow{{Root: "root", Node: Generic[int]{Element: page(PageClass)}}})
	if rec.messages != nil {
		t.Errorf("PagesClass of Generic[int] with its row failed with\n%s\nwant no failure", strings.Join(rec.messages, "\n"))
	}
}

func TestPagesClassOfARootOfNoClassWantsThePagesClassAlone(t *testing.T) {
	var rec recorder
	PagesClass(&rec, t.TempDir(), []ClassRow{{Root: "", Node: page(PageClass)}})
	if rec.messages != nil {
		t.Errorf("PagesClass of a part that writes no class of its own failed with\n%s\nwant no failure", strings.Join(rec.messages, "\n"))
	}
}

func TestPagesClassPanicsOnADirectoryThatIsNotThere(t *testing.T) {
	var rec recorder
	missing := filepath.Join(t.TempDir(), "no-such")
	if got, panicked := panicOf(func() { PagesClass(&rec, missing, nil) }); !panicked || !strings.Contains(got, missing) {
		t.Errorf("PagesClass(%q) panicked with %q, want the missing directory named", missing, got)
	}
}

func TestPagesClassPanicsOnAGoFileThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.go")
	if err := os.WriteFile(broken, []byte("package p\n\ntype Classed struct{ Element thtml.P\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var rec recorder
	if got, panicked := panicOf(func() { PagesClass(&rec, dir, nil) }); !panicked || !strings.Contains(got, broken) {
		t.Errorf("PagesClass of a folder with a Go file that does not parse panicked with %q, want the file named", got)
	}
}

func TestDecoratorsAreTheExportedStructsHoldingAThtmlElementOrTheirTypeParameter(t *testing.T) {
	dir := t.TempDir()
	source := "package p\n\n" +
		"type Link struct {\n\tElement thtml.A\n}\n\n" +
		"type Btn[E thtml.A | thtml.Button] struct {\n\tElement E\n\tLabel   string\n}\n\n" +
		"type Slot struct {\n\tChildren []thtml.Flow\n\tHref     thtml.URL\n\tLead     thtml.Phrasing\n}\n\n" +
		"type Kept struct {\n\tbody thtml.P\n}\n\n" +
		"type other[E any] struct {\n\tElement thtml.A\n}\n\n" +
		"type Named[E any] struct {\n\tValue F\n}\n\n" +
		"type Dated struct {\n\tWhen time.Time\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "testdata.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, want := Decorators(dir), []string{"Link", "Btn"}; !slices.Equal(got, want) {
		t.Errorf("Decorators = %q, want %q", got, want)
	}
}

func TestNormalizedReadsTwoSpellingsOfOneMarkupAsOneAndAnotherValueAsAnother(t *testing.T) {
	const thtmlWrites = `<form action="/out" hidden="hidden" id="post"></form><svg viewBox="0 0 1 1" width="1"><path d="M0 0"></path></svg>`
	for _, row := range []struct {
		name, html string
		same       bool
	}{
		{"TypedHTML's order, a bare boolean, xmlns and a self-closed shape", `<form id="post" action="/out" hidden></form><svg xmlns="http://www.w3.org/2000/svg" width="1" viewBox="0 0 1 1"><path d="M0 0"/></svg>`, true},
		{"an attribute of another value", `<form action="/in" hidden="hidden" id="post"></form><svg viewBox="0 0 1 1" width="1"><path d="M0 0"></path></svg>`, false},
		{"text where there was none", thtmlWrites + " ", false},
	} {
		if got := Normalized(row.html) == Normalized(thtmlWrites); got != row.same {
			t.Errorf("Normalized(%s) == Normalized(%s) is %v, want %v (%s)", row.html, thtmlWrites, got, row.same, row.name)
		}
	}
	// only a boolean attribute is the same bare: an input's value of its own name is not its empty value
	if Normalized(`<input value="value">`) == Normalized(`<input value="">`) {
		t.Errorf(`Normalized reads <input value="value"> as <input value="">`)
	}
}
