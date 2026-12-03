// Package pages is Feedback Assistant's specs, by the name a command line takes.
package pages

import "github.com/at-least/ciderui/internal/signedinspec"

// Specs are Feedback Assistant's specs, each its results/<name>.go.
var Specs = map[string]signedinspec.Spec{"item": item, "list": list}
