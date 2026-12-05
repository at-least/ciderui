package console

import (
	"slices"
	"strconv"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func optionalText(el func(...g.Node) g.Node, class, text string) g.Node {
	if text == "" {
		return nil
	}
	return el(h.Class(class), g.Text(text))
}

func pageLink(class, href string, current bool, content g.Node) g.Node {
	return h.A(h.Class(class), h.Href(href), g.If(current, h.Aria("current", "page")), content)
}

type distinct struct {
	owner     string
	items     string
	eachNeeds string
	values    []string
}

func (d *distinct) add(value string) {
	if slices.Contains(d.values, value) {
		panic(d.owner + " has two " + d.items + " " + strconv.Quote(value) + ": each needs " + d.eachNeeds + " of its own")
	}
	d.values = append(d.values, value)
}

type oneOf struct {
	matchField string
	values     []string
}

func (o oneOf) needOneOf(field, value string) {
	if !slices.Contains(o.values, value) {
		panic(field + " " + strconv.Quote(value) + " matches no " + o.matchField)
	}
}

func (o oneOf) needCurrent(field, value string) {
	if value != "" {
		o.needOneOf(field, value)
	}
}
