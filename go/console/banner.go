package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// one glyph per color, so a reader learns it once: SF Symbols'
// info.circle, checkmark.circle, exclamationmark.triangle and
// exclamationmark.circle in Lucide
var bannerIcons = map[ConsoleColor]thtml.SVG{
	ConsoleColorInfo:    lucide.Info,
	ConsoleColorSuccess: lucide.CircleCheck,
	ConsoleColorWarning: lucide.TriangleAlert,
	ConsoleColorError:   lucide.CircleAlert,
}

type ConsoleBanner struct {
	thtml.FlowPart `exhaustruct:"optional"`

	// Color: ConsoleColorError makes the banner role="alert", announced when it appears; the others are
	// role="status".
	Color   ConsoleColor
	Title   string
	Body    []thtml.Flow
	Actions []thtml.Phrasing
}

func (b ConsoleBanner) HTML() []thtml.Flow {
	if b.Color == ConsoleColorNeutral {
		panic("console.ConsoleBanner needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError")
	}
	if b.Title == "" && len(b.Body) == 0 && len(b.Actions) == 0 {
		return nil // a message the data left empty: no banner, which would say nothing
	}
	role := thtml.RoleStatus
	if b.Color == ConsoleColorError {
		role = thtml.RoleAlert
	}
	content := optionalP("cui-console-banner-title", b.Title)
	if len(b.Body) > 0 {
		content = append(content, thtml.Div{Class: class("cui-console-banner-body"), Children: b.Body})
	}
	if len(b.Actions) > 0 {
		content = append(content, thtml.P{Class: class("cui-console-banner-actions"), Children: b.Actions})
	}
	return []thtml.Flow{thtml.Div{Class: class("cui-console-banner"), Dataset: attr.Data("color", b.Color.value), Role: role, Children: []thtml.Flow{
		glyph.Class(bannerIcons[b.Color], "cui-console-banner-icon"),
		thtml.Div{Children: content},
	}}}
}

func (b ConsoleBanner) Render(w io.Writer) error { return thtml.RenderAll(w, b.HTML()) }
