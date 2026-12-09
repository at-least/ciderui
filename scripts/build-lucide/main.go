package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
)

const usage = "usage: go run ./scripts/build-lucide [--check]"

func main() {
	args := os.Args[1:]
	if len(args) > 1 || (len(args) == 1 && args[0] != "--check") {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	repo, err := kit.FindRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tools := pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	lucide := filepath.Join(repo.Root, "go/lucide/lucide.go")
	if len(args) == 1 {
		err = check(tools, lucide)
	} else {
		err = write(tools, lucide)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(tools *pinned.Cache) ([]byte, error) {
	pkgDir, err := tools.FetchLucide()
	if err != nil {
		return nil, err
	}
	pkg, err := loadPackage(pkgDir)
	if err != nil {
		return nil, fmt.Errorf("build-lucide: %w", err)
	}
	src, err := renderSource(pkg, pinned.LucideVersion)
	if err != nil {
		return nil, fmt.Errorf("build-lucide: %w", err)
	}
	return src, nil
}

func write(tools *pinned.Cache, lucide string) error {
	src, err := generate(tools)
	if err != nil {
		return err
	}
	return os.WriteFile(lucide, src, 0o644)
}

func check(tools *pinned.Cache, lucide string) error {
	want, err := generate(tools)
	if err != nil {
		return err
	}
	have, err := os.ReadFile(lucide)
	if err != nil {
		return err
	}
	if !bytes.Equal(have, want) {
		return fmt.Errorf("go/lucide/lucide.go is stale: go run ./scripts/build-lucide")
	}
	return nil
}

type attribute struct{ key, value string }

type element struct {
	tag        string
	attributes []attribute
}

type icon struct {
	name     string
	elements []element
}

type lucidePackage struct {
	version string
	icons   []icon
	svgs    map[string]svg
}

var (
	svgFile      = regexp.MustCompile(`(?s)<svg([^>]*)>(.*)</svg>`)
	svgAttribute = regexp.MustCompile(`([a-zA-Z:-]+)="([^"]*)"`)
	selfClosing  = regexp.MustCompile(`\s*/>`)
	between      = regexp.MustCompile(`>\s+<`)
	lucideName   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type svg struct {
	attributes []attribute
	root       string
	inner      string
}

func parseSVG(name string, raw []byte) (svg, error) {
	match := svgFile.FindSubmatch(raw)
	if len(match) == 0 {
		return svg{}, fmt.Errorf("icons/%s.svg holds no <svg>", name)
	}
	var parsed svg
	var root []string
	for _, attr := range svgAttribute.FindAllStringSubmatch(string(match[1]), -1) {
		switch attr[1] {
		case "class", "xmlns", "width", "height":
			continue
		}
		parsed.attributes = append(parsed.attributes, attribute{key: attr[1], value: attr[2]})
		root = append(root, attr[1]+`="`+attr[2]+`"`)
	}
	parsed.root = strings.Join(root, " ")
	parsed.inner = strings.TrimSpace(between.ReplaceAllString(selfClosing.ReplaceAllString(string(match[2]), "/>"), "><"))
	return parsed, nil
}

func goName(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "-") {
		out.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return out.String()
}

func loadPackage(pkgDir string) (lucidePackage, error) {
	var meta struct {
		Version string `json:"version"`
	}
	raw, err := os.ReadFile(filepath.Join(pkgDir, "package.json"))
	if err != nil {
		return lucidePackage{}, err
	}
	if err = json.Unmarshal(raw, &meta); err != nil {
		return lucidePackage{}, err
	}
	raw, err = os.ReadFile(filepath.Join(pkgDir, "icon-nodes.json"))
	if err != nil {
		return lucidePackage{}, err
	}
	icons, err := iconNodes(raw)
	if err != nil {
		return lucidePackage{}, fmt.Errorf("icon-nodes.json: %w", err)
	}
	svgs := make(map[string]svg, len(icons))
	for _, item := range icons {
		rawSVG, err := os.ReadFile(filepath.Join(pkgDir, "icons", item.name+".svg"))
		if err != nil {
			return lucidePackage{}, err
		}
		parsed, err := parseSVG(item.name, rawSVG)
		if err != nil {
			return lucidePackage{}, err
		}
		svgs[item.name] = parsed
	}
	return lucidePackage{
		version: meta.Version,
		icons:   icons,
		svgs:    svgs,
	}, nil
}

func renderSource(pkg lucidePackage, wantVersion string) ([]byte, error) {
	if pkg.version != wantVersion {
		return nil, fmt.Errorf("the package holds lucide-static %s, pinned %s", pkg.version, wantVersion)
	}
	if len(pkg.icons) == 0 {
		return nil, fmt.Errorf("no icons")
	}
	first, ok := pkg.svgs[pkg.icons[0].name]
	if !ok {
		return nil, fmt.Errorf("icons/%s.svg missing", pkg.icons[0].name)
	}
	var viewBox string
	var paint []string
	for _, attr := range first.attributes {
		if attr.key == "viewBox" {
			viewBox = attr.value
		} else {
			paint = append(paint, attr.key+`="`+attr.value+`"`)
		}
	}
	if viewBox == "" {
		return nil, fmt.Errorf("%s: its <svg> carries no viewBox", pkg.icons[0].name)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, `// Code generated by scripts/build-lucide from lucide-static %s; DO NOT EDIT.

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
	return glyph.Lucide("%s", `+"`%s`"+`, inner)
}
`, pkg.version, viewBox, strings.Join(paint, " "))
	seen := make(map[string]string, len(pkg.icons))
	for _, item := range pkg.icons {
		if !lucideName.MatchString(item.name) || item.name[0] >= '0' && item.name[0] <= '9' {
			return nil, fmt.Errorf("%s: not a Lucide name a Go identifier can carry", item.name)
		}
		var inner strings.Builder
		for _, elem := range item.elements {
			inner.WriteString("<" + elem.tag)
			for _, attr := range elem.attributes {
				inner.WriteString(" " + attr.key + `="` + attr.value + `"`)
			}
			inner.WriteString("/>")
		}
		own, ok := pkg.svgs[item.name]
		if !ok {
			return nil, fmt.Errorf("icons/%s.svg missing", item.name)
		}
		if own.root != first.root {
			return nil, fmt.Errorf("%s: its <svg> carries %s, %s's %s", item.name, own.root, pkg.icons[0].name, first.root)
		}
		if own.inner != inner.String() {
			return nil, fmt.Errorf("%s: icon-nodes.json's elements are not icons/%s.svg's:\n%s\n%s", item.name, item.name, inner.String(), own.inner)
		}
		if strings.Contains(inner.String(), "`") {
			return nil, fmt.Errorf("%s: its markup would end the raw string", item.name)
		}
		constant := goName(item.name)
		if other, ok := seen[constant]; ok {
			return nil, fmt.Errorf("%s and %s are both %s", item.name, other, constant)
		}
		seen[constant] = item.name
		fmt.Fprintf(&out, "\n// %s is [%s](https://lucide.dev/icons/%s).\nvar %s = icon(`%s`)\n", constant, item.name, item.name, constant, inner.String())
	}
	return out.Bytes(), nil
}

// iconNodes reads icon-nodes.json in file order because a Go map would sort both icons and attributes.
func iconNodes(raw []byte) ([]icon, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := delim(decoder, '{'); err != nil {
		return nil, err
	}
	var icons []icon
	for decoder.More() {
		name, err := readString(decoder)
		if err != nil {
			return nil, err
		}
		item := icon{name: name, elements: nil}
		if err := delim(decoder, '['); err != nil {
			return nil, err
		}
		for decoder.More() {
			if err := delim(decoder, '['); err != nil {
				return nil, err
			}
			tag, err := readString(decoder)
			if err != nil {
				return nil, err
			}
			elem := element{tag: tag, attributes: nil}
			if err := delim(decoder, '{'); err != nil {
				return nil, err
			}
			for decoder.More() {
				key, err := readString(decoder)
				if err != nil {
					return nil, err
				}
				val, err := readString(decoder)
				if err != nil {
					return nil, err
				}
				elem.attributes = append(elem.attributes, attribute{key: key, value: val})
			}
			if err := delim(decoder, '}'); err != nil {
				return nil, err
			}
			if err := delim(decoder, ']'); err != nil {
				return nil, err
			}
			item.elements = append(item.elements, elem)
		}
		if err := delim(decoder, ']'); err != nil {
			return nil, err
		}
		icons = append(icons, item)
	}
	if len(icons) == 0 {
		return nil, fmt.Errorf("no icons")
	}
	return icons, delim(decoder, '}')
}

func delim(decoder *json.Decoder, want json.Delim) error {
	tok, err := decoder.Token()
	if err != nil {
		return err
	}
	if tok != want {
		return fmt.Errorf("%v where %v belongs", tok, want)
	}
	return nil
}

func readString(decoder *json.Decoder) (string, error) {
	tok, err := decoder.Token()
	if err != nil {
		return "", err
	}
	text, ok := tok.(string)
	if !ok {
		return "", fmt.Errorf("%v where a string belongs", tok)
	}
	return text, nil
}
