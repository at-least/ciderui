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

	"github.com/at-least/ciderui"
	markup "github.com/at-least/ciderui/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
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
		Check(&rec, g.Raw(row.got), path)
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
	for _, row := range []struct {
		html     string
		problems int
	}{
		{`<p class="cui-no-such"></p>`, 1},
		{`<p class="cui-no-such"></p><p class="cui-nor-this"></p>`, 2},
	} {
		problems := ciderui.CheckMarkup(row.html)
		if len(problems) != row.problems {
			t.Fatalf("CheckMarkup found %d problems in %s, want %d: %q", len(problems), row.html, row.problems, problems)
		}
		want := "example.Render, refused by ciderui.CheckMarkup under go test: " + strings.Join(problems, "\n")
		if got, panicked := panicOf(func() { Render(g.Raw(row.html)) }); !panicked || got != want {
			t.Errorf("Render of %s panicked with %q, want %q", row.html, got, want)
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

type Also struct{ Class string }

func (a Also) Render(w io.Writer) error {
	return h.P(g.Attr("class", "root large "+a.Class)).Render(w)
}

func TestPagesClassFailsOnAPartWithoutThePagesClassAfterItsRootOrARow(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"p.go":       "package p\n\ntype Classed struct{ Class string }\n\ntype Also struct{ Class string }\n\ntype hidden struct{ Class string }\n\ntype Plain struct{ Name string }\n",
		"p_test.go":  "package p\n\ntype TestOnly struct{ Class string }\n",
		"readme.txt": "A package's folder holds files that are not Go.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writes := ClassRow{Root: "root large", Node: Classed{Class: PageClass}}
	alsoWrites := ClassRow{Root: "root large", Node: Also{Class: PageClass}}
	row := func(class string) []ClassRow {
		return []ClassRow{{Root: writes.Root, Node: Classed{Class: class}}, alsoWrites}
	}
	for _, testCase := range []struct {
		name     string
		rows     []ClassRow
		messages []string
	}{
		{"each exported struct of the package a row's part", []ClassRow{writes, alsoWrites}, nil},
		{"a part that writes a class of its own where the page's goes", row("small"), []string{`Classed: got <p class="root large small"></p>, want class="root large page-class"`}},
		{"a part that writes a class of its own after the page's", row(PageClass + " small"), []string{`Classed: got <p class="root large page-class small"></p>, want class="root large page-class"`}},
		{"a part that writes the page's class after more classes than its Root", []ClassRow{{Root: "large", Node: writes.Node}, alsoWrites}, []string{`Classed: got <p class="root large page-class"></p>, want class="large page-class"`}},
		{"each struct with a Class and no row", nil, []string{"Classed has a Class and no ClassRow", "Also has a Class and no ClassRow"}},
		{"the second struct with a Class and no row", []ClassRow{writes}, []string{"Also has a Class and no ClassRow"}},
	} {
		var rec recorder
		PagesClass(&rec, dir, testCase.rows)
		if !slices.Equal(rec.messages, testCase.messages) {
			t.Errorf("PagesClass of %s failed with\n%s\nwant\n%s", testCase.name, strings.Join(rec.messages, "\n"), strings.Join(testCase.messages, "\n"))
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

func TestPagesClassPanicsOnAGoFileThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.go")
	if err := os.WriteFile(broken, []byte("package p\n\ntype Classed struct{ Class string\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var rec recorder
	if got, panicked := panicOf(func() { PagesClass(&rec, dir, nil) }); !panicked || !strings.Contains(got, broken) {
		t.Errorf("PagesClass of a folder with a Go file that does not parse panicked with %q, want the file named", got)
	}
}
