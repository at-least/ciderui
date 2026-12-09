package refgen

import (
	"bytes"
	"fmt"
	"go/format"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/reference"
)

func goDigest(d [32]byte) string {
	parts := make([]string, len(d))
	for i, b := range d {
		parts[i] = strconv.Itoa(int(b))
	}
	return "[32]byte{" + strings.Join(parts, ", ") + "}"
}

func signedInGoFile(site string, page reference.SignedInPage) ([]byte, error) {
	name, err := goName(page.Name)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(header(site))
	emit(&b, "var %s = reference.SignedInPage{\nName: %q,\nPath: %q,\nBrowser: %q,\nDate: %q,\n", name, page.Name, page.Path, page.Browser, page.Date)
	emit(&b, "Window: reference.Window{Width: %s, Height: %s, PixelRatio: %s},\n", goFloat(page.Window.Width), goFloat(page.Window.Height), goFloat(page.Window.PixelRatio))
	if page.Probes != nil {
		b.WriteString("Probes: []reference.SignedInProbe{\n")
		for _, pr := range page.Probes {
			emit(&b, "{\nName: %q,\nHTML: %q,\n", pr.Name, pr.HTML)
			goStyles(&b, "Styles", pr.Styles)
			if pr.Box != nil {
				emit(&b, "Box: &reference.Box{Width: %s, Height: %s},\n", goFloat(pr.Box.Width), goFloat(pr.Box.Height))
			}
			b.WriteString("},\n")
		}
		b.WriteString("},\n")
	}
	if page.Tokens != nil {
		b.WriteString("Tokens: []reference.Token{\n")
		for _, t := range page.Tokens {
			emit(&b, "{Name: %q, Value: %q},\n", t.Name, t.Value)
		}
		b.WriteString("},\n")
	}
	emit(&b, "ProbesDigest: %s,\nReaderDigest: %s,\nSHA256: %s,\n}\n", goDigest(page.ProbesDigest), goDigest(page.ReaderDigest), goDigest(page.SHA256))
	out, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", page.Name, err)
	}
	return out, nil
}

// AddSignedInPage adds a signed-in page to the results package in dir: it writes <page.Name>.go and rewrites
// pages.go, whose Pages names every record there.
func AddSignedInPage(dir, site string, page reference.SignedInPage) error {
	src, err := signedInGoFile(site, page)
	if err != nil {
		return err
	}
	return addResult(resultFile{dir: dir, site: site, typ: "reference.SignedInPage", name: page.Name, src: src})
}
