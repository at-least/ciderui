// Package attr writes what a part adds to the caller's element: its classes before the page's, its data-* beside the
// page's.
package attr

import (
	"maps"

	"github.com/newlix/thtml"
)

// Classes is the kit's classes, then the page's: the part's block first, as every example writes it.
func Classes(page []thtml.Class, kit ...thtml.Class) []thtml.Class {
	return append(kit, page...)
}

// Data is the kit's data-* attributes, each a name then its value; a value of "" writes none.
func Data(pairs ...string) thtml.Dataset {
	var data thtml.Dataset
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			continue
		}
		if data == nil {
			data = thtml.Dataset{}
		}
		data[pairs[i]] = pairs[i+1]
	}
	return data
}

// Dataset is the page's data-* (a script's) and the kit's, panicking where the page wrote a name the kit writes: the
// kit's value would replace the page's in silence. kit holds every name the part writes, "" where it writes none.
func Dataset(owner string, page, kit thtml.Dataset) thtml.Dataset {
	merged := maps.Clone(page)
	for name, value := range kit {
		if _, set := page[name]; set {
			panic(owner + " writes data-" + name + " itself: leave it out of Dataset")
		}
		if value == "" {
			continue
		}
		if merged == nil {
			merged = thtml.Dataset{}
		}
		merged[name] = value
	}
	return merged
}
