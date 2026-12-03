package pages

import "github.com/at-least/ciderui/internal/pagespec"

func touchIphone() pagespec.Page {
	return touched(iphone(), []string{"link.more-copy", "link.inline", "paddle", "gallery.dot"}, []string{"hover"})
}
