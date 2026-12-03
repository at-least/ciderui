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

type unique struct {
	owner      string
	items      string
	eachNeeds  string
	matchField string
	values     []string
}

func (u *unique) add(value string) {
	if slices.Contains(u.values, value) {
		panic(u.owner + " has two " + u.items + " " + strconv.Quote(value) + ": each needs " + u.eachNeeds + " of its own")
	}
	u.values = append(u.values, value)
}

func (u *unique) needOneOf(field, value string) {
	if !slices.Contains(u.values, value) {
		panic(field + " " + strconv.Quote(value) + " matches no " + u.matchField)
	}
}

func (u *unique) needCurrent(field, value string) {
	if value != "" {
		u.needOneOf(field, value)
	}
}
