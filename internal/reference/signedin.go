package reference

import (
	"fmt"
)

// a signed-in site's page as its spec read it, in a window its spec names (Window)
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

func (p SignedInPage) Token(name string) (string, error) {
	for _, t := range p.Tokens {
		if t.Name == "--tb-"+name {
			return t.Value, nil
		}
	}
	return "", fmt.Errorf("reference %s has no --tb-%s", p.Name, name)
}
