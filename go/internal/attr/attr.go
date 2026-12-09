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

// Data is the kit's data-* attributes, each a name then its value; a value of "" writes none, where a thtml.Dataset
// writes data-x="".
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

// Dataset is the page's data-* (a script's) and the kit's, given as [Data]'s pairs: every name the part writes, then
// its value, "" where it writes none. It panics where the page wrote one of those names, the first in pairs' order:
// the kit's value would replace the page's in silence.
func Dataset(owner string, page thtml.Dataset, pairs ...string) thtml.Dataset {
	for i := 0; i < len(pairs); i += 2 {
		if _, set := page[pairs[i]]; set {
			panic(owner + " writes data-" + pairs[i] + " itself: leave it out of Dataset")
		}
	}
	merged := maps.Clone(page)
	if merged == nil {
		return Data(pairs...)
	}
	maps.Copy(merged, Data(pairs...))
	return merged
}
