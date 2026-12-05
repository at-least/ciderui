package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func consoleBtn(label string) console.ConsoleBtn {
	return console.ConsoleBtn{Href: "", Label: label, Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: ""}
}

func row(children ...g.Node) g.Node {
	return h.Div(h.Class("flex flex-wrap items-center gap-3"), g.Group(children))
}

func TestConsoleBtnRendersTheExamples(t *testing.T) {
	withVariant := func(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn {
		btn := consoleBtn(label)
		btn.Variant = variant
		return btn
	}
	destructive := func(label string, variant console.ConsoleBtnVariant) console.ConsoleBtn {
		btn := withVariant(label, variant)
		btn.Destructive = true
		return btn
	}
	gray, filled, plain := console.ConsoleBtnVariantGray, console.ConsoleBtnVariantFilled, console.ConsoleBtnVariantPlain
	sized := func(label string, size console.ConsoleBtnSize) console.ConsoleBtn {
		btn := consoleBtn(label)
		btn.Size = size
		return btn
	}
	disabled := func(btn console.ConsoleBtn) console.ConsoleBtn {
		btn.Attrs = h.Disabled()
		return btn
	}
	copyIcon := func(size string) g.Node {
		return h.Button(h.Class("cui-console-btn cui-console-btn-icon"), g.If(size != "", h.Data("size", size)), h.Data("shape", "capsule"), h.Type("button"), h.Aria("label", "Copy"), lucide.Copy)
	}
	busy := withVariant("Save", filled)
	busy.Submit, busy.Attrs = true, h.Aria("busy", "true")
	medium := console.ConsoleBtnSizeMedium
	for _, item := range []struct {
		path string
		node g.Node
	}{
		{"variants", row(withVariant("Compare", gray), withVariant("Resolve", filled), withVariant("See All", plain), destructive("Delete", gray), destructive("Delete Project", filled), destructive("Remove", plain))},
		{"sizes", row(sized("Small", console.ConsoleBtnSizeSmall), sized("Medium", medium), sized("Large", console.ConsoleBtnSizeLarge))},
		{"disabled", row(disabled(withVariant("Compare", gray)), disabled(withVariant("Resolve", filled)), disabled(withVariant("See All", plain)), disabled(destructive("Delete", gray)))},
		{"icon", copyIcon("")},
		{"busy", busy},
		{"capsule", row(copyIcon("sm"), copyIcon(""), copyIcon("lg"))},
	} {
		example.Check(t, item.node, "console/console-btn/examples/"+item.path+".html", "")
	}
}

func TestConsoleBtnPanics(t *testing.T) {
	example.Panics(t, func() console.ConsoleBtn { return consoleBtn("Save") }, []example.Break[console.ConsoleBtn]{
		{Want: "console.ConsoleBtn has an Href and Submit: a link sends no form", Change: func(b *console.ConsoleBtn) { b.Href = "/x"; b.Submit = true }},
		{Want: "console.ConsoleBtn needs a Label", Change: func(b *console.ConsoleBtn) { b.Label = "" }},
	})
}
