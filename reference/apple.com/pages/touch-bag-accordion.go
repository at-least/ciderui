package pages

import "github.com/at-least/ciderui/internal/pagespec"

func touchBagAccordion() pagespec.Page {
	return touched(bagAccordion(), []string{"accordion.open", "compact.icon-hover"}, []string{"hover"})
}
