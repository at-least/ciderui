package site_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	markup "github.com/at-least/ciderui/internal/example"
	"github.com/newlix/thtml"
)

func TestLinkRendersTheExample(t *testing.T) {
	example.Check(t, thtml.P{Children: []thtml.Phrasing{
		thtml.Text("Read the "),
		site.Link{Element: thtml.A{Href: "#guide", Children: text("guide")}},
		thtml.Text(" first."),
	}}, "../../components/site/link/examples/inline.html")
}

func TestMessageRendersTheExample(t *testing.T) {
	example.Check(t, thtml.Div{Class: []thtml.Class{"max-w-[460px]"}, Children: []thtml.Flow{
		site.Message[thtml.P]{Element: thtml.P{Children: text("We sent a code to 0912 345 678.")}, Error: false},
		site.Message[thtml.P]{Element: thtml.P{Children: text("That code has expired. Ask for a new one.")}, Error: true},
		site.Message[thtml.P]{Element: thtml.P{}, Error: false},
	}}, "../../components/site/message/examples/message.html")
}

func TestMessageMayBeABlock(t *testing.T) {
	// a result that is a list: the slot is a <div>
	result := site.Message[thtml.Div]{Element: thtml.Div{ID: "result", Children: []thtml.Flow{thtml.Ul{Children: []thtml.Li{{Children: []thtml.Flow{thtml.Text("A1")}}}}}}, Error: false}
	want := `<div class="cui-message" id="result" role="status"><ul><li>A1</li></ul></div>`
	if got := example.Render(result); got != want {
		t.Errorf("a block message wrote\n got: %s\nwant: %s", got, want)
	}
	const panics = "site.Message writes its Element's Role itself: leave Role out, and set what the part's own fields offer"
	if got := panicOf(site.Message[thtml.Div]{Element: builtApart(thtml.Div{Role: thtml.RoleAlert}), Error: false}); got != panics {
		t.Errorf("a block Message with a Role: Render panicked with %q, want %q", got, panics)
	}
}

func TestMessagePanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		node site.Message[thtml.P]
		want string
	}{
		{"the p's Role", site.Message[thtml.P]{Element: builtApart(thtml.P{Role: thtml.RoleAlert}), Error: false}, "site.Message writes its Element's Role itself: leave Role out, and set what the part's own fields offer"},
		{"the p's data-state", site.Message[thtml.P]{Element: thtml.P{Dataset: thtml.Dataset{"state": "x"}}, Error: false}, "site.Message writes data-state itself: leave it out of Dataset"},
	} {
		if got := panicOf(tc.node); got != tc.want {
			t.Errorf("a Message with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
		}
	}
}

func dl() site.Dl {
	return site.Dl{Element: thtml.Dl{Class: []thtml.Class{"max-w-[692px]"}}, Items: []site.DlItem{
		{Term: "Order", Details: []thtml.Flow{thtml.Text("W123456789")}},
		{Term: "Placed", Details: []thtml.Flow{thtml.Text("12 November 2026")}},
		{Term: "Paid With", Details: []thtml.Flow{thtml.Text("Visa ending in 4242")}},
		{Term: "Receipt", Details: []thtml.Flow{thtml.Text("receipts@example.com")}},
	}}
}

func TestDlRendersTheExample(t *testing.T) {
	example.Check(t, dl(), "../../components/site/dl/examples/dl.html")
}

func TestDlPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Dl)
		want   string
	}{
		{"the dl's Children", func(d *site.Dl) { d.Element = thtml.Dl{Children: []thtml.DlChild{thtml.Dt{}}} }, "site.Dl writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := dl()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Dl with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func list() site.List {
	return site.List{Rows: []site.ListRow{
		{Title: "Software keyboard fails to appear in a playground app", Href: "#keyboard", Detail: "The on-screen keyboard does not appear when editing a text field in an app made and run in Swift Playgrounds. It happens in a new, empty app too, with no code of its own.", Aside: "3 replies · 8m"},
		{Title: "Enrollment still pending after ten days", Href: "#enrollment", Detail: "Payment went through and the ID was sent the same day.", Aside: "12 replies · 2h"},
		{Title: "Widgets stop refreshing after an update", Href: "#widgets", Detail: "", Aside: ""},
	}}
}

func TestListRendersTheExample(t *testing.T) {
	example.Check(t, list(), "../../components/site/list/examples/list.html")
}

func TestListPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.List)
		want   string
	}{
		{"Rows[1] with no Href", func(l *site.List) { l.Rows[1].Href = "" }, "site.List.Rows[1] needs an Href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := list()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a List with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// the prose's inside is markdown's, read from the example itself: what Prose writes is the box around it
func TestProseRendersTheExamples(t *testing.T) {
	for _, name := range []string{"prose", "code"} {
		path := "../../components/site/prose/examples/" + name + ".html"
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(markup.Trimmed(string(raw)), `<div class="cui-prose">`), "</div>")
		example.Check(t, site.Prose{Children: []thtml.Flow{thtml.Raw(inner)}}, path) //thtml:raw markdown's HTML, the example's own
	}
}

func TestSkipRendersTheExample(t *testing.T) {
	skip := buyLink(site.BtnVariantPrimary, site.BtnSizeMedium)
	skip.Element, skip.Label = thtml.A{Href: "#main", Class: []thtml.Class{"cui-skip"}}, "Skip to Content"
	example.Check(t, group{skip, thtml.Main{ID: "main", Tabindex: new(-1), Children: []thtml.Flow{thtml.Text("The page")}}}, "../../components/site/skip/examples/skip.html")
}

func TestTypeIsTheLadderOfTypeCSS(t *testing.T) {
	raw, err := os.ReadFile("../../type.css")
	if err != nil {
		t.Fatal(err)
	}
	var want []thtml.Class
	for _, match := range regexp.MustCompile(`(?m)^@utility (cui-[a-z0-9-]+)`).FindAllStringSubmatch(string(raw), -1) {
		want = append(want, thtml.Class(match[1]))
	}
	// every constant of type.go, in its order, so one a rung lacks fails as one missing
	file, err := parser.ParseFile(token.NewFileSet(), "type.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []thtml.Class
	ast.Inspect(file, func(node ast.Node) bool {
		if value, ok := node.(*ast.ValueSpec); ok {
			literal, _ := value.Values[0].(*ast.BasicLit)
			unquoted, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, thtml.Class(unquoted))
		}
		return true
	})
	if !slices.Equal(got, want) {
		t.Errorf("site's type constants are\n%v\ntype.css's @utility rungs are\n%v", got, want)
	}
}
