// Package harness holds what the Go browser tests left share (test/pictures, zola/, reference's local probes): the
// repository, whether a test runs in the image, and the pinned tools. The parts' cases are their look tables and the
// sweeps TypeScript's (decision 102).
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
