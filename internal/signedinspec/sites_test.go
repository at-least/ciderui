package signedinspec_test

import (
	"testing"

	"github.com/at-least/ciderui/internal/signedinspec"
	account "github.com/at-least/ciderui/reference/apple-account/pages"
	asc "github.com/at-least/ciderui/reference/asc/pages"
	developer "github.com/at-least/ciderui/reference/developer-account/pages"
	feedback "github.com/at-least/ciderui/reference/feedback-assistant/pages"
)

func TestEverySpecASiteHoldsReadsProbesOrTokens(t *testing.T) {
	sites := map[string]map[string]signedinspec.Spec{
		"apple-account":      account.Specs,
		"asc":                asc.Specs,
		"developer-account":  developer.Specs,
		"feedback-assistant": feedback.Specs,
	}
	for site, specs := range sites {
		if len(specs) == 0 {
			t.Errorf("%s holds no spec", site)
		}
		if err := signedinspec.Refused(specs); err != nil {
			t.Errorf("reference/%s/pages: %v", site, err)
		}
	}
}
