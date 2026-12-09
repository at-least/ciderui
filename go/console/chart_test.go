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

func TestChartPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleChart)
		want   string
	}{
		{"no AriaLabel", func(c *console.ConsoleChart) { c.AriaLabel = "" }, "console.ConsoleChart needs an AriaLabel"},
		{"a Scale with no Peak", func(c *console.ConsoleChart) { c.Scale = &console.ConsoleChartScale{Peak: "", Half: "3"} }, "console.ConsoleChart.Scale needs a Peak"},
		{"a Scale with no Half", func(c *console.ConsoleChart) { c.Scale = &console.ConsoleChartScale{Peak: "3", Half: ""} }, "console.ConsoleChart.Scale needs a Half"},
		{"an Axis with no Start", func(c *console.ConsoleChart) { c.Axis.Start = "" }, "console.ConsoleChart.Axis needs a Start"},
		{"an Axis with no End", func(c *console.ConsoleChart) { c.Axis.End = "" }, "console.ConsoleChart.Axis needs an End"},
		{"a Plot with Children", func(c *console.ConsoleChart) {
			c.Plot = builtApart(thtml.SVG{Children: []thtml.SVGChild{thtml.SVGRect{}}})
		}, "console.ConsoleChart writes its Plot's Children itself: leave Children out, and set what the part's own fields offer"},
		{"Bars[1] with no Title", func(c *console.ConsoleChart) { c.Bars[1].Title = "" }, "console.ConsoleChart.Bars[1] needs a Title"},
		{"Bars[1] with a Mark of Children", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Children: []thtml.SVGTitle{{Text: "x"}}})
		}, "console.ConsoleChart.Bars[1] writes its Mark's Children itself: leave Children out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of Fill", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", Fill: "red"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's Fill itself: leave Fill out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of FillOpacity", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", FillOpacity: "0.5"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's FillOpacity itself: leave FillOpacity out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of Stroke", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", Stroke: "red"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's Stroke itself: leave Stroke out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of StrokeWidth", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", StrokeWidth: "2"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's StrokeWidth itself: leave StrokeWidth out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of StrokeOpacity", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", StrokeOpacity: "0.5"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's StrokeOpacity itself: leave StrokeOpacity out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of Opacity", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", Opacity: "0.5"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's Opacity itself: leave Opacity out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of VectorEffect", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", VectorEffect: thtml.VectorEffectNone})
		}, "console.ConsoleChart.Bars[1] writes its Mark's VectorEffect itself: leave VectorEffect out, and set what the part's own fields offer"},
		{"Bars[1] with a Mark of Style", func(c *console.ConsoleChart) {
			c.Bars[1].Mark = builtApart(thtml.SVGRect{Height: "1", Style: "fill: red"})
		}, "console.ConsoleChart.Bars[1] writes its Mark's Style itself: leave Style out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := chart()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Chart with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
