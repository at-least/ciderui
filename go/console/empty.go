package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

type ConsoleEmptySize struct{ value string }

var (
	// ConsoleEmptySizeSmall is for a card: small, on its own gray inset.
	ConsoleEmptySizeSmall = ConsoleEmptySize{"sm"}
	// ConsoleEmptySizeLarge is for a whole page: large, on the page's ground.
	ConsoleEmptySizeLarge = ConsoleEmptySize{"lg"}
)

// ConsoleEmpty is a list's or a table's; an empty chart is its [ConsoleChart.Empty].
type ConsoleEmpty struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Size  ConsoleEmptySize
	Title string
	// Detail says what to do next.
	Detail string
}

func (e ConsoleEmpty) HTML() []thtml.Flow {
	need.Field("console.ConsoleEmpty", "a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)", e.Size.value)
	need.Field("console.ConsoleEmpty", "a Title", e.Title)
	var content []thtml.Flow
	if e.Size == ConsoleEmptySizeLarge {
		content = append(content, glyph.Class(lucide.Inbox, "cui-console-empty-icon"))
	}
	content = append(content, thtml.P{Class: class("cui-console-empty-title"), Children: text(e.Title)})
	content = append(content, optionalP("cui-console-empty-detail", e.Detail)...)
	return []thtml.Flow{thtml.Div{Class: class("cui-console-empty"), Dataset: thtml.Dataset{"size": e.Size.value}, Children: content}}
}

func (e ConsoleEmpty) Render(w io.Writer) error { return thtml.RenderAll(w, e.HTML()) }
