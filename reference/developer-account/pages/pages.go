// Package pages is the Apple Developer account's specs, by the name a command line
// takes.
package pages

import "github.com/at-least/ciderui/internal/signedinspec"

var Specs = map[string]signedinspec.Spec{"keys": keys, "overview": overview}
