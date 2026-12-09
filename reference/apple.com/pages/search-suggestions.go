package pages

import (
	"fmt"
	"slices"
	"strings"

	"github.com/at-least/ciderui/internal/pagespec"
)

type (
	svgSize       struct{ width, height int }
	suggestionRow struct{ href, term, rest string }
)

// Nothing is typed and no suggestion asked for: the search is marked as apple.com's script marks it with
// suggestions (globalnav-search-with-results, `set`'s classList: no event), and in the quick links' place is
// a copy of what its script writes then (its _createAMLSearchTemplate in globalheader.umd.js), its icons
// empty SVGs of apple.com's images' sizes (9 by 16 and 13 by 25). The copy is outside the results' current
// box, so none of the script's motion runs on it. Read only.
func searchSuggestions() pagespec.Page {
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	fly := "#globalnav-submenu-search"
	wide := []int{1600, 1200, 900, 834}
	phone := []int{833, 390}
	input := fly + " .globalnav-searchfield-input"
	sets := []pagespec.Set{pagespec.SetValue(input, "iph")}
	for _, b := range []string{fly + " .globalnav-searchfield-reset", fly + " .globalnav-searchfield-submit"} {
		sets = append(sets, pagespec.Attr(b, "tabindex", "0"), pagespec.NoAttr(b, "disabled"), pagespec.NoAttr(b, "aria-hidden"))
	}
	sets = append(sets,
		pagespec.AddClass("#globalnav .globalnav-search", "globalnav-search-with-results"),
		pagespec.Attr(fly+" .globalnav-searchresults-current", "hidden", ""),
	)
	images := func(regular, compact svgSize) string {
		return fmt.Sprintf(`<span class="globalnav-image-regular globalnav-link-image"><svg width="%d" height="%d" viewBox="0 0 %d %d"></svg></span><span class="globalnav-image-compact globalnav-link-image"><svg width="%d" height="%d" viewBox="0 0 %d %d"></svg></span>`, regular.width, regular.height, regular.width, regular.height, compact.width, compact.height, compact.width, compact.height)
	}
	row := func(r suggestionRow) string {
		return `<li class="globalnav-searchresults-list-item" role="listitem"><a class="globalnav-searchresults-list-link" href="` + r.href + `"><span class="globalnav-searchresults-list-icon">` + images(svgSize{width: 9, height: 16}, svgSize{width: 13, height: 25}) + `</span><span class="globalnav-searchresults-list-text"><span class="globalnav-searchresults-list-text-highlight">` + r.term + `</span>` + r.rest + `</span></a></li>`
	}
	section := func(title string, rows ...string) string {
		return `<div class="globalnav-searchresults-container"><h2 class="globalnav-searchresults-header">` + title + `</h2><ul class="globalnav-searchresults-list" role="list">` + strings.Join(rows, "") + `</ul></div>`
	}
	suggestions := `<div>` + section("Suggested Links", row(suggestionRow{href: "#iphone-18-pro", term: "iPh", rest: "one 18 Pro"}), row(suggestionRow{href: "#iphone-air", term: "iPh", rest: "one Air"})) + section("Suggested Searches", row(suggestionRow{href: "#search-iphone", term: "iph", rest: "one"}), row(suggestionRow{href: "#search-iphone-case", term: "iph", rest: "one case"})) + `</div>`
	into := fly + " .globalnav-searchresults"
	links := ".globalnav-searchresults-container:first-child"
	searches := ".globalnav-searchresults-container:last-child"
	page := search()
	page.Probes = append(pick(page.Probes, "nav", "nav.phone"), []pagespec.Probe{
		{Name: "search", Set: sets, Select: "#globalnav .globalnav-search", Props: []string{"display"}},
		{Name: "current", Select: fly + " .globalnav-searchresults-current", Props: []string{"display"}},
		{Name: "field", Select: fly + " .globalnav-searchfield", Props: slices.Concat(space, []string{"height"}), Box: true, Position: true},
		{Name: "results", Select: fly + " .globalnav-searchresults", Props: space, Box: true, Position: true},
		{Name: "links", Inject: suggestions, Into: into, Select: links, Props: space, Box: true, Position: true},
		{Name: "searches", Inject: suggestions, Into: into, Select: searches, Props: space, Box: true, Position: true},
		{Name: "links.header", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-header", Props: slices.Concat(typeProps, space, []string{"opacity"}), Box: true, Position: true},
		{Name: "searches.header", Inject: suggestions, Into: into, Select: searches + " .globalnav-searchresults-header", Props: slices.Concat(typeProps, space, []string{"opacity"}), Box: true, Position: true},
		{Name: "links.list", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list", Props: slices.Concat(space, []string{"list-style-type"}), Box: true, Position: true},
		{Name: "links.item", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-item:first-child", Props: slices.Concat(space, []string{"display", "opacity"}), Box: true, Position: true},
		{Name: "links.item2", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-item:last-child", Props: space, Box: true, Position: true},
		{Name: "searches.item", Inject: suggestions, Into: into, Select: searches + " .globalnav-searchresults-list-item:first-child", Props: space, Box: true, Position: true},
		{Name: "searches.item2", Inject: suggestions, Into: into, Select: searches + " .globalnav-searchresults-list-item:last-child", Props: space, Box: true, Position: true},
		{Name: "link", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-link", Props: slices.Concat(typeProps, space, []string{"display", "align-items", "text-decoration-line", "background-color", "border-top-left-radius"}, motionProps), Box: true, Position: true},
		{Name: "text", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-text", Props: typeProps, Box: true, Position: true},
		{Name: "highlight", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-text-highlight", Props: slices.Concat(typeProps, []string{"background-color", "display"}, motionProps), Box: true, Position: true},
		{Name: "links.icon", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-icon", Props: slices.Concat(space, []string{"display", "fill"}), Box: true, Position: true},
		{Name: "searches.icon", Inject: suggestions, Into: into, Select: searches + " .globalnav-searchresults-list-icon", Props: slices.Concat(space, []string{"display", "fill"}), Box: true, Position: true},
		{Name: "searches.image", Inject: suggestions, Into: into, Select: searches + " .globalnav-image-regular svg", Props: []string{"width", "height", "fill", "display"}, Box: true, Position: true, Widths: wide},
		{Name: "searches.image-compact", Inject: suggestions, Into: into, Select: searches + " .globalnav-image-compact svg", Props: []string{"width", "height", "fill", "display"}, Box: true, Position: true, Widths: phone},
		{Name: "link.states", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-link", Props: slices.Concat([]string{"color", "background-color"}, focusProps), States: []string{"hover", "focus-visible"}},
		{Name: "highlight.states", Inject: suggestions, Into: into, Select: links + " .globalnav-searchresults-list-text-highlight", StateOn: links + " .globalnav-searchresults-list-link", Props: []string{"color"}, States: []string{"hover", "focus-visible"}},
		{Name: "searches.icon-states", Inject: suggestions, Into: into, Select: searches + " .globalnav-searchresults-list-icon", StateOn: searches + " .globalnav-searchresults-list-link", Props: []string{"fill"}, States: []string{"hover", "focus-visible"}},
	}...)
	return page
}
