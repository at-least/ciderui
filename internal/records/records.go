// Package records imports nothing of the repository, so a script reads it without linking a browser.
package records

import "fmt"

const UpdateEnv = "UPDATE_GOLDEN"

// with SafariEnv at 1 harness.Run drives Safari on the Mac's host in place of the image's Chromium (decision 66)
const SafariEnv = "CIDERUI_SAFARI"

// with ChromeEnv at 1 scripts/docker builds the image with Google Chrome too (reference/chrome.Dockerfile), for a
// probe of a page Playwright's Chromium cannot play
const ChromeEnv = "CIDERUI_CHROME"

// test/Dockerfile's image sets ContainerEnv to 1: the browser tests run there alone
const ContainerEnv = "CIDERUI_CONTAINER"

// any value but empty and "1" is refused: read as off, UPDATE_GOLDEN=true verifies a case against the record it was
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

// -count=1: go test's cache knows nothing of the browser
const ImageTest = "go run ./scripts/docker go test -count=1 -tags browser"

const (
	ChromiumRecord = UpdateEnv + "=1 " + ImageTest
	SafariRecord   = UpdateEnv + "=1 go run ./scripts/safari"
)

const ChangedPicturesDir = "test/pictures-changed"

func Recording(value, command string) (bool, error) {
	return Switch(UpdateEnv, value, "a record is re-recorded by "+command)
}

func InImage(value string) (bool, error) {
	return Switch(ContainerEnv, value, "test/Dockerfile's image sets it to 1")
}
