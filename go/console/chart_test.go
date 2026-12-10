package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func plot() thtml.SVG {
	return thtml.SVG{ViewBox: "0 0 600 140", Height: "140", PreserveAspectRatio: "none"}
}

func bar(title, x, y, height string) console.ConsoleChartBar {
	return console.ConsoleChartBar{Title: title, Mark: thtml.SVGRect{X: x, Y: y, Width: "80", Height: height}}
}

func TestChartRendersTheExamples(t *testing.T) {
	chart := div("cui-console-page max-w-xl",
		console.ConsoleChart{
			AriaLabel: "Events: 46, peak 24 in one day", Scale: &console.ConsoleChartScale{Peak: "peak 24 · Oct 27", Half: "12"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Oct 22", End: "Oct 28"},
			Plot: plot(),
			Bars: []console.ConsoleChartBar{bar("Oct 22: 8", "3", "95", "45"), bar("Oct 24: 14", "89", "61", "79"), bar("Oct 27: 24", "175", "4", "136")},
		},
	)
	example.Check(t, chart, "../../components/console/console-chart/examples/chart.html")

	empty := div("cui-console-page max-w-xl",
		console.ConsoleChart{
			AriaLabel: "Events: 0", Scale: nil, Empty: "No unhandled errors in this window", Axis: console.ConsoleChartAxis{Start: "Oct 22", End: "Oct 28"},
			Plot: plot(), Bars: nil,
		},
	)
	example.Check(t, empty, "../../components/console/console-chart/examples/empty.html")
}

func chart() console.ConsoleChart {
	return console.ConsoleChart{AriaLabel: "Events: 3", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Oct 22", End: "Oct 28"}, Plot: plot(), Bars: []console.ConsoleChartBar{bar("Oct 22: 3", "0", "0", "10"), bar("Oct 23: 0", "90", "10", "0")}}
}
