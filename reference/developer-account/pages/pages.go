// Package pages is the Apple Developer account's specs, by the name a command line
// takes.
package pages

import "github.com/at-least/ciderui/internal/signedinspec"

// Specs are the developer account's specs, each its results/<name>.go.
var Specs = map[string]signedinspec.Spec{"keys": keys, "overview": overview}
