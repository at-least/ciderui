// Package pages is App Store Connect's specs, by the name a command line takes.
package pages

import "github.com/at-least/ciderui/internal/signedinspec"

var Specs = map[string]signedinspec.Spec{
	"analytics":         analytics,
	"analytics-page":    analyticsPage,
	"apps":              apps,
	"button":            button,
	"controlrow":        controlrow,
	"crashes":           crashes,
	"head":              head,
	"hover-button":      hoverButton,
	"hover-date":        hoverDate,
	"hover-link":        hoverLink,
	"hover-menu":        hoverMenu,
	"hover-row":         hoverRow,
	"media":             media,
	"testflight":        testflight,
	"testflight-narrow": testflightNarrow,
	"tokens":            tokens,
	"version":           version,
}
