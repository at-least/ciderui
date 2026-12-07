package signedin

import (
	"testing"

	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/internal/refgen"
	"github.com/at-least/ciderui/internal/signedinspec"
	account "github.com/at-least/ciderui/reference/apple-account/pages"
	accountResults "github.com/at-least/ciderui/reference/apple-account/results"
	asc "github.com/at-least/ciderui/reference/asc/pages"
	ascResults "github.com/at-least/ciderui/reference/asc/results"
	developer "github.com/at-least/ciderui/reference/developer-account/pages"
	developerResults "github.com/at-least/ciderui/reference/developer-account/results"
	feedback "github.com/at-least/ciderui/reference/feedback-assistant/pages"
	feedbackResults "github.com/at-least/ciderui/reference/feedback-assistant/results"
)

// every record a site holds carries the digest of its spec's argument as this package writes it: a
// change in how the argument is written shows here, where --check would fail on every record
func TestEveryRecordsProbesDigestIsOfItsSpecAsWritten(t *testing.T) {
	sites := map[string]struct {
		specs   map[string]signedinspec.Spec
		records map[string]reference.SignedInPage
	}{
		"apple-account":      {account.Specs, accountResults.Pages},
		"asc":                {asc.Specs, ascResults.Pages},
		"developer-account":  {developer.Specs, developerResults.Pages},
		"feedback-assistant": {feedback.Specs, feedbackResults.Pages},
	}
	for site, held := range sites {
		if len(held.records) == 0 {
			t.Errorf("reference/%s/results holds no record", site)
		}
		for name, record := range held.records {
			spec, ok := held.specs[name]
			if !ok {
				t.Errorf("reference/%s/results holds %s, which pages/ has no spec for", site, name)
				continue
			}
			given, heldDigest := stringify(digest(canonical(specGiven(spec)))), stringify(refgen.SignedInJSON(record).Get("probesDigest"))
			if given != heldDigest {
				t.Errorf("%s/%s: the digest of the spec's argument as written = %s, want the record's %s", site, name, given, heldDigest)
			}
		}
	}
}
