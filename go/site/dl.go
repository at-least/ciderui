package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// Dl is apple.com's list of terms and their values (an order's details), on the page's own <dl>, Element, whose
// classes (its width) are the page's.
type Dl struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element thtml.Dl `thtml:"owns=Children"`
	Items   []DlItem
}

type DlItem struct {
	Term    string
	Details []thtml.Flow
}

func (d Dl) HTML() []thtml.Flow {
	need.Some("site.Dl", "Items", d.Items)
	need.Unset("site.Dl", "Element", "Children", d.Element.Children)
	dl := d.Element
	dl.Class = attr.Classes(dl.Class, "cui-dl")
	for i, item := range d.Items {
		need.Field(need.At("site.Dl.Items", i), "a Term", item.Term)
		dl.Children = append(dl.Children, thtml.DlDiv{Children: []thtml.DlDivChild{
			thtml.Dt{Children: []thtml.Flow{thtml.Text(item.Term)}},
			thtml.Dd{Children: item.Details},
		}})
	}
	return []thtml.Flow{dl}
}

func (d Dl) Render(w io.Writer) error { return thtml.RenderAll(w, d.HTML()) }
