package site

import (
	"io"
	"strconv"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// a page has one global nav, so its menu's id is the kit's
const globalNavMenuID thtml.ID = "cui-globalnav-menu"

func globalNavPostID(i int) thtml.ID {
	return thtml.ID("cui-globalnav-post-" + strconv.Itoa(i+1))
}

type GlobalNavLink struct {
	Label string
	Href  thtml.URL
	// Post submits a POST to the Href (sign out: a change a GET link must not make).
	Post bool
}

type GlobalNav struct {
	thtml.FlowPart `exhaustruct:"optional"`

	// Wordmark: the site's name, drawn in the kit's type; the home link's
	// text and so its accessible name.
	Wordmark  string
	Home      thtml.URL
	Links     []GlobalNavLink
	AriaLabel string
	// SkipLabel: the words of the skip link written right before the nav, the
	// first stop the keyboard reaches; it lands on the page's own
	// <main id="main" tabindex="-1">.
	SkipLabel      string
	OpenAriaLabel  string
	CloseAriaLabel string
}

func (n GlobalNav) HTML() []thtml.Flow {
	need.Field("site.GlobalNav", "a Home", n.Home)
	need.Field("site.GlobalNav", "a Wordmark", n.Wordmark)
	need.Some("site.GlobalNav", "Links", n.Links)
	need.Field("site.GlobalNav", "an AriaLabel", n.AriaLabel)
	need.Field("site.GlobalNav", "a SkipLabel", n.SkipLabel)
	need.Field("site.GlobalNav", "an OpenAriaLabel", n.OpenAriaLabel)
	need.Field("site.GlobalNav", "a CloseAriaLabel", n.CloseAriaLabel)
	items := []thtml.Li{
		{Children: []thtml.Flow{thtml.A{Class: []thtml.Class{"cui-globalnav-wordmark"}, Href: n.Home, Children: []thtml.Phrasing{thtml.Text(n.Wordmark)}}}},
		{Children: []thtml.Flow{thtml.Button{Class: []thtml.Class{"cui-globalnav-close"}, Popovertarget: globalNavMenuID, Popovertargetaction: thtml.PopovertargetactionHide, ARIA: thtml.ARIA{Label: n.CloseAriaLabel}, Autofocus: true, Children: []thtml.Phrasing{glyph.Menu}}}},
	}
	var postForms []thtml.Flow
	for i, link := range n.Links {
		path := need.At("site.GlobalNav.Links", i)
		need.Field(path, "a Label", link.Label)
		need.Field(path, "an Href", link.Href)
		if !link.Post {
			items = append(items, thtml.Li{Children: []thtml.Flow{thtml.A{Class: []thtml.Class{"cui-globalnav-link"}, Href: link.Href, Children: []thtml.Phrasing{thtml.Text(link.Label)}}}})
			continue
		}
		formID := globalNavPostID(i)
		// not the <li> wrapping a <form>: the rows are li:has(> .cui-globalnav-link),
		// and a form between drew the item full size in a closed phone bar
		items = append(items, thtml.Li{Children: []thtml.Flow{thtml.Button{Class: []thtml.Class{"cui-globalnav-link"}, Type: thtml.ButtonTypeSubmit, Form: formID, Children: []thtml.Phrasing{thtml.Text(link.Label)}}}})
		postForms = append(postForms, thtml.Form{ID: formID, Action: link.Href, Method: thtml.MethodPost, Hidden: thtml.HiddenHidden})
	}
	content := append([]thtml.Flow{
		thtml.Ul{Class: []thtml.Class{"cui-globalnav-list"}, ID: globalNavMenuID, Popover: thtml.PopoverAuto, Children: items},
		thtml.Button{Class: []thtml.Class{"cui-globalnav-open"}, Popovertarget: globalNavMenuID, ARIA: thtml.ARIA{Label: n.OpenAriaLabel}, Children: []thtml.Phrasing{glyph.Menu}},
	}, postForms...)
	skip := Btn[thtml.A]{Element: thtml.A{Href: "#main", Class: []thtml.Class{"cui-skip"}}, Label: n.SkipLabel, Icon: nil, Variant: BtnVariantPrimary, Size: BtnSizeMedium, FullWidth: false}
	return []thtml.Flow{
		skip,
		thtml.Nav{Class: []thtml.Class{"cui-globalnav"}, ARIA: thtml.ARIA{Label: n.AriaLabel}, Children: []thtml.Flow{
			thtml.Div{Class: []thtml.Class{"cui-globalnav-content"}, Children: content},
		}},
	}
}

func (n GlobalNav) Render(w io.Writer) error { return thtml.RenderAll(w, n.HTML()) }
