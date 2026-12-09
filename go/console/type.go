package console

import "github.com/newlix/thtml"

// The console's type ladder (console-page.css), each rung a class a page puts on its own text, written through the
// kit's constant, the analyzer refusing a cui- literal outside ciderui.
const (
	ConsoleTypeH1Plus     thtml.Class = "cui-console-h1-plus"
	ConsoleTypeH1PlusEmph thtml.Class = "cui-console-h1-plus-emph"
	ConsoleTypeH1         thtml.Class = "cui-console-h1"
	ConsoleTypeH1Emph     thtml.Class = "cui-console-h1-emph"
	ConsoleTypeH2         thtml.Class = "cui-console-h2"
	ConsoleTypeH3         thtml.Class = "cui-console-h3"
	ConsoleTypeH3Emph     thtml.Class = "cui-console-h3-emph"
	ConsoleTypeH4         thtml.Class = "cui-console-h4"
	ConsoleTypeH4Emph     thtml.Class = "cui-console-h4-emph"
	ConsoleTypeH5         thtml.Class = "cui-console-h5"
	ConsoleTypeH5Emph     thtml.Class = "cui-console-h5-emph"
	ConsoleTypeH6         thtml.Class = "cui-console-h6"
	ConsoleTypeH6Emph     thtml.Class = "cui-console-h6-emph"
	ConsoleTypeBody       thtml.Class = "cui-console-body"
	ConsoleTypeBodyEmph   thtml.Class = "cui-console-body-emph"
	ConsoleTypeSmall      thtml.Class = "cui-console-small"
	ConsoleTypeSmallEmph  thtml.Class = "cui-console-small-emph"
	ConsoleTypeXs         thtml.Class = "cui-console-xs"
	ConsoleTypeXsEmph     thtml.Class = "cui-console-xs-emph"
	ConsoleTypeMono       thtml.Class = "cui-console-mono"
)
