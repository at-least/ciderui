package console

import (
	"slices"
	"strconv"

	"github.com/newlix/thtml"
)

func text(s string) []thtml.Phrasing { return []thtml.Phrasing{thtml.Text(s)} }

func class(c thtml.Class) []thtml.Class { return []thtml.Class{c} }

// optionalP and optionalSpan are a line of words in its class, or none where it has no words.
func optionalP(c thtml.Class, words string) []thtml.Flow {
	if words == "" {
		return nil
	}
	return []thtml.Flow{thtml.P{Class: class(c), Children: text(words)}}
}

func optionalSpan(c thtml.Class, words string) []thtml.Phrasing {
	if words == "" {
		return nil
	}
	return []thtml.Phrasing{thtml.Span{Class: class(c), Children: text(words)}}
}

func pageLink(c thtml.Class, href thtml.URL, current bool, content []thtml.Phrasing) thtml.A {
	link := thtml.A{Class: class(c), Href: href, Children: content}
	if current {
		link.ARIA.Current = thtml.AriaCurrentPage
	}
	return link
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

func (o oneOf) needCurrent(field, value string) {
	if value != "" && !slices.Contains(o.values, value) {
		panic(field + " " + strconv.Quote(value) + " matches no " + o.matchField)
	}
}
