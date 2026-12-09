package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type ConsoleChartScale struct {
	Peak string
	Half string
}

type ConsoleChartAxis struct {
	Start string
	End   string
}

// ConsoleChartBar is one bar: its Title the tooltip naming its value, its Mark the page's own <rect>, whose geometry
// (x, y, width, height, rx) is the page's and whose class and paint are the chart's: the fill, stroke and opacity
// console-chart.css draws, which an attribute or an inline style would override.
type ConsoleChartBar struct {
	Title string
	Mark  thtml.SVGRect `thtml:"owns=Children,Fill,FillOpacity,Stroke,StrokeWidth,StrokeOpacity,Opacity,VectorEffect,Style"`
}

// ConsoleChart is the frame around the page's plot: the page gives the plot's box and its bars, the chart draws them.
type ConsoleChart struct {
	thtml.FlowPart `exhaustruct:"optional"`

	// AriaLabel: what the chart shows, in words ("Events: 96, peak 24 in one
	// day"): the scale and the axis are hidden from assistive technology.
	AriaLabel string
	Scale     *ConsoleChartScale
	// Empty: the note centered on a plot with no data; "" for a plot with data.
	Empty string
	Axis  ConsoleChartAxis
	// Plot: the page's <svg> the bars are drawn in, its viewBox, height and preserveAspectRatio the page's.
	Plot thtml.SVG `thtml:"owns=Children"`
	Bars []ConsoleChartBar
}

func (c ConsoleChart) HTML() []thtml.Flow {
	need.Field("console.ConsoleChart", "an AriaLabel", c.AriaLabel)
	need.Field("console.ConsoleChart.Axis", "a Start", c.Axis.Start)
	need.Field("console.ConsoleChart.Axis", "an End", c.Axis.End)
	need.Unset("console.ConsoleChart", "Plot", "Children", c.Plot.Children)
	hidden := thtml.ARIA{Hidden: thtml.True}
	var plot []thtml.Flow
	if c.Scale != nil {
		need.Field("console.ConsoleChart.Scale", "a Peak", c.Scale.Peak)
		need.Field("console.ConsoleChart.Scale", "a Half", c.Scale.Half)
		plot = append(plot,
			thtml.SVG{Class: class("cui-console-chart-grid"), ARIA: hidden, Children: []thtml.SVGChild{gridLine("0"), gridLine("50%")}},
			thtml.Span{Class: class("cui-console-chart-scale"), ARIA: hidden, Children: text(c.Scale.Peak)},
			thtml.Span{Class: class("cui-console-chart-scale"), Dataset: thtml.Dataset{"at": "half"}, ARIA: hidden, Children: text(c.Scale.Half)},
		)
	}
	plot = append(plot, optionalP("cui-console-chart-empty", c.Empty)...)
	svg := c.Plot
	svg.Class = attr.Classes(svg.Class, "cui-console-chart-svg")
	for i, bar := range c.Bars {
		path := need.At("console.ConsoleChart.Bars", i)
		need.Field(path, "a Title", bar.Title)
		need.Unset(path, "Mark", "Children", bar.Mark.Children)
		need.Unset(path, "Mark", "Fill", bar.Mark.Fill)
		need.Unset(path, "Mark", "FillOpacity", bar.Mark.FillOpacity)
		need.Unset(path, "Mark", "Stroke", bar.Mark.Stroke)
		need.Unset(path, "Mark", "StrokeWidth", bar.Mark.StrokeWidth)
		need.Unset(path, "Mark", "StrokeOpacity", bar.Mark.StrokeOpacity)
		need.Unset(path, "Mark", "Opacity", bar.Mark.Opacity)
		need.Unset(path, "Mark", "VectorEffect", bar.Mark.VectorEffect)
		need.Unset(path, "Mark", "Style", bar.Mark.Style)
		mark := bar.Mark
		mark.Class = attr.Classes(mark.Class, "cui-console-chart-mark")
		svg.Children = append(svg.Children, thtml.SVGG{Class: class("cui-console-chart-bar"), Children: []thtml.SVGChild{thtml.SVGTitle{Text: bar.Title}, mark}})
	}
	return []thtml.Flow{thtml.Figure{Class: class("cui-console-chart"), ARIA: thtml.ARIA{Label: c.AriaLabel}, Children: []thtml.FigureChild{
		thtml.Div{Class: class("cui-console-chart-plot"), Children: append(plot, svg)},
		thtml.Div{Class: class("cui-console-chart-axis"), ARIA: hidden, Children: []thtml.Flow{thtml.Span{Children: text(c.Axis.Start)}, thtml.Span{Children: text(c.Axis.End)}}},
	}}}
}

func (c ConsoleChart) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }

func gridLine(y string) thtml.SVGLine {
	return thtml.SVGLine{X1: "0", X2: "100%", Y1: y, Y2: y}
}
