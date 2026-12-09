//go:build browser

package prose

import (
	"slices"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
)

const prose = ".cui-prose"

var flow = []string{"margin-top", "margin-bottom"}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "prose",
			HTML:   h.ReadExample("prose"),
			Widths: h.With1600,
			Checks: []h.Check{
				{Target: prose + " > p + p", Props: slices.Concat(h.Size, []string{"color"}, flow), Apple: &h.Apple{Page: apple.SupportProse, Probe: "p"}},
				{Target: prose + " > h2", Props: slices.Concat(h.Size, []string{"color"}, flow), Apple: &h.Apple{Page: apple.SupportProse, Probe: "h2"}},
				{Target: prose + " > h2 + p", Props: flow, Apple: &h.Apple{Page: apple.SupportProse, Probe: "h2.next"}},
				{Target: prose + " > h3", Props: slices.Concat(h.Size, []string{"color"}, flow), Apple: &h.Apple{Page: apple.SupportProse, Probe: "h3"}},
				{Target: prose + " > ul", Props: slices.Concat(flow, []string{"padding-left", "margin-left", "list-style-type", "list-style-position"}), Apple: &h.Apple{Page: apple.SupportProse, Probe: "ul"}},
				{Target: prose + " > ol", Props: slices.Concat(flow, []string{"padding-left", "margin-left", "list-style-type", "list-style-position"}), Apple: &h.Apple{Page: apple.SupportProse, Probe: "ol"}},
				{Target: prose + " > ul > li", Props: slices.Concat(h.Size, flow, []string{"padding-left"}), Apple: &h.Apple{Page: apple.SupportProse, Probe: "li"}},
				{Target: prose + " > ul > li + li", Props: flow, Apple: &h.Apple{Page: apple.SupportProse, Probe: "li.next"}},
				{Target: prose + " > ol + h3", Props: []string{"margin-top"}, Apple: &h.Apple{Page: apple.SupportProse, Probe: "h3"}},
				{Target: prose + " > ul + p", Props: flow, Apple: &h.Apple{Page: apple.SupportProse, Probe: "list.next"}},
				{Target: prose + " b", Props: h.Size, Apple: &h.Apple{Page: apple.SupportProse, Probe: "b"}},
				{Target: prose + " a", Props: slices.Concat(h.Size, []string{"color", "text-decoration-line"}), Apple: &h.Apple{Page: apple.SupportProse, Probe: "link"}},
				{Target: prose + " > p:first-child", Props: []string{"margin-top"}, Golden: "the first block flush with the container: the space above the text is the page's"},
				{Target: prose + " > table", Props: []string{"margin-top", "overflow-x", "border-collapse"}, Golden: "a table 14px under the text before it, as Apple Support's wrapper (support:table.wrapper); it scrolls itself, markdown writing no wrapper"},
				{Target: prose + " th", Props: slices.Concat(h.Size, []string{"padding-top", "padding-left", "text-align", "vertical-align", "border-bottom-width", "border-bottom-style"}), Apple: &h.Apple{Page: apple.Support, Probe: "table.head"}},
				{Target: prose + " td", Props: slices.Concat(h.Size, []string{"padding-top", "padding-left", "text-align", "vertical-align", "border-bottom-width", "border-bottom-style"}), Apple: &h.Apple{Page: apple.Support, Probe: "table.cell"}},
				{Target: prose + " td", Props: []string{"border-bottom-color"}, Golden: "the kit's divider, one rule color: Apple Support's #ddd is a gray of its own"},
			},
		},
		{
			Name:   "prose code, quote and notes",
			HTML:   h.ReadExample("code"),
			Widths: h.With1600,
			Checks: []h.Check{
				{Target: prose + " p code", Props: h.Size, Apple: &h.Apple{Page: apple.Docc, Probe: "code"}},
				{Target: prose + " p code", Props: []string{"background-color", "padding-left"}, Apple: &h.Apple{Page: apple.Docc, Probe: "code"}},
				{Target: prose + " > pre", Props: []string{"margin-top", "border-top-left-radius", "background-color"}, Apple: &h.Apple{Page: apple.Docc, Probe: "listing"}},
				{Target: prose + " > pre", Props: []string{"padding-top", "padding-right", "padding-bottom", "padding-left"}, Apple: &h.Apple{Page: apple.Docc, Probe: "listing.pre"}},
				{Target: prose + " > pre code", Props: h.Size, Apple: &h.Apple{Page: apple.Docc, Probe: "listing.code"}},
				{Target: prose + " > pre", Props: []string{"overflow-x", "tab-size"}, Golden: "a long line scrolls inside the box, tabs four wide: DocC's listing (docc:listing.scroller)"},
				{Target: prose + " > blockquote", Props: []string{"margin-top", "border-top-left-radius", "background-color", "padding-top", "padding-left"}, Apple: &h.Apple{Page: apple.Docc, Probe: "note"}},
				{Target: prose + " > blockquote", Props: []string{"border-top-width"}, Golden: "no edge: DocC's note edges its box in #696969, a gray of its own; the alternate ground alone sets it apart"},
				{Target: prose + " > blockquote > p + p", Props: []string{"margin-top"}, Golden: "a quote's paragraphs 14px apart, as the text's"},
				{Target: prose + " > hr", Props: []string{"margin-top", "border-top-width", "border-top-style", "border-top-color"}, Golden: "a rule in the kit's divider, 27.2px under the text as a listing is: no Apple article measured draws one"},
				{Target: prose + " > .footnotes li", Props: slices.Concat(h.Size, []string{"color"}), Apple: &h.Apple{Page: apple.NewsroomArticle, Probe: "footnotes.li"}},
				{Target: prose + " > .footnotes ol", Props: []string{"padding-left", "margin-left", "list-style-type"}, Apple: &h.Apple{Page: apple.NewsroomArticle, Probe: "footnotes.ol"}},
				{Target: prose + " > p + .footnotes", Props: []string{"margin-top"}, Apple: &h.Apple{Page: apple.NewsroomArticle, Probe: "footnotes"}},
				{Target: prose + " > .footnotes li + li", Props: []string{"margin-top"}, Apple: &h.Apple{Page: apple.NewsroomArticle, Probe: "footnotes.li"}},
			},
		},
		{
			Name:   "prose with a part",
			HTML:   `<div class="cui-prose"><p>Ready?</p><p><a class="cui-btn" href="#">Buy</a></p></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-prose .cui-btn", Props: []string{"color", "text-decoration-line"}, Golden: "a button in the text keeps its own white and no underline: the text's link rule leaves a part's link alone"},
			},
		},
		{
			Name:   "prose picture",
			HTML:   `<div class="cui-prose" style="width: 300px"><p>Step one.</p><img src="data:image/svg+xml,%3Csvg xmlns=%22http://www.w3.org/2000/svg%22 width=%22640%22 height=%22320%22/%3E" alt=""><p>Step two.</p></div>`,
			Widths: []int{1200, 390},
			Checks: []h.Check{
				{Target: ".cui-prose > img", Props: []string{"margin-top", "margin-bottom", "display"}, Apple: &h.Apple{Page: apple.SupportProse, Probe: "img"}},
				{Target: ".cui-prose > img", Props: []string{"box-width", "box-height"}, Golden: "a picture no wider than the text, its height kept: Apple Support's are 320px screenshots (min(100%, 320px)), a consumer's any size"},
			},
		},
		{
			Name:   "prose headings",
			HTML:   `<div class="cui-prose"><p>Intro.</p><h1>Heading</h1><p>Body.</p><h4>Subhead</h4></div>`,
			Widths: h.With1600,
			Checks: []h.Check{
				{Target: prose + " > h1", Props: slices.Concat(h.Size, []string{"color"}, flow), Apple: &h.Apple{Page: apple.SupportProse, Probe: "h2"}},
				{Target: prose + " > h4", Props: h.Size, Apple: &h.Apple{Page: apple.SupportProse, Probe: "b"}},
				{Target: prose + " > h4", Props: flow, Apple: &h.Apple{Page: apple.SupportProse, Probe: "h3", At: map[int]int{1600: 900, 1200: 900}}},
			},
		},
		{
			Name:   "prose zh-hant",
			HTML:   `<div class="cui-prose" lang="zh-Hant"><h2>標題</h2><h3>小標</h3></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: prose + " > h2", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-headline-reduced"}},
				{Target: prose + " > h3", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-headline", At: map[int]int{1200: 390}}},
			},
		},
		{
			Name:   "prose zh-hant tablet",
			HTML:   `<div class="cui-prose" lang="zh-Hant"><h2>標題</h2><h3>小標</h3></div>`,
			Widths: []int{900},
			Checks: []h.Check{
				{Target: prose + " > h2", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-headline", At: map[int]int{900: 390}}},
				{Target: prose + " > h3", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-eyebrow-elevated"}},
			},
		},
		{
			Name:   "prose zh-hant phone",
			HTML:   `<div class="cui-prose" lang="zh-Hant"><h2>標題</h2><h3>小標</h3></div>`,
			Widths: []int{390},
			Checks: []h.Check{
				{Target: prose + " > h2", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-headline-reduced"}},
				{Target: prose + " > h3", Props: []string{"font-size", "line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.StoreTw, Probe: "type.t-eyebrow-super"}},
			},
		},
		{
			Name:   "prose long word",
			HTML:   `<div style="width: 200px"><div class="cui-prose"><p>https://totality-of-life.com/very/long/unspaced/article/path/that/would/overflow/a/phone</p></div></div>`,
			Widths: []int{390},
			Checks: []h.Check{
				{Target: prose + " > p", Props: []string{"overflow-wrap", "box-width"}, Golden: "a word or URL with no space breaks at the column's edge, as cui-console-prose"},
			},
		},
		{
			Name:         "prose forced colors",
			HTML:         h.ReadExample("code"),
			ForcedColors: true,
			Widths:       []int{1200},
			Checks: []h.Check{
				{Target: prose + " > pre", Props: []string{"outline-style", "outline-width", "outline-offset"}, Golden: "in forced colors, which strip its alternate ground, an outline holds the listing's box"},
				{Target: prose + " > blockquote", Props: []string{"outline-style", "outline-width", "outline-offset"}, Golden: "in forced colors, which strip its alternate ground, an outline holds the quote's box"},
			},
		},
	})
}
