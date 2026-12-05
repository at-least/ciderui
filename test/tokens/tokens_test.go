package tokens

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
	asc "github.com/at-least/ciderui/reference/asc/results"
	"github.com/at-least/ciderui/reference/tracking/table"
)

const desktopWidth = 1200

// @invariant: one side of a contract: an apple.com reference
// (page, probe, width, property, state) or Fitted's reason
type source struct {
	page        reference.Page
	probe       string
	width       int
	prop, state string
	fitted      string
}

func appleAt(page reference.Page, probe string, width int, prop string) source {
	return source{page: page, probe: probe, width: width, prop: prop, state: "", fitted: ""}
}

func (s source) in(state string) source {
	s.state = state
	return s
}

func fitted(why string) source {
	return source{page: reference.Page{}, probe: "", width: 0, prop: "", state: "", fitted: why}
}

// @invariant: each color's light and dark side: [page, probe, width, property, state?]
// where apple.com shows it, or 'fitted: why', held by the contrast checks
var contract = []struct {
	name        string
	light, dark source
}{
	{"--cui-c-bg", appleAt(apple.Home, "page.body", desktopWidth, "background-color"), appleAt(apple.Product, "page.body", desktopWidth, "background-color")},
	{"--cui-c-bg-alt", appleAt(apple.Home, "hero.tile", desktopWidth, "background-color"), appleAt(apple.Product, "section.dark", desktopWidth, "background-color")},
	{"--cui-c-text", appleAt(apple.Home, "page.body", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-headline", desktopWidth, "color")},
	{"--cui-c-text-2", appleAt(apple.Product, "stat.caption", desktopWidth, "color"), fitted("fitted: apple.com's dark #6e6e73 is below 4.5:1")},
	{"--cui-c-text-3", appleAt(apple.Buy, "option", desktopWidth, "border-top-color"), appleAt(apple.Product, "localnav.explore", desktopWidth, "box-shadow")},
	{"--cui-c-border", appleAt(apple.Buy, "option", desktopWidth, "border-top-color"), appleAt(apple.Product, "localnav.explore", desktopWidth, "box-shadow")},
	{"--cui-c-accent", appleAt(apple.Home, "button", desktopWidth, "background-color"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color")},
	{"--cui-c-accent-hover", appleAt(apple.Home, "button", desktopWidth, "background-color").in("hover"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color").in("hover")},
	{"--cui-c-accent-active", appleAt(apple.Home, "button", desktopWidth, "background-color").in("active"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color").in("active")},
	{"--cui-c-on-accent", appleAt(apple.Home, "button", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "color")},
	{"--cui-c-link", appleAt(apple.Home, "button.secondary", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-button-secondary", desktopWidth, "color")},
	// @external: the neutral in a dark block: a gallery item's (li.media-gallery-item.theme-dark)
	{"--cui-c-neutral", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color")},
	{"--cui-c-neutral-hover", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color").in("hover"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color").in("hover")},
	{"--cui-c-neutral-active", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color").in("active"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color").in("active")},
	{"--cui-c-on-neutral", appleAt(apple.Store, "button.neutral", desktopWidth, "color"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "color")},
	// @external: the global nav's: the home page's, light, and the Newsroom's, a dark nav;
	// its menu opened on a phone
	{"--cui-c-bar", appleAt(apple.Home, "nav", desktopWidth, "background-color"), appleAt(apple.Newsroom, "nav", desktopWidth, "background-color")},
	{"--cui-c-on-bar", appleAt(apple.Home, "nav.link", desktopWidth, "color"), appleAt(apple.Newsroom, "nav.link", desktopWidth, "color")},
	{"--cui-c-on-bar-hover", appleAt(apple.Home, "nav.link", desktopWidth, "color").in("hover"), appleAt(apple.Newsroom, "nav.link", desktopWidth, "color").in("hover")},
	{"--cui-c-menu", appleAt(apple.Home, "menu.content", 390, "background-color"), appleAt(apple.Newsroom, "menu.content", 390, "background-color")},
	{"--cui-c-on-menu", appleAt(apple.Home, "menu.link", 390, "color"), appleAt(apple.Newsroom, "menu.link", 390, "color")},
	// @external: apple.com's own field (the retail page's form-textbox), and in a dark
	// color scheme
	{"--cui-c-field", appleAt(apple.Retail, "field.input", desktopWidth, "background-color"), appleAt(apple.RetailDark, "field.input", desktopWidth, "background-color")},
	// @external: a field's states: the gift card's page's (an empty required field the
	// focus left, one disabled, the currency field's), and copies on the retail
	// page in a dark color scheme; the currency's ground read on the gift
	// card's page alone (a field is light on any page)
	{"--cui-c-field-error", appleAt(apple.Giftcard, "error", desktopWidth, "background-color"), appleAt(apple.RetailDark, "field.error", desktopWidth, "background-color")},
	{"--cui-c-field-disabled", appleAt(apple.Giftcard, "field.disabled", 1600, "background-color"), appleAt(apple.RetailDark, "field.disabled", desktopWidth, "background-color")},
	{"--cui-c-field-prefix", appleAt(apple.Giftcard, "prefix.currency", 1600, "background-color"), appleAt(apple.Giftcard, "prefix.currency", 1600, "background-color")},
	{"--cui-c-border-disabled", appleAt(apple.Giftcard, "field.disabled", 1600, "border-top-color"), appleAt(apple.RetailDark, "field.disabled", desktopWidth, "border-top-color")},
	{"--cui-c-error", appleAt(apple.Giftcard, "error.message", desktopWidth, "color"), fitted("fitted: apple.com's #e30000 is below 4.5:1 on black")},
	// @external: the bag's accordion's rule, and a rule between copy blocks on iPhone 18
	// Pro's dark page
	{"--cui-c-divider", appleAt(apple.Bag, "accordion.item", desktopWidth, "border-top-color"), appleAt(apple.Product, "divider", desktopWidth, "border-top-color")},
	// @external: the footer: the home page's, and the dark product page's, light as well
	{"--cui-c-on-footer", appleAt(apple.Home, "footer", desktopWidth, "color"), appleAt(apple.Product, "footer", desktopWidth, "color")},
	{"--cui-c-on-footer-link", appleAt(apple.Home, "footer.link", desktopWidth, "color"), appleAt(apple.Product, "footer.link", desktopWidth, "color")},
	{"--cui-c-on-footer-title", appleAt(apple.Home, "footer.title", desktopWidth, "color"), appleAt(apple.Product, "footer.title", desktopWidth, "color")},
	{"--cui-c-footer-separator", appleAt(apple.Home, "footer.section-rule", 390, "background-color"), appleAt(apple.Home, "footer.section-rule", 390, "background-color")},
	// @external: the store's overlay (iPhone 18 Pro's buy page, its Show more opened): one
	// value each, read at a wide window and a phone's
	{"--cui-c-scrim", appleAt(apple.Overlay, "overlay", desktopWidth, "background-color"), appleAt(apple.Overlay, "overlay", 390, "background-color")},
	// @external: tv.apple.com's video player, paused (decision 28): one value each, a
	// video dark on any page
	{"--cui-c-video", appleAt(apple.TvPlayer, "dialog", desktopWidth, "background-color"), appleAt(apple.TvPlayer, "dialog", 1600, "background-color")},
	{"--cui-c-on-video", appleAt(apple.TvPlayer, "play", desktopWidth, "color"), appleAt(apple.TvPlayer, "play", 1600, "color")},
	{"--cui-c-on-video-control", appleAt(apple.TvPlayer, "subtitles", desktopWidth, "color"), appleAt(apple.TvPlayer, "fullscreen", desktopWidth, "color")},
	{"--cui-c-on-video-time", appleAt(apple.TvPlayer, "elapsed", desktopWidth, "color"), appleAt(apple.TvPlayer, "remaining", desktopWidth, "color")},
	{"--cui-c-video-track", appleAt(apple.TvPlayer, "volume.range", desktopWidth, "--progress-track-color"), appleAt(apple.TvPlayer, "volume.range", 1600, "--progress-track-color")},
}

// @invariant: the console's colors: light the toolkit's, dark derived (decision 18:
// not measured). A side its job's contrast finds short is fitted (decision 21):
// fittedConsole's value, a step of the same ramp (or the same step at another alpha),
// held by the contrast checks.
var sources = map[string]string{
	"--cui-c-console-brand-fill-hover":        "component-Button-variant-colorRole-brand-effect-hover-variant-filled-backgroundColor",
	"--cui-c-console-brand-fill-press":        "component-Button-variant-colorRole-brand-effect-press-variant-filled-backgroundColor",
	"--cui-c-console-brand-label-hover":       "component-Button-variant-colorRole-brand-effect-hover-variant-gray-color",
	"--cui-c-console-brand-label-press":       "component-Button-variant-colorRole-brand-effect-press-variant-plain-color",
	"--cui-c-console-on-accent-press":         "component-Button-variant-colorRole-brand-effect-press-variant-filled-color",
	"--cui-c-console-gray-fill-hover":         "component-Button-variant-colorRole-neutral-effect-hover-variant-gray-backgroundColor",
	"--cui-c-console-gray-fill-press":         "component-Button-variant-colorRole-neutral-effect-press-variant-gray-backgroundColor",
	"--cui-c-console-neutral-label-hover":     "component-Button-variant-colorRole-neutral-effect-hover-variant-gray-color",
	"--cui-c-console-neutral-fill-hover":      "component-Button-variant-colorRole-neutral-effect-hover-variant-filled-backgroundColor",
	"--cui-c-console-neutral-on-accent-press": "component-Button-variant-colorRole-neutral-effect-press-variant-filled-color",
	"--cui-c-console-error-fill-hover":        "component-Button-variant-colorRole-error-effect-hover-variant-filled-backgroundColor",
	"--cui-c-console-error-fill-press":        "component-Button-variant-colorRole-error-effect-press-variant-filled-backgroundColor",
	"--cui-c-console-error-label-hover":       "component-Button-variant-colorRole-error-effect-hover-variant-gray-color",
	"--cui-c-console-error-label-press":       "component-Button-variant-colorRole-error-effect-press-variant-gray-color",
	"--cui-c-console-card":                    "color-v2-bgPlaceholder",
	"--cui-c-console-field-border":            "component-TextInput-variant-colorRole-neutral-focus-off-variant-stroked-border-color",
	"--cui-c-console-brand-label-on-tint":     "component-Link-variant-colorRole-brand-effect-default-variant-inline-color",
	"--cui-c-console-dialog-stroke":           "component-Modal-variant-variant-modal-stroke",
}

type fit struct{ name, light, dark, why string }

var fittedConsole = []fit{
	{"--cui-c-console-neutral-label-secondary", "oklch(35.9% 0.012 285.8 / 0.76)", "oklch(87.9% 0.015 286.1 / 0.63)", "the toolkit's 0.60 is 3.4:1 on white, 0.74 4.4:1 on a chip over a card; its dark 0.60 short of 4.5:1 on a success or warning banner's tint over a card (crashcart's demo has one)"},
	{"--cui-c-console-brand-accent-primary", "", "oklch(51.2% 0.203 260.5)", "white on the derived blue-600 is 2.7:1"},
	{"--cui-c-console-brand-fill-hover", "oklch(49.7% 0.209 260.5)", "oklch(43.6% 0.171 260.6)", "white on the toolkit's lighter blue is 3.9:1"},
	{"--cui-c-console-brand-fill-press", "", "oklch(43.6% 0.171 260.6)", "white on the derived blue-600 is 2.7:1"},
	{"--cui-c-console-brand-label-hover", "oklch(49.7% 0.209 260.5)", "oklch(68.3% 0.167 256.6)", "the toolkit's lighter blue is 3.5:1 on white, its derived dark 3.5:1 on black"},
	{"--cui-c-console-error-accent-primary", "oklch(49.5% 0.190 31.5)", "oklch(50.0% 0.186 31.4)", "white on the toolkit's red is 3.3:1"},
	{"--cui-c-console-field-border", "oklch(35.9% 0.012 285.8 / 0.58)", "oklch(87.9% 0.015 286.1 / 0.42)", "a field's edge, at the toolkit's 0.18, is 1.4:1 on white; a control's edge is held to 3:1"},
	{"--cui-c-console-brand-label-on-tint", "oklch(49.7% 0.209 260.5)", "oklch(75.6% 0.120 260.5)", "a link in a banner's sentence: the toolkit's blue 3.9:1 on the info tint over a card, its derived dark blue-600 4.47:1 on the warning tint over a card (crashcart's unsymbolicated notice)"},
	{"--cui-c-console-info-label-primary", "oklch(49.7% 0.209 260.5)", "oklch(68.3% 0.167 256.6)", "the toolkit's info blue is 4.0:1 on white; its derived dark blue-500 short of 4.5:1 on its tint over a card"},
	{"--cui-c-console-success-label-primary", "oklch(38.5% 0.094 150.1)", "", "the toolkit's green is 2.2:1 on white, green-800 short of 4.5:1 on the gray fill over a card"},
	{"--cui-c-console-warning-label-primary", "oklch(48.6% 0.112 61.8)", "", "the toolkit's yellow is 1.6:1 on white"},
	{"--cui-c-console-error-label-primary", "oklch(49.5% 0.190 31.5)", "oklch(70.6% 0.184 29.4)", "the toolkit's red is 3.6:1 on white, red-600 4.2:1 on a gray button; its derived dark red-500 short of 4.5:1 on its tint and a gray button over a card (crashcart: 4.09:1, 3.92:1)"},
	{"--cui-c-console-error-fill-hover", "oklch(37.8% 0.147 29.3)", "oklch(40.9% 0.152 29.5)", "white on the toolkit's lighter red is 3.0:1"},
	{"--cui-c-console-error-fill-press", "oklch(37.8% 0.147 29.3)", "oklch(40.9% 0.152 29.5)", "white on the toolkit's red is 3.5:1"},
	{"--cui-c-console-error-label-hover", "oklch(49.5% 0.190 31.5)", "oklch(70.6% 0.184 29.4)", "the toolkit's lighter red is 2.9:1 on white, its derived dark 4.3:1 on a gray button"},
	{"--cui-c-console-error-label-press", "oklch(49.5% 0.190 31.5)", "oklch(70.6% 0.184 29.4)", "the toolkit's red is 3.8:1 on white; its derived dark red-500 short of 4.5:1 on a gray button over a card"},
}

// @external: every named color CSS has; not transparent, currentColor or inherit, which
// are no color of a stylesheet's own
var named = regexp.MustCompile(`(?i)\b(aliceblue|antiquewhite|aqua|aquamarine|azure|beige|bisque|black|blanchedalmond|blue|blueviolet|brown|burlywood|cadetblue|chartreuse|chocolate|coral|cornflowerblue|cornsilk|crimson|cyan|darkblue|darkcyan|darkgoldenrod|darkgray|darkgreen|darkgrey|darkkhaki|darkmagenta|darkolivegreen|darkorange|darkorchid|darkred|darksalmon|darkseagreen|darkslateblue|darkslategray|darkslategrey|darkturquoise|darkviolet|deeppink|deepskyblue|dimgray|dimgrey|dodgerblue|firebrick|floralwhite|forestgreen|fuchsia|gainsboro|ghostwhite|gold|goldenrod|gray|green|greenyellow|grey|honeydew|hotpink|indianred|indigo|ivory|khaki|lavender|lavenderblush|lawngreen|lemonchiffon|lightblue|lightcoral|lightcyan|lightgoldenrodyellow|lightgray|lightgreen|lightgrey|lightpink|lightsalmon|lightseagreen|lightskyblue|lightslategray|lightslategrey|lightsteelblue|lightyellow|lime|limegreen|linen|magenta|maroon|mediumaquamarine|mediumblue|mediumorchid|mediumpurple|mediumseagreen|mediumslateblue|mediumspringgreen|mediumturquoise|mediumvioletred|midnightblue|mintcream|mistyrose|moccasin|navajowhite|navy|oldlace|olive|olivedrab|orange|orangered|orchid|palegoldenrod|palegreen|paleturquoise|palevioletred|papayawhip|peachpuff|peru|pink|plum|powderblue|purple|rebeccapurple|red|rosybrown|royalblue|saddlebrown|salmon|sandybrown|seagreen|seashell|sienna|silver|skyblue|slateblue|slategray|slategrey|snow|springgreen|steelblue|tan|teal|thistle|tomato|turquoise|violet|wheat|white|whitesmoke|yellow|yellowgreen)\b`)

var (
	varDecl     = regexp.MustCompile(`(?m)^\s*(--cui-[a-z0-9-]+):\s*([^;]+);`)
	hexColor    = regexp.MustCompile(`(?i)^#([0-9a-f]{6})$`)
	oklchColor  = regexp.MustCompile(`^oklch\(([\d.]+)% ([\d.]+) ([\d.]+)(?: / ([\d.]+))?\)$`)
	rgbColor    = regexp.MustCompile(`^rgb\((\d+) (\d+) (\d+) / ([\d.]+)\)$`)
	rgbaIn      = regexp.MustCompile(`rgba?\([^)]*\)`)
	zeroAlpha   = regexp.MustCompile(` 0\.0\)$`)
	rampOf      = regexp.MustCompile(`-palette-(?:light|dark)-([a-zA-Z]+)-`)
	jsFloat     = regexp.MustCompile(`^\s*[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?`)
	comment     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	setSlot     = regexp.MustCompile(`--cui-set-[\w-]+`)
	declValue   = regexp.MustCompile(`:\s*([^;{}]+)[;}]`)
	customProp  = regexp.MustCompile(`--[\w-]+`)
	colorFunc   = regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\(`)
	important   = regexp.MustCompile(`(?i)!\s*important`)
	reducedMove = regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{.*?\n\}`)
	colorRead   = regexp.MustCompile(`var\((--cui-c-[\w-]+)`)
	videoName   = regexp.MustCompile(`^--cui-c-(on-)?video`)
)

func jsRound(x float64) float64 { return math.Floor(x + 0.5) }

func parseFloat(s string) float64 {
	m := jsFloat.FindString(s)
	if m == "" {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(m), 64)
	if err != nil {
		panic(err)
	}
	return v
}

func number(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return v
}

// @external: CSS Color 4's matrices (OKLab to linear sRGB)
func oklchToSrgb(l, c, h float64) [3]float64 {
	a, b := c*math.Cos(h*math.Pi/180), c*math.Sin(h*math.Pi/180)
	lmsL := math.Pow(l+0.3963377774*a+0.2158037573*b, 3)
	lmsM := math.Pow(l-0.1055613458*a-0.0638541728*b, 3)
	lmsS := math.Pow(l-0.0894841775*a-1.2914855480*b, 3)
	lin := [3]float64{4.0767416621*lmsL - 3.3077115913*lmsM + 0.2309699292*lmsS, -1.2684380046*lmsL + 2.6097574011*lmsM - 0.3413193965*lmsS, -0.0041960863*lmsL - 0.7034186147*lmsM + 1.7076147010*lmsS}
	var out [3]float64
	for i, v := range lin {
		v = math.Min(1, math.Max(0, v))
		if v <= 0.0031308 {
			out[i] = 12.92 * v * 255
		} else {
			out[i] = (1.055*math.Pow(v, 1/2.4) - 0.055) * 255
		}
	}
	return out
}

type sheetFile struct {
	path string
	text string
}

type tokenInputs struct {
	tokensCSS string
	sheets    []sheetFile
}

func loadTokenInputs(t *testing.T, root string) tokenInputs {
	t.Helper()
	read := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	sheetPaths := []string{"theme.css", "base.css", "type.css", "index.css", "site.css", "console.css", "zola/css/ciderui-zola.css"}
	sheetPaths = append(sheetPaths, nodeRecursiveCSS(t, root, "components")...)
	sheets := make([]sheetFile, 0, len(sheetPaths))
	for _, relPath := range sheetPaths {
		sheets = append(sheets, sheetFile{path: relPath, text: read(relPath)})
	}
	return tokenInputs{
		tokensCSS: read("tokens.css"),
		sheets:    sheets,
	}
}

func TestTokens(t *testing.T) {
	inputs := loadTokenInputs(t, kit.Root)
	css := inputs.tokensCSS
	texts := make([]string, 0, len(inputs.sheets))
	uncommented := make(map[string]string, len(inputs.sheets))
	for _, sheet := range inputs.sheets {
		texts = append(texts, sheet.text)
		uncommented[sheet.path] = comment.ReplaceAllString(sheet.text, "")
	}
	readAll := strings.Join(texts, "\n")

	tbTokens := make(map[string]string, len(asc.Tokens.Tokens))
	tbKeys := make([]string, 0, len(asc.Tokens.Tokens))
	for _, token := range asc.Tokens.Tokens {
		tbKeys = append(tbKeys, token.Name)
		tbTokens[token.Name] = token.Value
	}
	ascToken := func(key string) string {
		val, ok := tbTokens[key]
		if !ok {
			return "undefined"
		}
		return val
	}

	// @invariant: the first block, :root's: the table a language's block overrides is not this one
	end := strings.Index(css, "\n}\n")
	if end < 0 {
		end = len(css) - 1
	}
	var varNames []string
	vars := map[string]string{}
	for _, match := range varDecl.FindAllStringSubmatch(css[:end], -1) {
		if _, seen := vars[match[1]]; !seen {
			varNames = append(varNames, match[1])
		}
		vars[match[1]] = strings.TrimSpace(match[2])
	}
	varOf := func(name string) string {
		val, ok := vars[name]
		if !ok {
			return "undefined"
		}
		return val
	}

	sides := func(name string) [2]string {
		val, ok := vars[name]
		if !ok {
			t.Fatalf("tokens.css has no %s", name)
		}
		if !strings.HasPrefix(val, "light-dark(") {
			return [2]string{val, val}
		}
		inner := val[len("light-dark(") : len(val)-1]
		depth := 0
		for i := 0; i < len(inner); i++ {
			switch inner[i] {
			case '(':
				depth++
			case ')':
				depth--
			case ',':
				if depth == 0 {
					return [2]string{strings.TrimSpace(inner[:i]), strings.TrimSpace(inner[i+1:])}
				}
			}
		}
		t.Fatalf("%s: no two sides in %s", name, val)
		return [2]string{}
	}
	channels := func(value string) [4]float64 {
		if hexMatch := hexColor.FindStringSubmatch(value); len(hexMatch) > 0 {
			num, err := strconv.ParseInt(hexMatch[1], 16, 64)
			if err != nil {
				t.Fatal(err)
			}
			return [4]float64{float64(num >> 16), float64((num >> 8) & 255), float64(num & 255), 1}
		}
		if oklchMatch := oklchColor.FindStringSubmatch(value); len(oklchMatch) > 0 {
			rgb := oklchToSrgb(number(oklchMatch[1])/100, number(oklchMatch[2]), number(oklchMatch[3]))
			alpha := 1.0
			if oklchMatch[4] != "" {
				alpha = number(oklchMatch[4])
			}
			return [4]float64{rgb[0], rgb[1], rgb[2], alpha}
		}
		rgbMatch := rgbColor.FindStringSubmatch(value)
		if len(rgbMatch) == 0 {
			t.Fatalf("not a #rrggbb, rgb(r g b / a) or oklch(l%% c h / a) color: %s", value)
		}
		return [4]float64{number(rgbMatch[1]), number(rgbMatch[2]), number(rgbMatch[3]), number(rgbMatch[4])}
	}
	computedRgb := func(value string) string {
		rgba := channels(value)
		if rgba[3] == 1 {
			return fmt.Sprintf("rgb(%s, %s, %s)", check.Number(rgba[0]), check.Number(rgba[1]), check.Number(rgba[2]))
		}
		return fmt.Sprintf("rgba(%s, %s, %s, %s)", check.Number(rgba[0]), check.Number(rgba[1]), check.Number(rgba[2]), check.Number(rgba[3]))
	}
	ref := func(src source) string {
		val, err := src.page.Value(src.probe, src.width, src.prop, src.state)
		if err != nil {
			t.Fatal(err)
		}
		return val
	}

	var colors []string
	for _, name := range varNames {
		if strings.HasPrefix(name, "--cui-c-") && !strings.HasPrefix(name, "--cui-c-console-") {
			colors = append(colors, name)
		}
	}
	contractNames := make([]string, 0, len(contract))
	for _, entry := range contract {
		contractNames = append(contractNames, entry.name)
	}
	check.Equal(t, "the contract's colors are tokens.css's", strings.Join(colors, " "), strings.Join(contractNames, " "))

	for _, entry := range contract {
		pair := sides(entry.name)
		for _, side := range []struct {
			side, value string
			source      source
		}{{"light", pair[0], entry.light}, {"dark", pair[1], entry.dark}} {
			src := side.source
			if src.fitted != "" {
				continue
			}
			// @external: a ring drawn as a box-shadow reads as its color first
			want := rgbaIn.FindString(ref(src))
			if want == "" {
				t.Fatalf("%s %s: no rgb() in apple.com's value", entry.name, side.side)
			}
			state := ""
			if src.state != "" {
				state = ":" + src.state
			}
			check.Equal(t, fmt.Sprintf("%s %s is apple.com's %s:%s%s %s", entry.name, side.side, src.page.Name, src.probe, state, src.prop), computedRgb(side.value), want)
		}
	}

	sourceOf := func(name string) string {
		if src, ok := sources[name]; ok {
			return "--tb-" + src
		}
		return "--tb-color-role-" + strings.Replace(name[len("--cui-c-console-"):], "on-accent", "onAccent", 1)
	}
	type lchValue struct {
		l, c, h  float64
		alpha    string
		hasAlpha bool
		opaque   string
	}
	lch := func(value string) lchValue {
		match := oklchColor.FindStringSubmatch(value)
		if len(match) == 0 {
			t.Fatalf("not an oklch() color: %s", value)
		}
		return lchValue{l: number(match[1]), c: number(match[2]), h: number(match[3]), alpha: match[4], hasAlpha: match[4] != "", opaque: fmt.Sprintf("oklch(%s%% %s %s)", match[1], match[2], match[3])}
	}
	type step struct{ key, value string }
	steps := func(side string) []step {
		var out []step
		for _, key := range tbKeys {
			if strings.HasPrefix(key, "--tb-color-palette-"+side+"-") {
				out = append(out, step{key, tbTokens[key]})
			}
		}
		return out
	}
	sameColor := func(colorA, colorB string) bool {
		return zeroAlpha.ReplaceAllString(colorA, " 0)") == zeroAlpha.ReplaceAllString(colorB, " 0)")
	}
	rampName := func(key string) string {
		match := rampOf.FindStringSubmatch(key)
		if len(match) == 0 {
			t.Fatalf("no ramp in %s", key)
		}
		return match[1]
	}
	stepIn := func(side string) func(value string) step {
		return func(value string) step {
			target := lch(value)
			var exact []step
			for _, candidate := range steps(side) {
				if sameColor(candidate.value, target.opaque) {
					exact = append(exact, candidate)
				}
			}
			if len(exact) > 0 {
				var ramps []string
				for _, candidate := range exact {
					if ramp := rampName(candidate.key); !slices.Contains(ramps, ramp) {
						ramps = append(ramps, ramp)
					}
				}
				if len(ramps) != 1 {
					t.Fatalf("%s is a step of more than one ramp: %s", target.opaque, strings.Join(ramps, ", "))
				}
				return exact[0]
			}
			turn := func(hueA, hueB float64) float64 { return math.Min(math.Abs(hueA-hueB), 360-math.Abs(hueA-hueB)) }
			at500 := func(ramp string) lchValue { return lch(tbTokens["--tb-color-palette-"+side+"-"+ramp+"-500"]) }
			gray := target.c < 0.05
			var ramps []string
			for _, candidate := range steps(side) {
				if ramp := rampName(candidate.key); !slices.Contains(ramps, ramp) && (at500(ramp).c < 0.05) == gray {
					ramps = append(ramps, ramp)
				}
			}
			if len(ramps) == 0 {
				t.Fatalf("Reduce of empty array with no initial value")
			}
			ramp := ramps[0]
			for _, candidate := range ramps[1:] {
				if turn(at500(candidate).h, target.h) < turn(at500(ramp).h, target.h) {
					ramp = candidate
				}
			}
			var best step
			found := false
			for _, candidate := range steps(side) {
				if rampName(candidate.key) != ramp {
					continue
				}
				if !found || math.Abs(lch(candidate.value).l-target.l) < math.Abs(lch(best.value).l-target.l) {
					best, found = candidate, true
				}
			}
			return best
		}
	}
	lightStep := stepIn("light")
	darkStep := stepIn("dark")
	withAlpha := func(opaque string, parsed lchValue) string {
		if !parsed.hasAlpha {
			return opaque
		}
		return strings.TrimSuffix(opaque, ")") + " / " + parsed.alpha + ")"
	}
	darkOf := func(name string) string {
		light := tbTokens[sourceOf(name)]
		parsed := lch(light)
		// @invariant: a label on a brand or error accent keeps its white, the accent a dark hue on
		// either side; the neutral's accent is black, white in dark, so its label turns with it
		if strings.Contains(name, "on-accent") && !strings.HasPrefix(name, "--cui-c-console-neutral-") {
			return light
		}
		if parsed.l == 0 && parsed.c == 0 {
			return withAlpha("oklch(100.0% 0.000 0)", parsed)
		}
		if parsed.l == 100 && parsed.c == 0 {
			return withAlpha("oklch(0.0% 0.000 0)", parsed)
		}
		return withAlpha(ascToken(strings.Replace(lightStep(light).key, "-palette-light-", "-palette-dark-", 1)), parsed)
	}
	fitOf := make(map[string]fit, len(fittedConsole))
	for _, entry := range fittedConsole {
		fitOf[entry.name] = entry
	}
	for _, name := range varNames {
		if !strings.HasPrefix(name, "--cui-c-console-") {
			continue
		}
		source := sourceOf(name)
		if _, ok := tbTokens[source]; !ok {
			t.Fatalf("%s: the toolkit has no %s", name, source)
		}
		pair := sides(name)
		fitted := fitOf[name]
		derived := darkOf(name)
		if fitted.light != "" {
			check.Equal(t, fmt.Sprintf("%s light, fitted (%s), is a step of %s's ramp", name, fitted.why, source), rampName(lightStep(fitted.light).key), rampName(lightStep(tbTokens[source]).key))
			check.Equal(t, name+" light is its fitted value", pair[0], fitted.light)
		} else {
			check.Equal(t, fmt.Sprintf("%s light is App Store Connect's %s", name, source), pair[0], tbTokens[source])
		}
		if fitted.dark != "" {
			check.Equal(t, fmt.Sprintf("%s dark, fitted (%s), is a step of its derived step's ramp", name, fitted.why), rampName(darkStep(fitted.dark).key), rampName(darkStep(derived).key))
			check.Equal(t, name+" dark is its fitted value", pair[1], fitted.dark)
		} else {
			check.Equal(t, fmt.Sprintf("%s dark is %s's step of the dark palette", name, source), pair[1], derived)
		}
	}
	for _, entry := range fittedConsole {
		if _, ok := vars[entry.name]; !ok {
			t.Fatalf("fittedConsole names %s, which tokens.css has not", entry.name)
		}
	}

	// @external: WCAG 2 contrast. A translucent color is what it draws over the color
	// under it.
	over := func(layers ...string) string {
		under := layers[len(layers)-1]
		for i := len(layers) - 2; i >= 0; i-- {
			top, base := channels(layers[i]), channels(under)
			mix := func(topCh, baseCh float64) float64 { return jsRound(topCh*top[3] + baseCh*(1-top[3])) }
			under = fmt.Sprintf("#%02x%02x%02x", int(mix(top[0], base[0])), int(mix(top[1], base[1])), int(mix(top[2], base[2])))
		}
		return under
	}
	lum := func(value string) float64 {
		rgba := channels(value)
		weights := [3]float64{0.2126, 0.7152, 0.0722}
		sum := 0.0
		for i := 0; i < 3; i++ {
			channel := rgba[i] / 255
			if channel <= 0.04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+0.055)/1.055, 2.4)
			}
			sum += channel * weights[i]
		}
		return sum
	}
	ratio := func(colorA, colorB string) float64 {
		lumA, lumB := lum(colorA), lum(colorB)
		if lumB > lumA {
			lumA, lumB = lumB, lumA
		}
		return (lumA + 0.05) / (lumB + 0.05)
	}
	atLeast := func(name string, ok bool) {
		check.Equal(t, name, strconv.FormatBool(ok), "true")
	}
	sideNames := [2]string{"light", "dark"}

	type minimum struct {
		fg      string
		grounds []string
		min     float64
	}
	for _, minCheck := range []minimum{
		{"--cui-c-text", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 4.5},
		{"--cui-c-text-2", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 4.5},
		{"--cui-c-link", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 4.5},
		{"--cui-c-text-3", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 3},
		// @invariant: a field's message on the page
		{"--cui-c-error", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 4.5},
		{"--cui-c-border", []string{"--cui-c-bg", "--cui-c-bg-alt"}, 3},
		// @invariant: the player's text and controls on its video
		{"--cui-c-on-video-control", []string{"--cui-c-video"}, 4.5},
		{"--cui-c-on-video-time", []string{"--cui-c-video"}, 4.5},
	} {
		for _, bg := range minCheck.grounds {
			for i := 0; i < 2; i++ {
				contrast := ratio(sides(minCheck.fg)[i], sides(bg)[i])
				atLeast(fmt.Sprintf("%s on %s, %s, at least %s:1", minCheck.fg, bg, sideNames[i], check.Number(minCheck.min)), contrast >= minCheck.min)
			}
		}
	}

	// @trap: each label on the fills it is drawn on (top first; [] the bare base), each
	// over both bases: pairs on a card were missed here and found by a site's
	// axe-core run
	const page = "--cui-c-console-neutral-background-primary"
	const card = "--cui-c-console-card"
	bases := [][]string{{page}, {card, page}}
	onFills := []string{"--cui-c-console-brand-accent-primary", "--cui-c-console-brand-fill-hover", "--cui-c-console-error-accent-primary", "--cui-c-console-error-fill-hover"}
	grayFills := []string{"--cui-c-console-neutral-fill-tertiary", "--cui-c-console-gray-fill-hover", "--cui-c-console-gray-fill-press"}
	roles := []string{"info", "success", "warning", "error"}
	each := func(names []string) [][]string {
		out := make([][]string, 0, len(names))
		for _, name := range names {
			out = append(out, []string{name})
		}
		return out
	}
	cat := func(lists ...[][]string) [][]string {
		var out [][]string
		for _, list := range lists {
			out = append(out, list...)
		}
		return out
	}
	// @invariant: a banner's tints: the neutral's and each role's
	tints := [][]string{{"--cui-c-console-neutral-fill-quaternary"}}
	for _, role := range roles {
		tints = append(tints, []string{"--cui-c-console-" + role + "-fill-tertiary"})
	}
	type consoleMinimum struct {
		fg    string
		fills [][]string
		min   float64
	}
	consoleMin := []consoleMinimum{
		{"--cui-c-console-neutral-label-primary", cat([][]string{{}, {"--cui-c-console-neutral-accent-quaternary"}}, each(grayFills), tints), 4.5},
		// @invariant: the secondary label: a current menu item's, a banner's neutral icon, a
		// field's placeholder
		{"--cui-c-console-neutral-label-secondary", cat([][]string{{}}, each(grayFills), tints), 4.5},
		// @invariant: a button's label on its fill, at rest, hovered and pressed
		{"--cui-c-console-brand-label-on-accent-primary", cat(each(onFills), [][]string{{"--cui-c-console-brand-fill-press"}, {"--cui-c-console-error-fill-press"}}), 4.5},
		{"--cui-c-console-on-accent-press", [][]string{{"--cui-c-console-brand-fill-press"}, {"--cui-c-console-error-fill-press"}}, 4.5},
		{"--cui-c-console-neutral-label-hover", [][]string{{"--cui-c-console-gray-fill-hover"}}, 4.5},
		// @invariant: a picked segment's label on its black (white in dark), at rest, hovered and pressed
		{"--cui-c-console-neutral-label-on-accent-primary", [][]string{{"--cui-c-console-neutral-accent-primary"}, {"--cui-c-console-neutral-fill-hover"}}, 4.5},
		{"--cui-c-console-neutral-on-accent-press", [][]string{{"--cui-c-console-neutral-accent-primary"}}, 4.5},
	}
	// @invariant: a badge's label on the base, on its own tint and on the gray fill
	for _, role := range roles {
		consoleMin = append(consoleMin, consoleMinimum{"--cui-c-console-" + role + "-label-primary", [][]string{{}, {"--cui-c-console-" + role + "-accent-quaternary"}, {"--cui-c-console-neutral-fill-tertiary"}}, 4.5})
	}
	// @invariant: a banner's icon on its tint
	for _, role := range roles {
		consoleMin = append(consoleMin, consoleMinimum{"--cui-c-console-" + role + "-label-primary", [][]string{{"--cui-c-console-" + role + "-fill-tertiary"}}, 4.5})
	}
	// @invariant: a plain button's, a link's
	for _, fg := range []string{"--cui-c-console-brand-label-primary", "--cui-c-console-brand-label-hover", "--cui-c-console-brand-label-press"} {
		consoleMin = append(consoleMin, consoleMinimum{fg, [][]string{{}}, 4.5})
	}
	// @invariant: a link in a banner's sentence, on the banner's tint
	consoleMin = append(consoleMin, consoleMinimum{"--cui-c-console-brand-label-on-tint", tints, 4.5})
	// @invariant: a gray button's red label, on the base and on its gray
	for _, fg := range []string{"--cui-c-console-error-label-primary", "--cui-c-console-error-label-hover", "--cui-c-console-error-label-press"} {
		consoleMin = append(consoleMin, consoleMinimum{fg, cat([][]string{{}}, each(grayFills)), 4.5})
	}
	// @invariant: a field's edge and its red edge in error
	for _, fg := range []string{"--cui-c-console-field-border", "--cui-c-console-error-label-primary"} {
		consoleMin = append(consoleMin, consoleMinimum{fg, [][]string{{}}, 3})
	}
	for _, minCheck := range consoleMin {
		for _, fill := range minCheck.fills {
			for _, base := range bases {
				layers := append(append([]string{}, fill...), base...)
				for i := 0; i < 2; i++ {
					drawn := make([]string, 0, len(layers))
					for _, layer := range layers {
						drawn = append(drawn, sides(layer)[i])
					}
					ground := over(append(drawn, [2]string{"#ffffff", "#000000"}[i])...)
					atLeast(fmt.Sprintf("%s on %s, %s, at least %s:1", minCheck.fg, strings.Join(layers, " over "), sideNames[i], check.Number(minCheck.min)), ratio(over(sides(minCheck.fg)[i], ground), ground) >= minCheck.min)
				}
			}
		}
	}
	for _, pair := range []struct {
		on    string
		fills []string
	}{
		{"--cui-c-on-accent", []string{"--cui-c-accent", "--cui-c-accent-hover", "--cui-c-accent-active"}},
		{"--cui-c-on-neutral", []string{"--cui-c-neutral", "--cui-c-neutral-hover", "--cui-c-neutral-active"}},
		{"--cui-c-on-menu", []string{"--cui-c-menu"}},
		{"--cui-c-on-bar-hover", []string{"--cui-c-menu", "--cui-c-bg-alt"}},
		{"--cui-c-text-2", []string{"--cui-c-menu"}},
	} {
		for _, fill := range pair.fills {
			for i := 0; i < 2; i++ {
				atLeast(fmt.Sprintf("%s on %s, %s, at least 4.5:1", pair.on, fill, sideNames[i]), ratio(sides(pair.on)[i], sides(fill)[i]) >= 4.5)
			}
		}
	}
	// @invariant: the nav's text on its bar, the bar over the page's grounds (what scrolls
	// under it is the page's)
	for _, pair := range [][2]string{{"--cui-c-on-bar", "--cui-c-bar"}, {"--cui-c-on-bar-hover", "--cui-c-bar"}} {
		on, bar := pair[0], pair[1]
		for _, bg := range []string{"--cui-c-bg", "--cui-c-bg-alt"} {
			for i := 0; i < 2; i++ {
				ground := over(sides(bar)[i], sides(bg)[i])
				atLeast(fmt.Sprintf("%s on %s over %s, %s, at least 4.5:1", on, bar, bg, sideNames[i]), ratio(over(sides(on)[i], ground), ground) >= 4.5)
			}
		}
	}

	// @invariant: a field's text, its value and its label, on its ground over the field's
	// own (the page's ground, light: a field keeps its light look); in error,
	// its label on the error's ground
	for _, fg := range []string{"--cui-c-text", "--cui-c-text-2"} {
		ground := over(sides("--cui-c-field")[0], sides("--cui-c-bg")[0])
		atLeast(fg+" on --cui-c-field over --cui-c-bg, light, at least 4.5:1", ratio(sides(fg)[0], ground) >= 4.5)
	}
	atLeast("--cui-c-error on --cui-c-field-error, light, at least 4.5:1", ratio(sides("--cui-c-error")[0], sides("--cui-c-field-error")[0]) >= 4.5)

	// @invariant: the footer's text on its ground, the alternate (light: the footer keeps
	// its light look)
	for _, fg := range []string{"--cui-c-on-footer", "--cui-c-on-footer-link", "--cui-c-on-footer-title"} {
		ground := sides("--cui-c-bg-alt")[0]
		atLeast(fg+" on --cui-c-bg-alt, light, at least 4.5:1", ratio(over(sides(fg)[0], ground), ground) >= 4.5)
	}

	tableKeys := make([]string, 0, len(table.CUITracking))
	tableEm := make(map[string]float64, len(table.CUITracking))
	for _, row := range table.CUITracking {
		sizeKey := strconv.Itoa(row.Size)
		tableKeys = append(tableKeys, sizeKey)
		tableEm[sizeKey] = row.Em
	}
	var tracking []string
	for _, name := range varNames {
		if strings.HasPrefix(name, "--cui-tracking-") {
			tracking = append(tracking, name)
		}
	}
	// @invariant: the table is what was measured; a size no stylesheet reads has no token
	var sizes, measured []string
	for _, name := range tracking {
		sizes = append(sizes, name[15:])
	}
	for _, size := range tableKeys {
		if strings.Contains(readAll, "--cui-tracking-"+size+")") {
			measured = append(measured, size)
		}
	}
	check.Equal(t, "a letter-spacing for each size of the table a stylesheet reads", strings.Join(sizes, " "), strings.Join(measured, " "))
	// @invariant: a part's removal leaves no slot behind
	allCSS := readAll + css
	var unread []string
	for _, name := range varNames {
		if !strings.Contains(allCSS, "var("+name+",") && !strings.Contains(allCSS, "var("+name+")") {
			unread = append(unread, name)
		}
	}
	check.Equal(t, "every token a stylesheet reads", strings.Join(unread, " "), "")
	for _, name := range tracking {
		want := "undefined"
		if val, ok := tableEm[name[15:]]; ok {
			want = check.Number(val)
		}
		check.Equal(t, name, check.Number(parseFloat(vars[name])), want)
	}
	setSlots := func(files ...string) string {
		var slots []string
		for _, file := range files {
			for _, slot := range setSlot.FindAllString(uncommented[file], -1) {
				if !slices.Contains(slots, slot) {
					slots = append(slots, slot)
				}
			}
		}
		sort.Strings(slots)
		return strings.Join(slots, " ")
	}
	slotsRead := setSlots("theme.css", "base.css")
	for _, sheet := range []string{"site.css", "console.css"} {
		check.Equal(t, sheet+" declares the --cui-set-* slots theme.css and base.css read, no more", setSlots(sheet), slotsRead)
	}

	check.Equal(t, "--cui-font", varOf("--cui-font"), `-apple-system, BlinkMacSystemFont, Inter, "Helvetica Neue", Helvetica, Arial, "PingFang TC", "Noto Sans TC", "Noto Sans CJK TC", "Microsoft JhengHei", sans-serif`)
	check.Equal(t, "--cui-font-mono", varOf("--cui-font-mono"), `ui-monospace, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace`)
	check.Equal(t, "--cui-focus-ring", varOf("--cui-focus-ring"), "2px solid var(--cui-c-accent)")
	check.Equal(t, "the focus ring is apple.com's width", ref(appleAt(apple.Home, "button", desktopWidth, "outline-width").in("focus-visible")), "2px")
	check.Equal(t, "the focus ring is apple.com's color", computedRgb(sides("--cui-c-accent")[0]), ref(appleAt(apple.Home, "button", desktopWidth, "outline-color").in("focus-visible")))
	check.Equal(t, "--cui-focus-ring-offset is apple.com's", varOf("--cui-focus-ring-offset"), ref(appleAt(apple.Home, "button", desktopWidth, "outline-offset").in("focus-visible")))

	// @external: the toolkit gives each control's focus a 3px solid outline in its own color
	// role (Button's gray, Checkbox's, Toggle's and a tab's in the brand's at 0.15, TextInput's
	// and Radio's in the neutral's): one halo for the console set takes TextInput's
	check.Equal(t, "--cui-focus-halo is 3px solid in the console's neutral accent quaternary", varOf("--cui-focus-halo"), "3px solid var(--cui-c-console-neutral-accent-quaternary)")
	check.Equal(t, "the halo's light color is App Store Connect's TextInput focus-on outline color", sides("--cui-c-console-neutral-accent-quaternary")[0], ascToken("--tb-component-TextInput-variant-colorRole-neutral-focus-on-outline-color"))
	for _, control := range []string{"Button-variant-colorRole-neutral", "Checkbox-variant-colorRole-neutral", "Radio-variant-colorRole-neutral", "TextInput-variant-colorRole-neutral", "Toggle-variant", "Tabs-variant-colorRole-neutral-anatomy-Tab-variant"} {
		check.Equal(t, "the halo is the toolkit's "+control+" focus-on outline width", "3px", ascToken("--tb-component-"+control+"-focus-on-outline-width"))
		check.Equal(t, "the halo is the toolkit's "+control+" focus-on outline style", "solid", ascToken("--tb-component-"+control+"-focus-on-outline-style"))
	}

	check.Equal(t, "--cui-console-shadow-sidebar is App Store Connect's --tb-component-Sidebar-variant-variant-opaque-boxShadow", varOf("--cui-console-shadow-sidebar"), ascToken("--tb-component-Sidebar-variant-variant-opaque-boxShadow"))
	check.Equal(t, "--cui-console-shadow-dialog is App Store Connect's --tb-component-Modal-variant-variant-modal-boxShadow", varOf("--cui-console-shadow-dialog"), ascToken("--tb-component-Modal-variant-variant-modal-boxShadow"))
	check.Equal(t, "--cui-console-shadow-popover is App Store Connect's --tb-component-Popover-variant-variant-stroked-boxShadow", varOf("--cui-console-shadow-popover"), ascToken("--tb-component-Popover-variant-variant-stroked-boxShadow"))
	check.Equal(t, "--cui-console-shadow-switch-knob is App Store Connect's --tb-component-Toggle-anatomy-knob-boxShadow", varOf("--cui-console-shadow-switch-knob"), ascToken("--tb-component-Toggle-anatomy-knob-boxShadow"))

	check.Equal(t, "--cui-video-scrim is tv.apple.com's tv-player:scrim.gradient background-color", varOf("--cui-video-scrim"), ref(appleAt(apple.TvPlayer, "scrim.gradient", desktopWidth, "background-color")))
	// @trap: golden because tv.apple.com cues use native <video> text tracks; two-layer shadow edges white text without a box.
	check.Equal(t, "--cui-video-cue-shadow is muse's golden", varOf("--cui-video-cue-shadow"), "0 0.05em 0.1em rgb(0 0 0 / 0.6), 0 0 0.5em rgb(0 0 0 / 0.4)")
	// @trap: golden because tv.apple.com's flat 40% scrim dims the whole cover; radial gradient darkens only behind bottom-left text.
	check.Equal(t, "--cui-video-title-scrim is muse's golden", varOf("--cui-video-title-scrim"), "radial-gradient(ellipse 75% 60% at 0% 100%, rgb(0 0 0 / 0.6), rgb(0 0 0 / 0.35) 40%, rgb(0 0 0 / 0))")
	// @trap: golden because tv.apple.com trailers have no scrubber preview; hairline and drop shadow separate it over dark or bright frames.
	check.Equal(t, "--cui-video-preview-shadow is muse's golden", varOf("--cui-video-preview-shadow"), "0 0 0 1px rgb(255 255 255 / 0.15), 0 4px 12px rgb(0 0 0 / 0.4)")
	// @trap: golden because tv.apple.com's bar has no full-screen text controls; faint translucent white reads over dark or bright frames.
	check.Equal(t, "--cui-video-control-fill is muse's golden", varOf("--cui-video-control-fill"), "rgb(255 255 255 / 0.16)")
	check.Equal(t, "--cui-video-control-fill-hover is muse's golden", varOf("--cui-video-control-fill-hover"), "rgb(255 255 255 / 0.24)")
	check.Equal(t, "--cui-video-thumb-shadow is tv.apple.com's tv-player:volume.range --volume-thumb-box-shadow", varOf("--cui-video-thumb-shadow"), ref(appleAt(apple.TvPlayer, "volume.range", desktopWidth, "--volume-thumb-box-shadow")))

	for _, sheet := range inputs.sheets {
		file := sheet.path
		text := uncommented[file]
		// @trap: a custom property's name is no color (--cui-c-console-gray-fill-hover)
		var decls []string
		for _, match := range declValue.FindAllStringSubmatch(text, -1) {
			decls = append(decls, match[1])
		}
		values := customProp.ReplaceAllString(strings.Join(decls, " ; "), "")
		literal := colorFunc.FindString(values)
		if literal == "" {
			literal = named.FindString(values)
			if literal == "" {
				literal = "none"
			}
		}
		check.Equal(t, file+" writes no color of its own", literal, "none")
		// @invariant: rule 1: nothing !important, which a utility on the same element
		// would lose to. base.css's reduced-motion block is the exception: it must override
		// every transition a part declares, whatever its layer or specificity
		still := text
		if file == "base.css" {
			if loc := reducedMove.FindStringIndex(text); len(loc) > 0 {
				still = text[:loc[0]] + text[loc[1]:]
			}
		}
		has := "none"
		if important.MatchString(still) {
			has = "has !important"
		}
		check.Equal(t, file+" writes nothing !important (rule 1)", has, "none")
		// @invariant: a console part reads the console's slots alone; the dialog's backdrop the
		// scrim, which the toolkit names none of, and the player the video's
		// (decision 28)
		if strings.HasPrefix(file, filepath.Join("components", "console")) {
			var other []string
			for _, match := range colorRead.FindAllStringSubmatch(text, -1) {
				name := match[1]
				if !strings.HasPrefix(name, "--cui-c-console-") && name != "--cui-c-scrim" && !videoName.MatchString(name) {
					other = append(other, name)
				}
			}
			got := strings.Join(other, " ")
			if got == "" {
				got = "none"
			}
			check.Equal(t, file+" reads the console's colors alone", got, "none")
		}
	}
}

// @external: Node's readdirSync(dir, { recursive: true }) lists breadth first: a
// directory's entries, then each subdirectory's in the order they were listed
func nodeRecursiveCSS(t *testing.T, root, prefix string) []string {
	t.Helper()
	dir := filepath.Join(root, prefix)
	var out []string
	queue := []string{""}
	for len(queue) > 0 {
		rel := queue[0]
		queue = queue[1:]
		entries, err := os.ReadDir(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			relPath := filepath.Join(rel, entry.Name())
			if strings.HasSuffix(relPath, ".css") {
				out = append(out, filepath.Join(prefix, relPath))
			}
			if entry.IsDir() {
				queue = append(queue, relPath)
			}
		}
	}
	return out
}
