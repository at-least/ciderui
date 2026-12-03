package pages

import "github.com/at-least/ciderui/internal/pagespec"

func touchRicmodal() pagespec.Page {
	return touched(ricmodal(), []string{"modal", "close.icon-states"}, []string{"hover"})
}
