package site_test

import (
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func optionGroup() site.OptionGroup {
	return site.OptionGroup{
		Input: thtml.Input{Name: "model"},
		Value: "pro",
		Options: []site.Option{
			{Value: "pro", Title: "Cider Phone 3", Detail: "6.3-inch display"},
			{Value: "max", Title: "Cider Phone 3 Max", Detail: ""},
		},
	}
}

func TestOptionGroupRendersTheExamples(t *testing.T) {
	unchecked := site.OptionGroup{Input: thtml.Input{Name: "storage"}, Value: "", Options: []site.Option{{Value: "256", Title: "256GB", Detail: ""}}}
	example.Check(t, unchecked, "../../components/site/option/examples/option.html")
	checked := optionGroup()
	checked.Options = checked.Options[:1]
	example.Check(t, checked, "../../components/site/option/examples/checked.html")
}
