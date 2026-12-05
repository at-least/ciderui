package ciderui

import (
	"io/fs"
	"slices"
	"testing"
)

// @invariant: the stylesheets by name and the parts' are all checkMarkup reads, and nothing else embedded is one
func TestCSSFilesHoldsTheStylesheetsAlone(t *testing.T) {
	t.Parallel()

	root, err := fs.Glob(kit, "*.css")
	if err != nil {
		t.Fatal(err)
	}
	parts, err := fs.Glob(kit, "components/*/*/*.css")
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Concat(root, parts)
	slices.Sort(want)
	if got := cssFiles(); !slices.Equal(got, want) {
		t.Errorf("cssFiles() = %q, want the kit's stylesheets %q", got, want)
	}
}
