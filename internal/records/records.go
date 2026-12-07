// Package records holds what a run that re-records and the scripts that start it both spell: the switch, the
// commands and the directory of changed pictures. It imports nothing of the repository, so a script reads it
// without linking a browser.
package records

import "fmt"

// UpdateEnv is the variable that asks a run to rewrite its records.
const UpdateEnv = "UPDATE_GOLDEN"

// with SafariEnv at 1 harness.Run drives Safari, on the Mac's host, in place of the image's Chromium
// (decision 66); scripts/safari sets it
const SafariEnv = "CIDERUI_SAFARI"

// with ChromeEnv at 1 scripts/docker builds the image with Google Chrome too (reference/chrome.Dockerfile),
// for a probe of a page Playwright's Chromium cannot play; the tests never run in it, and scripts/gate refuses it
const ChromeEnv = "CIDERUI_CHROME"

// a switch of the environment is off unset or empty and on at "1". Any other value is refused where it is
// read, with what the switch is for: read as off, UPDATE_GOLDEN=true verifies a case against the record it was
// told to rewrite, in silence
func Switch(name, value, use string) (bool, error) {
	switch value {
	case "":
		return false, nil
	case "1":
		return true, nil
	}
	return false, fmt.Errorf("%s=%s is refused: %s", name, value, use)
}

// ImageTest is the one spelling of the command that runs a package's browser tests in the image, a
// package named after it. -count=1: go test's cache knows nothing of the browser
const ImageTest = "go run ./scripts/docker go test -count=1 -tags browser"

// the commands that re-record a package, in the image's Chromium and in the round's Safari
// (scripts/safari), the package named after each
const (
	ChromiumRecord = UpdateEnv + "=1 " + ImageTest
	SafariRecord   = UpdateEnv + "=1 go run ./scripts/safari"
)

// ChangedPicturesDir, under the repository's root, is where test/pictures writes each picture unlike
// its record, by a run that fails for it and by one that records it; scripts/docker empties it before the
// container starts and copies it back after, so what it holds is the last run's
const ChangedPicturesDir = "test/pictures-changed"

// Recording reads UPDATE_GOLDEN's value; command is the one that re-records what the caller runs.
func Recording(value, command string) (bool, error) {
	return Switch(UpdateEnv, value, "a record is re-recorded by "+command)
}
