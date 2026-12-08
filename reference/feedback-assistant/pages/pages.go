// Package pages is Feedback Assistant's specs, by the name a command line takes.
package pages

import "github.com/at-least/ciderui/internal/signedinspec"

var Specs = map[string]signedinspec.Spec{"item": item, "list": list}
