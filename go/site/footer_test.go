package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
)

func TestFooterRendersTheExample(t *testing.T) {
	example.Check(t, site.Footer{Copyright: "Example Inc.", Href: "/company/"}, "../../components/site/footer/examples/footer.html")
}

func TestFooterWithNoHrefWritesItsWordsAlone(t *testing.T) {
	got := example.Render(site.Footer{Copyright: "Example Inc.", Href: ""})
	if want := `<footer class="cui-footer"><div class="cui-footer-content"><div class="cui-footer-legal"><p class="cui-footer-copyright">Example Inc.</p></div></div></footer>`; got != want {
		t.Errorf("a Footer with no Href wrote\n%s\nwant\n%s", got, want)
	}
}

func TestFooterPanicsWithoutACopyright(t *testing.T) {
	if got, want := panicOf(site.Footer{Copyright: "", Href: "/company/"}), "site.Footer needs a Copyright"; got != want {
		t.Errorf("a Footer with no Copyright: Render panicked with %q, want %q", got, want)
	}
}
