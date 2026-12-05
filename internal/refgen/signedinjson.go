package refgen

import (
	"fmt"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

func (r *reader) digest(v ojson.Value) [32]byte {
	var d [32]byte
	a := r.array(v)
	if len(a) != len(d) {
		r.fail("a digest of %d bytes", len(a))
		return d
	}
	for i, e := range a {
		b := r.integer(e)
		if b < 0 || b > 255 {
			r.fail("a digest's byte %d", b)
		}
		d[i] = byte(b)
	}
	return d
}

func (r *reader) signedInProbe(name string, v ojson.Value) reference.SignedInProbe {
	probe := reference.SignedInProbe{Name: name, HTML: "", Styles: nil, Box: nil}
	fields := r.object(v, "!html", "!styles", "box")
	if fields == nil {
		return probe
	}
	probe.HTML = r.text(fields["html"])
	styles, ok := fields["styles"].(ojson.Object)
	if !ok {
		r.fail("styles: %T, not an object", fields["styles"])
		return probe
	}
	probe.Styles = []reference.Style{}
	for _, m := range styles {
		probe.Styles = append(probe.Styles, reference.Style{Name: m.Key, Text: r.text(m.Value), Image: nil})
	}
	if b, ok := fields["box"]; ok {
		box := r.object(b, "!width", "!height")
		probe.Box = &reference.Box{Width: r.number(box["width"]), Height: r.number(box["height"]), At: nil}
	}
	return probe
}

// SignedInFromJSON is the page named name from the record a signed-in site's page
// handed back (its result and its sha256, one object).
func SignedInFromJSON(name string, v ojson.Value) (reference.SignedInPage, error) {
	dec := &reader{at: name, err: nil}
	page := reference.SignedInPage{Name: name, Path: "", Browser: "", Date: "", Window: reference.Window{Width: 0, Height: 0, PixelRatio: 0}, Probes: nil, Tokens: nil, ProbesDigest: [32]byte{}, ReaderDigest: [32]byte{}, SHA256: [32]byte{}}
	o := dec.object(v, "!path", "!window", "!browser", "!date", "probes", "tokens", "!probesDigest", "!readerDigest", "!sha256")
	if o == nil {
		return page, dec.err
	}
	page.Path, page.Browser, page.Date = dec.text(o["path"]), dec.text(o["browser"]), dec.text(o["date"])
	window := dec.array(o["window"])
	if len(window) != 3 {
		return page, fmt.Errorf("%s: a window of %d values", name, len(window))
	}
	page.Window = reference.Window{Width: dec.number(window[0]), Height: dec.number(window[1]), PixelRatio: dec.number(window[2])}
	page.ProbesDigest, page.ReaderDigest, page.SHA256 = dec.digest(o["probesDigest"]), dec.digest(o["readerDigest"]), dec.digest(o["sha256"])
	probes, hasProbes := o["probes"]
	tokens, hasTokens := o["tokens"]
	if hasProbes == hasTokens {
		return page, fmt.Errorf("%s: probes or tokens, one of them", name)
	}
	if hasProbes {
		entries, ok := probes.(ojson.Object)
		if !ok {
			return page, fmt.Errorf("%s: probes: %T", name, probes)
		}
		page.Probes = []reference.SignedInProbe{}
		for _, m := range entries {
			dec.at = name + ", " + m.Key
			page.Probes = append(page.Probes, dec.signedInProbe(m.Key, m.Value))
		}
	}
	if hasTokens {
		entries, ok := tokens.(ojson.Object)
		if !ok {
			return page, fmt.Errorf("%s: tokens: %T", name, tokens)
		}
		page.Tokens = []reference.Token{}
		for _, m := range entries {
			dec.at = name + ", " + m.Key
			page.Tokens = append(page.Tokens, reference.Token{Name: m.Key, Value: dec.text(m.Value)})
		}
	}
	return page, dec.err
}

func digestJSON(d [32]byte) ojson.Array {
	a := ojson.Array{}
	for _, b := range d {
		a = append(a, ojson.Float(float64(b)))
	}
	return a
}

// SignedInJSON is the page as the reader hands it back: its result's members in the
// order the reader writes them, then sha256.
func SignedInJSON(page reference.SignedInPage) ojson.Object {
	out := ojson.Object{
		{Key: "path", Value: ojson.String(page.Path)},
		{Key: "window", Value: ojson.Array{ojson.Float(page.Window.Width), ojson.Float(page.Window.Height), ojson.Float(page.Window.PixelRatio)}},
		{Key: "browser", Value: ojson.String(page.Browser)},
		{Key: "date", Value: ojson.String(page.Date)},
	}
	if page.Tokens != nil {
		tokens := ojson.Object{}
		for _, t := range page.Tokens {
			tokens = append(tokens, ojson.Member{Key: t.Name, Value: ojson.String(t.Value)})
		}
		out = append(out, ojson.Member{Key: "tokens", Value: tokens})
	} else {
		probes := ojson.Object{}
		for _, pr := range page.Probes {
			styles := ojson.Object{}
			for _, s := range pr.Styles {
				styles = append(styles, ojson.Member{Key: s.Name, Value: ojson.String(s.Text)})
			}
			probe := ojson.Object{{Key: "html", Value: ojson.String(pr.HTML)}, {Key: "styles", Value: styles}}
			if pr.Box != nil {
				probe = append(probe, ojson.Member{Key: "box", Value: ojson.Object{{Key: "width", Value: ojson.Float(pr.Box.Width)}, {Key: "height", Value: ojson.Float(pr.Box.Height)}}})
			}
			probes = append(probes, ojson.Member{Key: pr.Name, Value: probe})
		}
		out = append(out, ojson.Member{Key: "probes", Value: probes})
	}
	return append(out,
		ojson.Member{Key: "probesDigest", Value: digestJSON(page.ProbesDigest)},
		ojson.Member{Key: "readerDigest", Value: digestJSON(page.ReaderDigest)},
		ojson.Member{Key: "sha256", Value: digestJSON(page.SHA256)},
	)
}
