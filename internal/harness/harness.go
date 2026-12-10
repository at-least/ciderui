// Package harness holds what the Go browser sweeps share (test/, zola/, reference's local probes): the repository,
// whether a test runs in the image, the pinned tools, and the properties a focus ring is read by. The parts' cases are
// their look tables (decision 102).
package harness

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/records"
)

// Outline is a focus ring's properties, read by the focus sweeps
var Outline = []string{"outline-style", "outline-color", "outline-width", "outline-offset"}

func NewTools() (*pinned.Cache, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("harness: %w", err)
	}
	return pinned.New(dir, os.Environ(), http.DefaultClient), nil
}

func Repo(tb testing.TB) kit.Repo {
	tb.Helper()
	repo, err := kit.FindRepo(".")
	must(tb, err)
	return repo
}

func InImage(tb testing.TB) bool {
	tb.Helper()
	inImage, err := records.InImage(os.Getenv(records.ContainerEnv))
	must(tb, err)
	return inImage
}

func Tools(tb testing.TB) *pinned.Cache {
	tb.Helper()
	tools, err := NewTools()
	must(tb, err)
	return tools
}

func must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}
