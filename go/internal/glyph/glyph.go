// Package glyph holds the kit's own icons, inline so a strict Content-Security-Policy, which blocks data: URLs, draws
// them.
package glyph

import "github.com/newlix/thtml"

// Class is icon with the kit's class before the page's.
func Class(icon thtml.SVG, class thtml.Class) thtml.SVG {
	icon.Class = append([]thtml.Class{class}, icon.Class...)
	return icon
}

// None reports whether icon is a field left out: an svg with nothing to draw.
func None(icon thtml.SVG) bool {
	return len(icon.Children) == 0
}

func stroke(d, width string) thtml.SVGPath {
	return thtml.SVGPath{D: d, Fill: "none", Stroke: "currentColor", StrokeWidth: width, StrokeLinecap: thtml.StrokeLinecapRound}
}

var Menu = thtml.SVG{ViewBox: "0 0 18 18", Width: "18", Height: "18", ARIA: thtml.ARIA{Hidden: thtml.True}, Children: []thtml.SVGChild{
	stroke("M2 5H16", "1.2"), stroke("M2 12H16", "1.2"),
}}

var Disclosure = thtml.SVG{ViewBox: "0 0 17 8.85", Width: "17", Height: "17", ARIA: thtml.ARIA{Hidden: thtml.True}, Children: []thtml.SVGChild{
	thtml.SVGPath{D: "M15 1.13 8.5 7.72 2 1.13", Fill: "none", Stroke: "currentColor", StrokeWidth: "2.25", StrokeLinecap: thtml.StrokeLinecapRound, StrokeLinejoin: thtml.StrokeLinejoinRound},
}}

var Alert = thtml.SVG{ViewBox: "0 0 1171 995", Width: "1.171em", Height: "0.995em", ARIA: thtml.ARIA{Hidden: thtml.True}, Children: []thtml.SVGChild{
	thtml.SVGCircle{Cx: "585", Cy: "497.5", R: "456.25", Fill: "none", Stroke: "currentColor", StrokeWidth: "82.5"},
	thtml.SVGPath{D: "M584 280V550", Fill: "none", Stroke: "currentColor", StrokeWidth: "70", StrokeLinecap: thtml.StrokeLinecapRound},
	thtml.SVGCircle{Cx: "585", Cy: "692.5", R: "50", Fill: "currentColor"},
}}
