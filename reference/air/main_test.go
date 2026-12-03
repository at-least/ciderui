package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackageDir(t *testing.T) {
	root := t.TempDir()
	refDir := filepath.Join(root, "reference")
	schemeDir := filepath.Join(refDir, "scheme")
	if err := os.MkdirAll(schemeDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(reference/scheme): %v", err)
	}
	modFile := filepath.Join(root, "go.mod")
	if err := os.WriteFile(modFile, []byte("module github.com/at-least/ciderui\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(go.mod): %v", err)
	}

	validCases := []struct {
		name string
		cwd  string
		pkg  string
		want string
	}{
		{
			name: "relativePathFromRoot",
			cwd:  root,
			pkg:  "./reference/scheme",
			want: schemeDir,
		},
		{
			name: "relativePathTrailingSlash",
			cwd:  root,
			pkg:  "./reference/scheme/",
			want: schemeDir,
		},
		{
			name: "relativePathFromSubdirectory",
			cwd:  refDir,
			pkg:  "./scheme",
			want: schemeDir,
		},
		{
			name: "dotFromPackageDirectory",
			cwd:  schemeDir,
			pkg:  ".",
			want: schemeDir,
		},
		{
			name: "moduleImportPath",
			cwd:  refDir,
			pkg:  "github.com/at-least/ciderui/reference/scheme",
			want: schemeDir,
		},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := packageDir(root, tc.cwd, tc.pkg)
			if err != nil {
				t.Fatalf("packageDir(%q, %q, %q) unexpected error: %v", root, tc.cwd, tc.pkg, err)
			}
			if got != tc.want {
				t.Errorf("packageDir(%q, %q, %q) = %q, want %q", root, tc.cwd, tc.pkg, got, tc.want)
			}
		})
	}

	invalidCases := []struct {
		name string
		cwd  string
		pkg  string
	}{
		{name: "empty", cwd: root, pkg: ""},
		{name: "rootRelative", cwd: root, pkg: "."},
		{name: "parentToRoot", cwd: refDir, pkg: ".."},
		{name: "rootModule", cwd: root, pkg: "github.com/at-least/ciderui"},
		{name: "nonCanonicalModule", cwd: root, pkg: "github.com/at-least/ciderui/reference/../reference/scheme"},
		{name: "trailingSlashModule", cwd: root, pkg: "github.com/at-least/ciderui/reference/scheme/"},
		{name: "escapeRelative", cwd: root, pkg: "./../outside"},
		{name: "escapeModule", cwd: root, pkg: "github.com/at-least/ciderui/../outside"},
		{name: "wildcardPattern", cwd: root, pkg: "./reference/..."},
		{name: "otherModule", cwd: root, pkg: "github.com/other/repo/pkg"},
		{name: "stdlibName", cwd: root, pkg: "fmt"},
		{name: "bareWithoutDotSlash", cwd: root, pkg: "reference/scheme"},
		{name: "missingDirectory", cwd: root, pkg: "./reference/missing"},
		{name: "regularFile", cwd: root, pkg: "./go.mod"},
		{name: "absolutePath", cwd: root, pkg: schemeDir},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := packageDir(root, tc.cwd, tc.pkg); err == nil {
				t.Errorf("packageDir(%q, %q, %q) = (%q, nil), want error", root, tc.cwd, tc.pkg, got)
			}
		})
	}
}
