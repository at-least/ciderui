package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type BtnVariant struct{ value string }

var (
	BtnVariantPrimary          = BtnVariant{value: ""}
	BtnVariantSecondary        = BtnVariant{"secondary"}
	BtnVariantSecondaryNeutral = BtnVariant{"secondary-neutral"}
)

type BtnSize struct{ value string }

var (
	BtnSizeMedium = BtnSize{value: ""}
	BtnSizeLarge  = BtnSize{"lg"}
)

// Btn is apple.com's pill on the page's own link or button, Element: its href, its type (a submit; a button of none
// is type="button"), disabled, ARIA, htmx and the page's classes are the page's, kept as written; the pill's classes go
// first, and its words and data-variant and data-size are the part's.
type Btn[E thtml.A | thtml.Button] struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Element E `thtml:"owns=Children"`
	Label   string
	// Icon: the page's node — Google's G, a spinner, [lucide.Check]. The
	// button sets it half an em before the Label, centred on it, 1em square;
	// nil for none.
	Icon      thtml.Phrasing
	Variant   BtnVariant
	Size      BtnSize
	FullWidth bool
}

func (b Btn[E]) HTML() []thtml.Phrasing {
	need.Field("site.Btn", "a Label", b.Label)
	class := []thtml.Class{"cui-btn"}
	if b.FullWidth {
		class = append(class, "cui-btn-full-width")
	}
	data := []string{"variant", b.Variant.value, "size", b.Size.value}
	content := []thtml.Phrasing{thtml.Text(b.Label)}
	if b.Icon != nil {
		content = append([]thtml.Phrasing{b.Icon}, content...)
	}
	if link, ok := any(b.Element).(thtml.A); ok {
		need.Unset("site.Btn", "Element", "Children", link.Children)
		link.Class, link.Dataset, link.Children = attr.Classes(link.Class, class...), attr.Dataset("site.Btn", link.Dataset, data...), content
		return []thtml.Phrasing{link}
	}
	button, _ := any(b.Element).(thtml.Button)
	need.Unset("site.Btn", "Element", "Children", button.Children)
	if button.Type == "" {
		button.Type = thtml.ButtonTypeButton
	}
	button.Class, button.Dataset, button.Children = attr.Classes(button.Class, class...), attr.Dataset("site.Btn", button.Dataset, data...), content
	return []thtml.Phrasing{button}
}

func (b Btn[E]) Render(w io.Writer) error { return thtml.RenderAll(w, b.HTML()) }
