package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseSVGKeepsThePaintAndViewBoxOfTheSvgAndItsMarkupWithoutSpace(t *testing.T) {
	raw := []byte(`
<svg
  class="lucide lucide-check"
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
>
  <path d="M20 6 9 17l-5-5" />
  <circle cx="12" cy="12" r="10"   />
</svg>
`)
	got, err := parseSVG("check", raw)
	if err != nil {
		t.Fatalf("parseSVG(check) error = %v, want nil", err)
	}
	wantAttrs := []attribute{
		{key: "viewBox", value: "0 0 24 24"},
		{key: "fill", value: "none"},
		{key: "stroke", value: "currentColor"},
		{key: "stroke-width", value: "2"},
	}
	if !slices.Equal(got.attributes, wantAttrs) {
		t.Errorf("parseSVG(check) attributes = %v, want %v", got.attributes, wantAttrs)
	}
	wantRoot := `viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"`
	if got.root != wantRoot {
		t.Errorf("parseSVG(check) root = %q, want %q", got.root, wantRoot)
	}
	wantInner := `<path d="M20 6 9 17l-5-5"/><circle cx="12" cy="12" r="10"/>`
	if got.inner != wantInner {
		t.Errorf("parseSVG(check) inner = %q, want %q", got.inner, wantInner)
	}
}

func TestParseSVGRefusesAFileWithNoSvgNamingIt(t *testing.T) {
	if _, err := parseSVG("broken", []byte(`<div>not an svg</div>`)); err == nil || err.Error() != "icons/broken.svg holds no <svg>" {
		t.Errorf("parseSVG(broken, a div) error = %v, want icons/broken.svg holds no <svg>", err)
	}
}

func sameIcons(a, b []icon) bool {
	return slices.EqualFunc(a, b, func(x, y icon) bool {
		return x.name == y.name && slices.EqualFunc(x.elements, y.elements, func(e, f element) bool {
			return e.tag == f.tag && slices.Equal(e.attributes, f.attributes)
		})
	})
}

func sameSVG(a, b svg) bool {
	return a.root == b.root && a.inner == b.inner && slices.Equal(a.attributes, b.attributes)
}

// what one package directory holds: its version, the icons in icon-nodes.json's order and each icon's file
func writeLucidePackage(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "icons"), 0o755); err != nil {
		t.Fatalf("Mkdir(icons): %v", err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", name, err)
		}
	}
	return dir
}

func TestLoadPackageReadsTheVersionTheIconsInOrderAndEachIconsFile(t *testing.T) {
	dir := writeLucidePackage(t, map[string]string{
		"package.json":    `{"name": "lucide-static", "version": "1.2.3"}`,
		"icon-nodes.json": `{"x":[["path",{"d":"M18 6 6 18"}],["path",{"d":"m6 6 12 12"}]],"check":[["path",{"d":"M20 6 9 17l-5-5"}]]}`,
		"icons/x.svg":     `<svg viewBox="0 0 24 24" fill="none"><path d="M18 6 6 18" /><path d="m6 6 12 12" /></svg>`,
		"icons/check.svg": `<svg viewBox="0 0 24 24" fill="none"><path d="M20 6 9 17l-5-5" /></svg>`,
	})
	got, err := loadPackage(dir)
	if err != nil {
		t.Fatalf("loadPackage() error = %v, want nil", err)
	}
	attributes := []attribute{{key: "viewBox", value: "0 0 24 24"}, {key: "fill", value: "none"}}
	want := lucidePackage{
		version: "1.2.3",
		icons: []icon{
			{name: "x", elements: []element{
				{tag: "path", attributes: []attribute{{key: "d", value: "M18 6 6 18"}}},
				{tag: "path", attributes: []attribute{{key: "d", value: "m6 6 12 12"}}},
			}},
			{name: "check", elements: []element{{tag: "path", attributes: []attribute{{key: "d", value: "M20 6 9 17l-5-5"}}}}},
		},
		svgs: map[string]svg{
			"x":     {attributes: attributes, root: `viewBox="0 0 24 24" fill="none"`, inner: `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`},
			"check": {attributes: attributes, root: `viewBox="0 0 24 24" fill="none"`, inner: `<path d="M20 6 9 17l-5-5"/>`},
		},
	}
	if got.version != want.version || !sameIcons(got.icons, want.icons) || !maps.EqualFunc(got.svgs, want.svgs, sameSVG) {
		t.Errorf("loadPackage() = %+v, want %+v", got, want)
	}
}

func TestLoadPackageFailsOnAnIconWhoseFileIsNotThere(t *testing.T) {
	dir := writeLucidePackage(t, map[string]string{
		"package.json":    `{"version": "1.2.3"}`,
		"icon-nodes.json": `{"check":[["path",{"d":"M20 6 9 17l-5-5"}]]}`,
	})
	if _, err := loadPackage(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("loadPackage(no icons/check.svg) error = %v, want one that is fs.ErrNotExist", err)
	}
}

func TestLoadPackageFailsNamingTheFileThatCannotBeRead(t *testing.T) {
	cases := []struct {
		name      string
		iconNodes string
		checkSVG  string
		wantErr   string
	}{
		{name: "icon-nodes.json is a list", iconNodes: `["check"]`, checkSVG: `<svg viewBox="0 0 24 24"></svg>`, wantErr: "icon-nodes.json: [ where { belongs"},
		{name: "an icon's file holds no svg", iconNodes: `{"check":[["path",{"d":"M0 0"}]]}`, checkSVG: `<div></div>`, wantErr: "icons/check.svg holds no <svg>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeLucidePackage(t, map[string]string{
				"package.json":    `{"version": "1.2.3"}`,
				"icon-nodes.json": tc.iconNodes,
				"icons/check.svg": tc.checkSVG,
			})
			if _, err := loadPackage(dir); err == nil || err.Error() != tc.wantErr {
				t.Errorf("loadPackage(%s) error = %v, want %q", tc.name, err, tc.wantErr)
			}
		})
	}
}

func TestLoadPackageFailsOnAPackageJSONThatIsNoJSON(t *testing.T) {
	dir := writeLucidePackage(t, map[string]string{
		"package.json":    `version 1.2.3`,
		"icon-nodes.json": `{"check":[["path",{"d":"M0 0"}]]}`,
		"icons/check.svg": `<svg viewBox="0 0 24 24"><path d="M0 0" /></svg>`,
	})
	var syntax *json.SyntaxError
	if got, err := loadPackage(dir); !errors.As(err, &syntax) {
		t.Errorf("loadPackage(package.json of no JSON) = (%+v, %v), want a JSON syntax error", got, err)
	}
}

func TestRenderSourceWritesAVariablePerIconUnderItsGoNameInTheIconsOrder(t *testing.T) {
	checkSVG, err := parseSVG("check", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M20 6 9 17l-5-5" /></svg>`))
	if err != nil {
		t.Fatalf("parseSVG(check) failed: %v", err)
	}
	bagSVG, err := parseSVG("shopping-bag", []byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M6 2 3 6" /><circle cx="9" cy="9" r="1" /></svg>`))
	if err != nil {
		t.Fatalf("parseSVG(shopping-bag) failed: %v", err)
	}
	pkg := lucidePackage{
		version: "1.2.3",
		icons: []icon{
			{
				name: "check",
				elements: []element{
					{tag: "path", attributes: []attribute{{key: "d", value: "M20 6 9 17l-5-5"}}},
				},
			},
			{
				name: "shopping-bag",
				elements: []element{
					{tag: "path", attributes: []attribute{{key: "d", value: "M6 2 3 6"}}},
					{tag: "circle", attributes: []attribute{{key: "cx", value: "9"}, {key: "cy", value: "9"}, {key: "r", value: "1"}}},
				},
			},
		},
		svgs: map[string]svg{
			"check":        checkSVG,
			"shopping-bag": bagSVG,
		},
	}

	got, err := renderSource(pkg, "1.2.3")
	if err != nil {
		t.Fatalf("renderSource(check and shopping-bag) error = %v, want nil", err)
	}
	want := `// Code generated by scripts/build-lucide from lucide-static 1.2.3; DO NOT EDIT.

// Package lucide is every Lucide icon (https://lucide.dev/icons/; under its
// license, the repository's LICENSE-Lucide), by its name in Go's capitals:
// shopping-bag is [ShoppingBag]. Each takes the text's color and size (1em);
// a utility on it sizes it otherwise. In a line of text a page adds inline:
// Tailwind's preflight makes an <svg> a block.
package lucide

import "github.com/at-least/ciderui/go/internal/glyph"

// Icon is the type of a field or parameter that holds an icon; its zero value is none.
type Icon = glyph.Icon

func icon(inner string) Icon {
	return glyph.Lucide("0 0 24 24", ` + "`fill=\"none\" stroke=\"currentColor\"`" + `, inner)
}

// Check is [check](https://lucide.dev/icons/check).
var Check = icon(` + "`<path d=\"M20 6 9 17l-5-5\"/>`" + `)

// ShoppingBag is [shopping-bag](https://lucide.dev/icons/shopping-bag).
var ShoppingBag = icon(` + "`<path d=\"M6 2 3 6\"/><circle cx=\"9\" cy=\"9\" r=\"1\"/>`" + `)
`
	if string(got) != want {
		t.Errorf("renderSource(check and shopping-bag) =\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderSourceRefusesAPackageItCannotWriteAsGo(t *testing.T) {
	baseAttrs := []attribute{
		{key: "viewBox", value: "0 0 24 24"},
		{key: "fill", value: "none"},
		{key: "stroke", value: "currentColor"},
	}
	baseRoot := `viewBox="0 0 24 24" fill="none" stroke="currentColor"`
	basePath := `<path d="M0 0"/>`
	baseElems := []element{
		{tag: "path", attributes: []attribute{{key: "d", value: "M0 0"}}},
	}

	tests := []struct {
		name        string
		pkg         lucidePackage
		wantVersion string
		wantErr     string
	}{
		{
			name: "version mismatch",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "check", elements: baseElems}},
				svgs:    map[string]svg{"check": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "2.0.0",
			wantErr:     "the package holds lucide-static 1.0.0, pinned 2.0.0",
		},
		{
			name: "no icons",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   nil,
				svgs:    map[string]svg{},
			},
			wantVersion: "1.0.0",
			wantErr:     "no icons",
		},
		{
			name: "missing viewBox",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "check", elements: baseElems}},
				svgs: map[string]svg{
					"check": {
						attributes: []attribute{{key: "fill", value: "none"}},
						root:       `fill="none"`,
						inner:      basePath,
					},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     "check: its <svg> carries no viewBox",
		},
		{
			name: "paint or viewBox mismatch across icons",
			pkg: lucidePackage{
				version: "1.0.0",
				icons: []icon{
					{name: "check", elements: baseElems},
					{name: "alert", elements: baseElems},
				},
				svgs: map[string]svg{
					"check": {attributes: baseAttrs, root: baseRoot, inner: basePath},
					"alert": {
						attributes: []attribute{{key: "viewBox", value: "0 0 16 16"}},
						root:       `viewBox="0 0 16 16"`,
						inner:      basePath,
					},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     `alert: its <svg> carries viewBox="0 0 16 16", check's ` + baseRoot,
		},
		{
			name: "markup parity mismatch",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "check", elements: baseElems}},
				svgs: map[string]svg{
					"check": {attributes: baseAttrs, root: baseRoot, inner: `<path d="M1 1"/>`},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     "check: icon-nodes.json's elements are not icons/check.svg's:\n<path d=\"M0 0\"/>\n<path d=\"M1 1\"/>",
		},
		{
			name: "the first icon has no file",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "check", elements: baseElems}},
				svgs:    map[string]svg{},
			},
			wantVersion: "1.0.0",
			wantErr:     "icons/check.svg missing",
		},
		{
			name: "a later icon has no file",
			pkg: lucidePackage{
				version: "1.0.0",
				icons: []icon{
					{name: "check", elements: baseElems},
					{name: "alert", elements: baseElems},
				},
				svgs: map[string]svg{"check": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "1.0.0",
			wantErr:     "icons/alert.svg missing",
		},
		{
			name: "a name in capitals",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "Check", elements: baseElems}},
				svgs:    map[string]svg{"Check": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "1.0.0",
			wantErr:     "Check: not a Lucide name a Go identifier can carry",
		},
		{
			name: "a name with an empty part",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "shopping--bag", elements: baseElems}},
				svgs:    map[string]svg{"shopping--bag": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "1.0.0",
			wantErr:     "shopping--bag: not a Lucide name a Go identifier can carry",
		},
		{
			name: "a name that starts with 0",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "0a", elements: baseElems}},
				svgs:    map[string]svg{"0a": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "1.0.0",
			wantErr:     "0a: not a Lucide name a Go identifier can carry",
		},
		{
			name: "a name that starts with 9",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "9a", elements: baseElems}},
				svgs:    map[string]svg{"9a": {attributes: baseAttrs, root: baseRoot, inner: basePath}},
			},
			wantVersion: "1.0.0",
			wantErr:     "9a: not a Lucide name a Go identifier can carry",
		},
		{
			name: "invalid identifier leading digit",
			pkg: lucidePackage{
				version: "1.0.0",
				icons:   []icon{{name: "2fa", elements: baseElems}},
				svgs: map[string]svg{
					"2fa": {attributes: baseAttrs, root: baseRoot, inner: basePath},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     "2fa: not a Lucide name a Go identifier can carry",
		},
		{
			name: "backtick in markup",
			pkg: lucidePackage{
				version: "1.0.0",
				icons: []icon{
					{
						name:     "tick",
						elements: []element{{tag: "path", attributes: []attribute{{key: "d", value: "`"}}}},
					},
				},
				svgs: map[string]svg{
					"tick": {attributes: baseAttrs, root: baseRoot, inner: "<path d=\"`\"/>"},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     "tick: its markup would end the raw string",
		},
		{
			name: "go identifier collision",
			pkg: lucidePackage{
				version: "1.0.0",
				icons: []icon{
					{name: "a-1", elements: baseElems},
					{name: "a1", elements: baseElems},
				},
				svgs: map[string]svg{
					"a-1": {attributes: baseAttrs, root: baseRoot, inner: basePath},
					"a1":  {attributes: baseAttrs, root: baseRoot, inner: basePath},
				},
			},
			wantVersion: "1.0.0",
			wantErr:     "a1 and a-1 are both A1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderSource(tc.pkg, tc.wantVersion)
			if got != nil || err == nil || err.Error() != tc.wantErr {
				t.Errorf("renderSource(%s) = (%q, %v), want (nil, %q)", tc.name, got, err, tc.wantErr)
			}
		})
	}
}

func TestIconNodesKeepsTheFilesOrderOfIconsElementsAndAttributes(t *testing.T) {
	raw := `{"z-icon":[["path",{"z":"1","a":"2"}],["circle",{"r":"3"}]],"a-icon":[["rect",{}]]}`
	got, err := iconNodes([]byte(raw))
	want := []icon{
		{name: "z-icon", elements: []element{
			{tag: "path", attributes: []attribute{{key: "z", value: "1"}, {key: "a", value: "2"}}},
			{tag: "circle", attributes: []attribute{{key: "r", value: "3"}}},
		}},
		{name: "a-icon", elements: []element{{tag: "rect", attributes: nil}}},
	}
	if err != nil || !sameIcons(got, want) {
		t.Errorf("iconNodes(%s) = (%+v, %v), want (%+v, nil)", raw, got, err, want)
	}
}

func TestIconNodesRefusesAFileWhoseTableDoesNotClose(t *testing.T) {
	for _, raw := range []string{`{"check":[["path",{"d":"M0 0"}]]`, `{"check":[["path",{"d":"M0 0"}]]]`} {
		if _, err := iconNodes([]byte(raw)); err == nil {
			t.Errorf("iconNodes(%s) error = nil, want an error", raw)
		}
	}
}

func TestIconNodesRefusesAnAttributeWhoseValueIsNoString(t *testing.T) {
	raw := `{"check":[["circle",{"r":10}]]}`
	if _, err := iconNodes([]byte(raw)); err == nil || err.Error() != "10 where a string belongs" {
		t.Errorf("iconNodes(%s) error = %v, want 10 where a string belongs", raw, err)
	}
}

func TestIconNodesRefusesAFileOfNoIcons(t *testing.T) {
	if got, err := iconNodes([]byte(`{}`)); err == nil || err.Error() != "no icons" || got != nil {
		t.Errorf("iconNodes({}) = (%v, %v), want (nil, no icons)", got, err)
	}
}

func TestIconNodesRefusesAFileThatIsNoTable(t *testing.T) {
	if _, err := iconNodes([]byte(`["check"]`)); err == nil || err.Error() != "[ where { belongs" {
		t.Errorf("iconNodes([check]) error = %v, want [ where { belongs", err)
	}
}
