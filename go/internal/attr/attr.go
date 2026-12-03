package attr

import g "maragu.dev/gomponents"

func Class(block, page string) g.Node {
	if page == "" {
		return g.Attr("class", block)
	}
	return g.Attr("class", block+" "+page)
}

func Optional(name, value string) g.Node {
	if value == "" {
		return nil
	}
	return g.Attr(name, value)
}
