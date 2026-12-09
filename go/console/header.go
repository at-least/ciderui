package console

import "github.com/newlix/thtml"

func header(heading []thtml.Flow, detail string) thtml.Header {
	return thtml.Header{Class: class("cui-console-header"), Children: append(heading, optionalP("cui-console-header-detail", detail)...)}
}
