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

func TestConsoleBtnKeepsThePagesDataBesideItsOwn(t *testing.T) {
	page := thtml.Dataset{"job": "7"}
	for _, tc := range []struct {
		name string
		btn  thtml.Node
		want string
	}{
		{"a button", console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Dataset: page}, Label: "Save", Icon: nil, Variant: console.ConsoleBtnVariantFilled, Size: console.ConsoleBtnSizeMedium, Destructive: false}, `<button type="button" class="cui-console-btn" data-job="7" data-variant="filled">Save</button>`},
		{"a link", console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "/jobs/7", Dataset: page}, Label: "Open", Icon: nil, Variant: console.ConsoleBtnVariantFilled, Size: console.ConsoleBtnSizeMedium, Destructive: false}, `<a href="/jobs/7" class="cui-console-btn" data-job="7" data-variant="filled">Open</a>`},
	} {
		if got := example.Render(tc.btn); got != tc.want {
			t.Errorf("a filled ConsoleBtn on %s carrying the page's data-job=\"7\" wrote\n got: %s\nwant: %s", tc.name, got, tc.want)
		}
	}
}

func TestConsoleBtnRefusesADataVariantOfThePages(t *testing.T) {
	const want = "console.ConsoleBtn writes data-variant itself: leave it out of Dataset"
	page := thtml.Dataset{"variant": "x"}
	for _, tc := range []struct {
		name string
		btn  thtml.Node
	}{
		{"a button", console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Dataset: page}, Label: "Save", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}},
		{"a link", console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "/x", Dataset: page}, Label: "Open", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}},
	} {
		if got := panicOf(tc.btn); got != want {
			t.Errorf("a ConsoleBtn on %s whose Dataset holds data-variant=\"x\": Render panicked with %q, want %q", tc.name, got, want)
		}
	}
}
