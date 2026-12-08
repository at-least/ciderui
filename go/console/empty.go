package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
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
	Size  ConsoleEmptySize
	Title string
	// Body says what to do next.
	Body string
}

func (e ConsoleEmpty) Render(w io.Writer) error {
	need.Field("console.ConsoleEmpty", "a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)", e.Size.value)
	need.Field("console.ConsoleEmpty", "a Title", e.Title)
	return h.Div(h.Class("cui-console-empty"), h.Data("size", e.Size.value),
		g.If(e.Size == ConsoleEmptySizeLarge, lucide.Inbox.Class("cui-console-empty-icon")),
		h.P(h.Class("cui-console-empty-title"), g.Text(e.Title)),
		optionalText(h.P, "cui-console-empty-body", e.Body),
	).Render(w)
}
