package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// ConsoleContentBack is the way back to the page a page is under, named by
// that page (iOS's back button), over the page's title.
type ConsoleContentBack struct {
	Href  thtml.URL
	Label string
}

func (b ConsoleContentBack) link() thtml.A {
	need.Field("console.ConsoleContent.Back", "an Href", b.Href)
	need.Field("console.ConsoleContent.Back", "a Label", b.Label)
	return thtml.A{Class: []thtml.Class{"cui-console-link", "cui-console-link-back"}, Href: b.Href, Children: []thtml.Phrasing{lucide.ChevronLeft, thtml.Text(b.Label)}}
}

// ConsoleContent's <main id="main" tabindex="-1"> spaces what it holds (rule 6): the sidebar's open
// button, the page's header, its title the page's <h1>, then Children, its [ConsoleSection]s.
type ConsoleContent struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Sidebar *ConsoleSidebar
	Back    *ConsoleContentBack
	Title   string
	// Detail: the line under the title, what the page is for.
	Detail   string
	Children []thtml.Flow
}

func (c ConsoleContent) HTML() []thtml.Flow {
	need.Field("console.ConsoleContent", "a Title", c.Title)
	var content, main []thtml.Flow
	if c.Sidebar != nil {
		content = c.Sidebar.HTML()
		main = append(main, sidebarOpenButton(c.Sidebar.OpenAriaLabel))
	}
	var heading []thtml.Flow
	if c.Back != nil {
		heading = append(heading, c.Back.link())
	}
	heading = append(heading, thtml.H1{Class: class(ConsoleTypeH2), Children: text(c.Title)})
	main = append(main, header(heading, c.Detail))
	content = append(content, thtml.Main{ID: "main", Tabindex: new(-1), Class: class("cui-console-content-main"), Children: append(main, c.Children...)})
	return []thtml.Flow{thtml.Div{Class: class("cui-console-content"), Children: content}}
}

func (c ConsoleContent) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }
