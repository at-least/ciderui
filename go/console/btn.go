package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type ConsoleBtnVariant struct{ value string }

var (
	ConsoleBtnVariantGray   = ConsoleBtnVariant{value: ""}
	ConsoleBtnVariantFilled = ConsoleBtnVariant{"filled"}
	ConsoleBtnVariantPlain  = ConsoleBtnVariant{"plain"}
)

type ConsoleBtnSize struct{ value string }

var (
	ConsoleBtnSizeSmall  = ConsoleBtnSize{"sm"}
	ConsoleBtnSizeMedium = ConsoleBtnSize{value: ""}
)

// ConsoleBtn is App Store Connect's button on the page's own link or button, Element: its href, its type (a submit;
// a button of none is type="button"), disabled, ARIA, htmx, a command and the page's classes are the page's, kept as
// written; the button's class goes first, and its words and data-variant, data-color and data-size are the part's.
type ConsoleBtn[E thtml.A | thtml.Button] struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Element     E `thtml:"owns=Children"`
	Label       string
	Variant     ConsoleBtnVariant
	Size        ConsoleBtnSize
	Destructive bool
}

func (b ConsoleBtn[E]) HTML() []thtml.Phrasing {
	need.Field("console.ConsoleBtn", "a Label", b.Label)
	color := ""
	if b.Destructive {
		color = "error"
	}
	data := thtml.Dataset{"variant": b.Variant.value, "color": color, "size": b.Size.value}
	if link, ok := any(b.Element).(thtml.A); ok {
		need.Unset("console.ConsoleBtn", "Element", "Children", link.Children)
		link.Class, link.Dataset, link.Children = attr.Classes(link.Class, "cui-console-btn"), attr.Dataset("console.ConsoleBtn", link.Dataset, data), text(b.Label)
		return []thtml.Phrasing{link}
	}
	button, _ := any(b.Element).(thtml.Button)
	need.Unset("console.ConsoleBtn", "Element", "Children", button.Children)
	if button.Type == "" {
		button.Type = thtml.ButtonTypeButton
	}
	button.Class, button.Dataset, button.Children = attr.Classes(button.Class, "cui-console-btn"), attr.Dataset("console.ConsoleBtn", button.Dataset, data), text(b.Label)
	return []thtml.Phrasing{button}
}

func (b ConsoleBtn[E]) Render(w io.Writer) error { return thtml.RenderAll(w, b.HTML()) }

// iconButton and skipLink write the button's classes, so they sit in the button's
// file, not in the part's that uses them.
func iconButton(icon thtml.SVG, ariaLabel string, button thtml.Button, c thtml.Class) thtml.Button {
	button.Class = []thtml.Class{"cui-console-btn", "cui-console-btn-icon", c}
	button.Dataset = thtml.Dataset{"variant": "plain"}
	button.Type = thtml.ButtonTypeButton
	button.ARIA.Label = ariaLabel
	button.Children = []thtml.Phrasing{icon}
	return button
}

func skipLink(label string) thtml.A {
	return thtml.A{Class: []thtml.Class{"cui-console-btn", "cui-console-skip"}, Dataset: thtml.Dataset{"variant": "filled"}, Href: "#main", Children: text(label)}
}
