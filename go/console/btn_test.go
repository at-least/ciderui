package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

func consoleBtn(label string) console.ConsoleBtn[thtml.Button] {
	return console.ConsoleBtn[thtml.Button]{Element: thtml.Button{}, Label: label, Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
}

func row(children ...thtml.Flow) thtml.Div {
	return div("flex flex-wrap items-center gap-3", children...)
}

func TestConsoleBtnRendersTheExamples(t *testing.T) {
	withVariant := func(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn[thtml.Button] {
		btn := consoleBtn(label)
		btn.Variant = variant
		return btn
	}
	destructive := func(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn[thtml.Button] {
		btn := withVariant(label, variant)
		btn.Destructive = true
		return btn
	}
	gray, filled, plain := console.ConsoleBtnVariantGray, console.ConsoleBtnVariantFilled, console.ConsoleBtnVariantPlain
	sized := func(label string, size console.ConsoleBtnSize) console.ConsoleBtn[thtml.Button] {
		btn := consoleBtn(label)
		btn.Size = size
		return btn
	}
	disabled := func(btn console.ConsoleBtn[thtml.Button]) console.ConsoleBtn[thtml.Button] {
		btn.Element.Disabled = true
		return btn
	}
	medium := console.ConsoleBtnSizeMedium
	// an icon button is the kit's own classes, written inside its parts (decision 55)
	icon := thtml.Button{Class: classes("cui-console-btn cui-console-btn-icon"), Type: thtml.ButtonTypeButton, ARIA: thtml.ARIA{Label: "Copy"}, Children: []thtml.Phrasing{lucide.Copy}}
	for _, item := range []struct {
		path string
		node thtml.Node
	}{
		{"variants", row(withVariant("Compare", gray), withVariant("Resolve", filled), withVariant("See All", plain), destructive("Delete", gray), destructive("Delete Project", filled), destructive("Remove", plain))},
		{"sizes", row(sized("Small", console.ConsoleBtnSizeSmall), sized("Medium", medium), sized("Large", console.ConsoleBtnSizeLarge))},
		{"disabled", row(disabled(withVariant("Compare", gray)), disabled(withVariant("Resolve", filled)), disabled(withVariant("See All", plain)), disabled(destructive("Delete", gray)))},
		{"icon", icon},
	} {
		example.Check(t, item.node, "../../components/console/console-btn/examples/"+item.path+".html")
	}
}

func TestConsoleBtnOnALinkIsALinkOfTheButtonsLook(t *testing.T) {
	btn := console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "#assets", ARIA: thtml.ARIA{Disabled: thtml.True}}, Label: "Assets", Icon: nil, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	want := `<a href="#assets" class="cui-console-btn" aria-disabled="true" data-variant="plain">Assets</a>`
	if got := example.Render(btn); got != want {
		t.Errorf("a ConsoleBtn on a link rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestConsoleBtnSetsItsIconBeforeItsLabel(t *testing.T) {
	btn := consoleBtn("Copy")
	btn.Icon = lucide.Copy
	want := `<button type="button" class="cui-console-btn">` + example.Render(lucide.Copy) + `Copy</button>`
	if got := example.Render(btn); got != want {
		t.Errorf("a ConsoleBtn with an Icon rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestConsoleBtnKeepsTheTypeAPageGives(t *testing.T) {
	btn := consoleBtn("Save")
	btn.Element.Type = thtml.ButtonTypeSubmit
	want := `<button type="submit" class="cui-console-btn">Save</button>`
	if got := example.Render(btn); got != want {
		t.Errorf("a ConsoleBtn on a submit button rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestConsoleBtnKeepsThePagesDataBesideItsOwn(t *testing.T) {
	btn := consoleBtn("Save")
	btn.Variant, btn.Element.Dataset = console.ConsoleBtnVariantFilled, thtml.Dataset{"job": "7"}
	want := `<button type="button" class="cui-console-btn" data-job="7" data-variant="filled">Save</button>`
	if got := example.Render(btn); got != want {
		t.Errorf("a ConsoleBtn whose button carries the page's data rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestConsoleBtnOfNoLabelAndAnIDWritesItEmptyForThePagesScript(t *testing.T) {
	// a confirmation's ok button, named by the script that opens the dialog ("Delete", "Refund"): the page invents no word
	btn := consoleBtn("")
	btn.Element = thtml.Button{Type: thtml.ButtonTypeSubmit, ID: "confirm-ok"}
	want := `<button type="submit" class="cui-console-btn" id="confirm-ok"></button>`
	if got := example.Render(btn); got != want {
		t.Errorf("a ConsoleBtn of no Label and an id rendered\n got: %s\nwant: %s", got, want)
	}
}

func TestConsoleBtnPanics(t *testing.T) {
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"no Label", consoleBtn(""), "console.ConsoleBtn needs a Label, or an Element ID by which the page's script writes it"},
		{"a button's Children", func() thtml.Node {
			btn := consoleBtn("Save")
			btn.Element = builtApart(thtml.Button{Children: []thtml.Phrasing{thtml.Text("x")}})
			return btn
		}(), "console.ConsoleBtn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a link's Children", console.ConsoleBtn[thtml.A]{Element: builtApart(thtml.A{Href: "/x", Children: []thtml.Phrasing{thtml.Text("x")}}), Label: "Save", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}, "console.ConsoleBtn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a data-variant of the page's", func() thtml.Node {
			btn := consoleBtn("Save")
			btn.Element.Dataset = thtml.Dataset{"variant": "x"}
			return btn
		}(), "console.ConsoleBtn writes data-variant itself: leave it out of Dataset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicOf(tc.node); got != tc.want {
				t.Errorf("a ConsoleBtn with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
