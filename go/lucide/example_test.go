package lucide_test

import (
	"os"

	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

func Example() {
	saved := lucide.Heart
	saved.Class = []thtml.Class{"inline"}
	page := thtml.A{Href: "/saved", Children: []thtml.Phrasing{saved, thtml.Text(" Saved")}}
	if err := page.Render(os.Stdout); err != nil {
		panic(err)
	}
	// Output: <a href="/saved"><svg viewBox="0 0 24 24" width="1em" height="1em" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="inline" aria-hidden="true"><path d="M2 9.5a5.5 5.5 0 0 1 9.591-3.676.56.56 0 0 0 .818 0A5.49 5.49 0 0 1 22 9.5c0 2.29-1.5 4-3 5.5l-5.492 5.313a2 2 0 0 1-3 .019L5 15c-1.5-1.5-3-3.2-3-5.5"></path></svg> Saved</a>
}
