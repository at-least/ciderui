package pages

import "github.com/at-least/ciderui/internal/pagespec"

func touchOverlay() pagespec.Page {
	return touched(overlay(), []string{"overlay", "close.circle-hover"}, []string{"hover"})
}
