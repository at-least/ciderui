package reference

import (
	"fmt"
)

// SignedInPage holds one signed-in site's reference page (reference/<site>/results/), its
// probes or tokens and integrity digests.
// @external: every signed-in site's pages were read at 1920px.
type SignedInPage struct {
	Name, Path, Browser, Date          string
	Window                             Window
	Probes                             []SignedInProbe
	Tokens                             []Token
	ProbesDigest, ReaderDigest, SHA256 [32]byte
}

type Window struct {
	Width, Height, PixelRatio float64
}

type SignedInProbe struct {
	Name, HTML string
	Styles     []Style
	Box        *Box
}

type Token struct {
	Name, Value string
}

func (p SignedInPage) Value(name, prop string) (string, error) {
	for _, pr := range p.Probes {
		if pr.Name != name {
			continue
		}
		if prop == "box-height" || prop == "box-width" {
			if pr.Box == nil {
				return "", fmt.Errorf("reference %s:%s has no box", p.Name, name)
			}
			if prop == "box-height" {
				return px(pr.Box.Height), nil
			}
			return px(pr.Box.Width), nil
		}
		for _, s := range pr.Styles {
			if s.Name == prop {
				return s.Text, nil
			}
		}
		return "", fmt.Errorf("reference %s:%s has no %s", p.Name, name, prop)
	}
	return "", fmt.Errorf("reference %s has no probe %s", p.Name, name)
}

// Token is the token --tb-<name> as the page computed it.
func (p SignedInPage) Token(name string) (string, error) {
	for _, t := range p.Tokens {
		if t.Name == "--tb-"+name {
			return t.Value, nil
		}
	}
	return "", fmt.Errorf("reference %s has no --tb-%s", p.Name, name)
}
