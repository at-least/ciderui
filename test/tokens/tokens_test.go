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

type source struct {
	page        reference.Page
	probe       string
	width       int
	prop, state string
	// fitted is why a side is not apple.com's, and value what it is fitted to
	fitted, value string
}

func appleAt(page reference.Page, probe string, width int, prop string) source {
	return source{page: page, probe: probe, width: width, prop: prop, state: "", fitted: "", value: ""}
}

func (s source) in(state string) source {
	s.state = state
	return s
}

func fitted(value, why string) source {
	return source{page: reference.Page{}, probe: "", width: 0, prop: "", state: "", fitted: why, value: value}
}

// each color's light and dark side: apple.com's where it shows it, or the value it is fitted to and
// why, held by the contrast checks
var contract = []struct {
	name        string
	light, dark source
}{
	{"--cui-c-bg", appleAt(apple.Home, "page.body", desktopWidth, "background-color"), appleAt(apple.Product, "page.body", desktopWidth, "background-color")},
	{"--cui-c-bg-alt", appleAt(apple.Home, "hero.tile", desktopWidth, "background-color"), appleAt(apple.Product, "section.dark", desktopWidth, "background-color")},
	{"--cui-c-text", appleAt(apple.Home, "page.body", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-headline", desktopWidth, "color")},
	{"--cui-c-text-2", appleAt(apple.Product, "stat.caption", desktopWidth, "color"), fitted("#86868b", "apple.com's dark #6e6e73 is below 4.5:1")},
	{"--cui-c-text-3", appleAt(apple.Buy, "option", desktopWidth, "border-top-color"), appleAt(apple.Product, "localnav.explore", desktopWidth, "box-shadow")},
	{"--cui-c-border", appleAt(apple.Buy, "option", desktopWidth, "border-top-color"), appleAt(apple.Product, "localnav.explore", desktopWidth, "box-shadow")},
	{"--cui-c-accent", appleAt(apple.Home, "button", desktopWidth, "background-color"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color")},
	{"--cui-c-accent-hover", appleAt(apple.Home, "button", desktopWidth, "background-color").in("hover"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color").in("hover")},
	{"--cui-c-accent-active", appleAt(apple.Home, "button", desktopWidth, "background-color").in("active"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "background-color").in("active")},
	{"--cui-c-on-accent", appleAt(apple.Home, "button", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-button", desktopWidth, "color")},
	{"--cui-c-link", appleAt(apple.Home, "button.secondary", desktopWidth, "color"), appleAt(apple.Home, "tile.dark-button-secondary", desktopWidth, "color")},
	// the neutral in a dark block: a gallery item's (li.media-gallery-item.theme-dark)
	{"--cui-c-neutral", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color")},
	{"--cui-c-neutral-hover", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color").in("hover"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color").in("hover")},
	{"--cui-c-neutral-active", appleAt(apple.Store, "button.neutral", desktopWidth, "background-color").in("active"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "background-color").in("active")},
	{"--cui-c-on-neutral", appleAt(apple.Store, "button.neutral", desktopWidth, "color"), appleAt(apple.Home, "gallery.button-neutral", desktopWidth, "color")},
	// the global nav's: the home page's, light, and the Newsroom's, a dark nav;
	// its menu opened on a phone
	{"--cui-c-bar", appleAt(apple.Home, "nav", desktopWidth, "background-color"), appleAt(apple.Newsroom, "nav", desktopWidth, "background-color")},
	{"--cui-c-on-bar", appleAt(apple.Home, "nav.link", desktopWidth, "color"), appleAt(apple.Newsroom, "nav.link", desktopWidth, "color")},
	{"--cui-c-on-bar-hover", appleAt(apple.Home, "nav.link", desktopWidth, "color").in("hover"), appleAt(apple.Newsroom, "nav.link", desktopWidth, "color").in("hover")},
	{"--cui-c-menu", appleAt(apple.Home, "menu.content", 390, "background-color"), appleAt(apple.Newsroom, "menu.content", 390, "background-color")},
	{"--cui-c-on-menu", appleAt(apple.Home, "menu.link", 390, "color"), appleAt(apple.Newsroom, "menu.link", 390, "color")},
	// apple.com's own field (the retail page's form-textbox), and in a dark
	// color scheme
	{"--cui-c-field", appleAt(apple.Retail, "field.input", desktopWidth, "background-color"), appleAt(apple.RetailDark, "field.input", desktopWidth, "background-color")},
	// a field's states: the gift card's page's (an empty required field the
	// focus left, one disabled, the currency field's), and copies on the retail
	// page in a dark color scheme; the currency's ground read on the gift
	// card's page alone (a field is light on any page)
	{"--cui-c-field-error", appleAt(apple.Giftcard, "error", desktopWidth, "background-color"), appleAt(apple.RetailDark, "field.error", desktopWidth, "background-color")},
	{"--cui-c-field-disabled", appleAt(apple.Giftcard, "field.disabled", 1600, "background-color"), appleAt(apple.RetailDark, "field.disabled", desktopWidth, "background-color")},
	{"--cui-c-field-prefix", appleAt(apple.Giftcard, "prefix.currency", 1600, "background-color"), appleAt(apple.Giftcard, "prefix.currency", 1600, "background-color")},
	{"--cui-c-border-disabled", appleAt(apple.Giftcard, "field.disabled", 1600, "border-top-color"), appleAt(apple.RetailDark, "field.disabled", desktopWidth, "border-top-color")},
	{"--cui-c-error", appleAt(apple.Giftcard, "error.message", desktopWidth, "color"), fitted("#ff453a", "apple.com's #e30000 is below 4.5:1 on black")},
	// the bag's accordion's rule, and a rule between copy blocks on iPhone 18
	// Pro's dark page
	{"--cui-c-divider", appleAt(apple.Bag, "accordion.item", desktopWidth, "border-top-color"), appleAt(apple.Product, "divider", desktopWidth, "border-top-color")},
	// the footer: the home page's, and the dark product page's, light as well
	{"--cui-c-on-footer", appleAt(apple.Home, "footer", desktopWidth, "color"), appleAt(apple.Product, "footer", desktopWidth, "color")},
	{"--cui-c-on-footer-link", appleAt(apple.Home, "footer.link", desktopWidth, "color"), appleAt(apple.Product, "footer.link", desktopWidth, "color")},
	{"--cui-c-on-footer-title", appleAt(apple.Home, "footer.title", desktopWidth, "color"), appleAt(apple.Product, "footer.title", desktopWidth, "color")},
	{"--cui-c-footer-separator", appleAt(apple.Home, "footer.section-rule", 390, "background-color"), appleAt(apple.Home, "footer.section-rule", 390, "background-color")},
	// the store's overlay (iPhone 18 Pro's buy page, its Show more opened): one
	// value each, read at a wide window and a phone's
	{"--cui-c-scrim", appleAt(apple.Overlay, "overlay", desktopWidth, "background-color"), appleAt(apple.Overlay, "overlay", 390, "background-color")},
}

// the console's colors: light the toolkit's, dark derived (decision 18:
// not measured). A side its job's contrast finds short is fitted (decision 21):
// fittedConsole's value, a step of the same ramp (or the same step at another alpha),
// held by the contrast checks.
var sources = map[string]string{
	"--cui-c-console-brand-fill-hover":    "component-Button-variant-colorRole-brand-effect-hover-variant-filled-backgroundColor",
	"--cui-c-console-brand-fill-press":    "component-Button-variant-colorRole-brand-effect-press-variant-filled-backgroundColor",
	"--cui-c-console-brand-label-hover":   "component-Button-variant-colorRole-brand-effect-hover-variant-gray-color",
	"--cui-c-console-brand-label-press":   "component-Button-variant-colorRole-brand-effect-press-variant-plain-color",
	"--cui-c-console-on-accent-press":     "component-Button-variant-colorRole-brand-effect-press-variant-filled-color",
	"--cui-c-console-gray-fill-hover":     "component-Button-variant-colorRole-neutral-effect-hover-variant-gray-backgroundColor",
	"--cui-c-console-gray-fill-press":     "component-Button-variant-colorRole-neutral-effect-press-variant-gray-backgroundColor",
	"--cui-c-console-neutral-label-hover": "component-Button-variant-colorRole-neutral-effect-hover-variant-gray-color",
	"--cui-c-console-error-fill-hover":    "component-Button-variant-colorRole-error-effect-hover-variant-filled-backgroundColor",
	"--cui-c-console-error-fill-press":    "component-Button-variant-colorRole-error-effect-press-variant-filled-backgroundColor",
	"--cui-c-console-error-label-hover":   "component-Button-variant-colorRole-error-effect-hover-variant-gray-color",
	"--cui-c-console-error-label-press":   "component-Button-variant-colorRole-error-effect-press-variant-gray-color",
	"--cui-c-console-card":                "color-v2-bgPlaceholder",
	"--cui-c-console-field-border":        "component-TextInput-variant-colorRole-neutral-focus-off-variant-stroked-border-color",
	"--cui-c-console-brand-label-on-tint": "component-Link-variant-colorRole-brand-effect-default-variant-inline-color",
	"--cui-c-console-dialog-stroke":       "component-Modal-variant-variant-modal-stroke",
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

// every named color CSS has; not transparent, currentColor or inherit, which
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
	comment     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	setSlot     = regexp.MustCompile(`--cui-set-[\w-]+`)
	declValue   = regexp.MustCompile(`:\s*([^;{}]+)[;}]`)
	customProp  = regexp.MustCompile(`--[\w-]+`)
	colorFunc   = regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\(`)
	important   = regexp.MustCompile(`(?i)!\s*important`)
	reducedMove = regexp.MustCompile(`(?s)@media \(prefers-reduced-motion: reduce\) \{.*?\n\}`)
	colorRead   = regexp.MustCompile(`var\((--cui-c-[\w-]+)`)
)

func jsRound(x float64) float64 { return math.Floor(x + 0.5) }

func number(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("a color's channel is no number: %v", err)
	}
	return v
}

// CSS Color 4's matrices (OKLab to linear sRGB)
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
	// text is the file with its comments removed
	text string
}

// kitCSS is tokens.css, the declarations of its first block in their order, and every other stylesheet of
// the kit. The first block is :root's: the table a language's block overrides is not this one.
type kitCSS struct {
	tokens string
	names  []string
	vars   map[string]string
	sheets []sheetFile
	// read is every other stylesheet as written, comments too, one after another
	read string
}

func readKitCSS(t *testing.T) kitCSS {
	t.Helper()
	file := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(kit.Root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	paths := []string{"theme.css", "base.css", "type.css", "index.css", "site.css", "console.css", "zola/css/ciderui-zola.css"}
	paths = append(paths, nodeRecursiveCSS(t, kit.Root, "components")...)
	css := kitCSS{tokens: file("tokens.css"), names: nil, vars: map[string]string{}, sheets: make([]sheetFile, 0, len(paths)), read: ""}
	texts := make([]string, 0, len(paths))
	for _, path := range paths {
		text := file(path)
		texts = append(texts, text)
		css.sheets = append(css.sheets, sheetFile{path: path, text: comment.ReplaceAllString(text, "")})
	}
	css.read = strings.Join(texts, "\n")
	end := strings.Index(css.tokens, "\n}\n")
	if end < 0 {
		t.Fatal("tokens.css has no first block that closes")
	}
	for _, match := range varDecl.FindAllStringSubmatch(css.tokens[:end], -1) {
		if _, seen := css.vars[match[1]]; !seen {
			css.names = append(css.names, match[1])
		}
		css.vars[match[1]] = strings.TrimSpace(match[2])
	}
	return css
}

func (css kitCSS) value(t *testing.T, name string) string {
	t.Helper()
	val, ok := css.vars[name]
	if !ok {
		t.Fatalf("tokens.css declares no %s", name)
	}
	return val
}

func (css kitCSS) namesWith(prefix string) []string {
	var names []string
	for _, name := range css.names {
		if strings.HasPrefix(name, prefix) {
			names = append(names, name)
		}
	}
	return names
}

const (
	lightSide = 0
	darkSide  = 1
)

var sideNames = [2]string{"light", "dark"}

// sides is a color's light and dark value: the two of its light-dark(), or its one value twice
func (css kitCSS) sides(t *testing.T, name string) [2]string {
	t.Helper()
	val := css.value(t, name)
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

func channels(t *testing.T, value string) [4]float64 {
	t.Helper()
	if hexMatch := hexColor.FindStringSubmatch(value); len(hexMatch) > 0 {
		packed, err := strconv.ParseInt(hexMatch[1], 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		return [4]float64{float64(packed >> 16), float64((packed >> 8) & 255), float64(packed & 255), 1}
	}
	if oklchMatch := oklchColor.FindStringSubmatch(value); len(oklchMatch) > 0 {
		rgb := oklchToSrgb(number(t, oklchMatch[1])/100, number(t, oklchMatch[2]), number(t, oklchMatch[3]))
		alpha := 1.0
		if oklchMatch[4] != "" {
			alpha = number(t, oklchMatch[4])
		}
		return [4]float64{rgb[0], rgb[1], rgb[2], alpha}
	}
	rgbMatch := rgbColor.FindStringSubmatch(value)
	if len(rgbMatch) == 0 {
		t.Fatalf("not a #rrggbb, rgb(r g b / a) or oklch(l%% c h / a) color: %s", value)
	}
	return [4]float64{number(t, rgbMatch[1]), number(t, rgbMatch[2]), number(t, rgbMatch[3]), number(t, rgbMatch[4])}
}

func computedRgb(t *testing.T, value string) string {
	t.Helper()
	rgba := channels(t, value)
	if rgba[3] == 1 {
		return fmt.Sprintf("rgb(%s, %s, %s)", check.Number(rgba[0]), check.Number(rgba[1]), check.Number(rgba[2]))
	}
	return fmt.Sprintf("rgba(%s, %s, %s, %s)", check.Number(rgba[0]), check.Number(rgba[1]), check.Number(rgba[2]), check.Number(rgba[3]))
}

func appleValue(t *testing.T, src source) string {
	t.Helper()
	var val string
	var err error
	if src.state == "" {
		val, err = src.page.Value(src.probe, src.width, src.prop)
	} else {
		val, err = src.page.StateValue(src.probe, src.width, src.state, src.prop)
	}
	if err != nil {
		t.Fatal(err)
	}
	return val
}

func TestTheSiteSetsColorsAreTheContractsInItsOrder(t *testing.T) {
	css := readKitCSS(t)
	var colors []string
	for _, name := range css.namesWith("--cui-c-") {
		if !strings.HasPrefix(name, "--cui-c-console-") {
			colors = append(colors, name)
		}
	}
	contractNames := make([]string, 0, len(contract))
	for _, entry := range contract {
		contractNames = append(contractNames, entry.name)
	}
	check.Equal(t, "the contract's colors are tokens.css's", strings.Join(colors, " "), strings.Join(contractNames, " "))
}

func TestEachSideOfASiteColorIsAppleComsOrItsFittedValue(t *testing.T) {
	css := readKitCSS(t)
	for _, entry := range contract {
		pair := css.sides(t, entry.name)
		for side, src := range [2]source{entry.light, entry.dark} {
			if src.fitted != "" {
				check.Equal(t, fmt.Sprintf("%s %s is its fitted value (%s)", entry.name, sideNames[side], src.fitted), pair[side], src.value)
				continue
			}
			// a ring drawn as a box-shadow reads as its color first
			want := rgbaIn.FindString(appleValue(t, src))
			if want == "" {
				t.Fatalf("%s %s: no rgb() in apple.com's value", entry.name, sideNames[side])
			}
			state := ""
			if src.state != "" {
				state = ":" + src.state
			}
			check.Equal(t, fmt.Sprintf("%s %s is apple.com's %s:%s%s %s", entry.name, sideNames[side], src.page.Name, src.probe, state, src.prop), computedRgb(t, pair[side]), want)
		}
	}
}

// toolkit is App Store Connect's tokens, in the order it declares them
type toolkit struct {
	keys   []string
	values map[string]string
}

func readToolkit() toolkit {
	tb := toolkit{keys: make([]string, 0, len(asc.Tokens.Tokens)), values: make(map[string]string, len(asc.Tokens.Tokens))}
	for _, token := range asc.Tokens.Tokens {
		tb.keys = append(tb.keys, token.Name)
		tb.values[token.Name] = token.Value
	}
	return tb
}

func (tb toolkit) value(t *testing.T, key string) string {
	t.Helper()
	val, ok := tb.values[key]
	if !ok {
		t.Fatalf("App Store Connect declares no %s", key)
	}
	return val
}

type step struct{ key, value string }

func (tb toolkit) steps(side string) []step {
	var out []step
	for _, key := range tb.keys {
		if strings.HasPrefix(key, "--tb-color-palette-"+side+"-") {
			out = append(out, step{key, tb.values[key]})
		}
	}
	return out
}

func sourceOf(name string) string {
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

func lch(t *testing.T, value string) lchValue {
	t.Helper()
	match := oklchColor.FindStringSubmatch(value)
	if len(match) == 0 {
		t.Fatalf("not an oklch() color: %s", value)
	}
	return lchValue{l: number(t, match[1]), c: number(t, match[2]), h: number(t, match[3]), alpha: match[4], hasAlpha: match[4] != "", opaque: fmt.Sprintf("oklch(%s%% %s %s)", match[1], match[2], match[3])}
}

func sameColor(colorA, colorB string) bool {
	return zeroAlpha.ReplaceAllString(colorA, " 0)") == zeroAlpha.ReplaceAllString(colorB, " 0)")
}

func rampName(t *testing.T, key string) string {
	t.Helper()
	match := rampOf.FindStringSubmatch(key)
	if len(match) == 0 {
		t.Fatalf("no ramp in %s", key)
	}
	return match[1]
}

func turn(hueA, hueB float64) float64 {
	return math.Min(math.Abs(hueA-hueB), 360-math.Abs(hueA-hueB))
}

// stepOf is the step of side's palette that value is: the one of its color, or the nearest in lightness of
// the ramp nearest in hue, a gray among the grays
func (tb toolkit) stepOf(t *testing.T, side, value string) step {
	t.Helper()
	target := lch(t, value)
	steps := tb.steps(side)
	var exact []step
	for _, candidate := range steps {
		if sameColor(candidate.value, target.opaque) {
			exact = append(exact, candidate)
		}
	}
	if len(exact) > 0 {
		var ramps []string
		for _, candidate := range exact {
			if ramp := rampName(t, candidate.key); !slices.Contains(ramps, ramp) {
				ramps = append(ramps, ramp)
			}
		}
		if len(ramps) != 1 {
			t.Fatalf("%s is a step of more than one ramp: %s", target.opaque, strings.Join(ramps, ", "))
		}
		return exact[0]
	}
	at500 := func(ramp string) lchValue {
		return lch(t, tb.value(t, "--tb-color-palette-"+side+"-"+ramp+"-500"))
	}
	gray := target.c < 0.05
	var ramps []string
	for _, candidate := range steps {
		if ramp := rampName(t, candidate.key); !slices.Contains(ramps, ramp) && (at500(ramp).c < 0.05) == gray {
			ramps = append(ramps, ramp)
		}
	}
	if len(ramps) == 0 {
		t.Fatalf("the %s palette has no ramp for %s", side, value)
	}
	ramp := ramps[0]
	for _, candidate := range ramps[1:] {
		if turn(at500(candidate).h, target.h) < turn(at500(ramp).h, target.h) {
			ramp = candidate
		}
	}
	var best step
	found := false
	for _, candidate := range steps {
		if rampName(t, candidate.key) != ramp {
			continue
		}
		if !found || math.Abs(lch(t, candidate.value).l-target.l) < math.Abs(lch(t, best.value).l-target.l) {
			best, found = candidate, true
		}
	}
	return best
}

func withAlpha(opaque string, parsed lchValue) string {
	if !parsed.hasAlpha {
		return opaque
	}
	return strings.TrimSuffix(opaque, ")") + " / " + parsed.alpha + ")"
}

// derivedDark is the dark side decision 18 derives for a console color from the toolkit's light one
func (tb toolkit) derivedDark(t *testing.T, name string) string {
	t.Helper()
	light := tb.value(t, sourceOf(name))
	parsed := lch(t, light)
	// a label on a brand or error accent keeps its white, the accent a dark hue on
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
	return withAlpha(tb.value(t, strings.Replace(tb.stepOf(t, "light", light).key, "-palette-light-", "-palette-dark-", 1)), parsed)
}

func TestEachConsoleColorIsAppStoreConnectsLightAndItsDerivedDarkOrItsFittedValue(t *testing.T) {
	css := readKitCSS(t)
	tb := readToolkit()
	fitOf := make(map[string]fit, len(fittedConsole))
	for _, entry := range fittedConsole {
		css.value(t, entry.name)
		fitOf[entry.name] = entry
	}
	for _, name := range css.namesWith("--cui-c-console-") {
		source := sourceOf(name)
		light := tb.value(t, source)
		pair := css.sides(t, name)
		fitted := fitOf[name]
		derived := tb.derivedDark(t, name)
		if fitted.light != "" {
			check.Equal(t, fmt.Sprintf("%s light, fitted (%s), is a step of %s's ramp", name, fitted.why, source), rampName(t, tb.stepOf(t, "light", fitted.light).key), rampName(t, tb.stepOf(t, "light", light).key))
			check.Equal(t, name+" light is its fitted value", pair[lightSide], fitted.light)
		} else {
			check.Equal(t, fmt.Sprintf("%s light is App Store Connect's %s", name, source), pair[lightSide], light)
		}
		if fitted.dark != "" {
			check.Equal(t, fmt.Sprintf("%s dark, fitted (%s), is a step of its derived step's ramp", name, fitted.why), rampName(t, tb.stepOf(t, "dark", fitted.dark).key), rampName(t, tb.stepOf(t, "dark", derived).key))
			check.Equal(t, name+" dark is its fitted value", pair[darkSide], fitted.dark)
		} else {
			check.Equal(t, fmt.Sprintf("%s dark is %s's step of the dark palette", name, source), pair[darkSide], derived)
		}
	}
}

// over is what the layers draw, the first on top and the last opaque: a translucent color is what it
// draws over the color under it
func over(t *testing.T, layers ...string) string {
	t.Helper()
	under := layers[len(layers)-1]
	for i := len(layers) - 2; i >= 0; i-- {
		top, base := channels(t, layers[i]), channels(t, under)
		var mixed [3]int
		for ch := range mixed {
			mixed[ch] = int(jsRound(top[ch]*top[3] + base[ch]*(1-top[3])))
		}
		under = fmt.Sprintf("#%02x%02x%02x", mixed[0], mixed[1], mixed[2])
	}
	return under
}

func luminance(t *testing.T, value string) float64 {
	t.Helper()
	rgba := channels(t, value)
	sum := 0.0
	for i, weight := range [3]float64{0.2126, 0.7152, 0.0722} {
		channel := rgba[i] / 255
		if channel <= 0.04045 {
			channel /= 12.92
		} else {
			channel = math.Pow((channel+0.055)/1.055, 2.4)
		}
		sum += channel * weight
	}
	return sum
}

// WCAG 2's contrast ratio of two opaque colors
func ratio(t *testing.T, colorA, colorB string) float64 {
	t.Helper()
	lumA, lumB := luminance(t, colorA), luminance(t, colorB)
	if lumB > lumA {
		lumA, lumB = lumB, lumA
	}
	return (lumA + 0.05) / (lumB + 0.05)
}

// contrastLine is a contrast check's message: what was measured, the least it stands and what it reads
func contrastLine(name string, got, least float64) string {
	return fmt.Sprintf("%s, at least %s:1: %.2f:1", name, check.Number(least), got)
}

func TestTheSiteSetsTextAndEdgesStandTheirContrastOnTheirGrounds(t *testing.T) {
	css := readKitCSS(t)
	grounds := []string{"--cui-c-bg", "--cui-c-bg-alt"}
	for _, minimum := range []struct {
		fg    string
		least float64
	}{
		{"--cui-c-text", 4.5},
		{"--cui-c-text-2", 4.5},
		{"--cui-c-link", 4.5},
		{"--cui-c-text-3", 3},
		// a field's message on the page
		{"--cui-c-error", 4.5},
		{"--cui-c-border", 3},
	} {
		for _, bg := range grounds {
			for side, sideName := range sideNames {
				got := ratio(t, css.sides(t, minimum.fg)[side], css.sides(t, bg)[side])
				check.Hold(t, got >= minimum.least, contrastLine(fmt.Sprintf("%s on %s, %s", minimum.fg, bg, sideName), got, minimum.least))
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
			for side, sideName := range sideNames {
				got := ratio(t, css.sides(t, pair.on)[side], css.sides(t, fill)[side])
				check.Hold(t, got >= 4.5, contrastLine(fmt.Sprintf("%s on %s, %s", pair.on, fill, sideName), got, 4.5))
			}
		}
	}
	// the nav's text on its bar, the bar over the page's grounds (what scrolls
	// under it is the page's)
	const bar = "--cui-c-bar"
	for _, on := range []string{"--cui-c-on-bar", "--cui-c-on-bar-hover"} {
		for _, bg := range grounds {
			for side, sideName := range sideNames {
				ground := over(t, css.sides(t, bar)[side], css.sides(t, bg)[side])
				got := ratio(t, over(t, css.sides(t, on)[side], ground), ground)
				check.Hold(t, got >= 4.5, contrastLine(fmt.Sprintf("%s on %s over %s, %s", on, bar, bg, sideName), got, 4.5))
			}
		}
	}

	// a field's text, its value and its label, on its ground over the field's
	// own (the page's ground, light: a field keeps its light look); in error,
	// its label on the error's ground
	for _, fg := range []string{"--cui-c-text", "--cui-c-text-2"} {
		ground := over(t, css.sides(t, "--cui-c-field")[lightSide], css.sides(t, "--cui-c-bg")[lightSide])
		got := ratio(t, css.sides(t, fg)[lightSide], ground)
		check.Hold(t, got >= 4.5, contrastLine(fg+" on --cui-c-field over --cui-c-bg, light", got, 4.5))
	}
	got := ratio(t, css.sides(t, "--cui-c-error")[lightSide], css.sides(t, "--cui-c-field-error")[lightSide])
	check.Hold(t, got >= 4.5, contrastLine("--cui-c-error on --cui-c-field-error, light", got, 4.5))

	// the footer's text on its ground, the alternate (light: the footer keeps
	// its light look)
	for _, fg := range []string{"--cui-c-on-footer", "--cui-c-on-footer-link", "--cui-c-on-footer-title"} {
		ground := css.sides(t, "--cui-c-bg-alt")[lightSide]
		got := ratio(t, over(t, css.sides(t, fg)[lightSide], ground), ground)
		check.Hold(t, got >= 4.5, contrastLine(fg+" on --cui-c-bg-alt, light", got, 4.5))
	}
}

// a fill is the layers a label is drawn on, the top first; none is the bare base
type fill []string

func fills(names ...string) []fill {
	out := make([]fill, 0, len(names))
	for _, name := range names {
		out = append(out, fill{name})
	}
	return out
}

type consoleMinimum struct {
	fg    string
	fills []fill
	least float64
}

// each label on the fills it is drawn on, each over both bases: pairs on a card were missed here and
// found by a site's axe-core run
func consoleMinimums() []consoleMinimum {
	onFills := fills("--cui-c-console-brand-accent-primary", "--cui-c-console-brand-fill-hover", "--cui-c-console-error-accent-primary", "--cui-c-console-error-fill-hover")
	pressFills := fills("--cui-c-console-brand-fill-press", "--cui-c-console-error-fill-press")
	grayFills := fills("--cui-c-console-neutral-fill-tertiary", "--cui-c-console-gray-fill-hover", "--cui-c-console-gray-fill-press")
	bare := []fill{{}}
	roles := []string{"info", "success", "warning", "error"}
	// a banner's tints: the neutral's and each role's
	tints := fills("--cui-c-console-neutral-fill-quaternary")
	for _, role := range roles {
		tints = append(tints, fill{"--cui-c-console-" + role + "-fill-tertiary"})
	}
	minimums := []consoleMinimum{
		{"--cui-c-console-neutral-label-primary", slices.Concat(bare, fills("--cui-c-console-neutral-accent-quaternary"), grayFills, tints), 4.5},
		// the secondary label: a current menu item's, a banner's neutral icon, a
		// field's placeholder
		{"--cui-c-console-neutral-label-secondary", slices.Concat(bare, grayFills, tints), 4.5},
		// a button's label on its fill, at rest, hovered and pressed
		{"--cui-c-console-brand-label-on-accent-primary", slices.Concat(onFills, pressFills), 4.5},
		{"--cui-c-console-on-accent-press", pressFills, 4.5},
		{"--cui-c-console-neutral-label-hover", fills("--cui-c-console-gray-fill-hover"), 4.5},
	}
	// a badge's label on the base, on its own tint and on the gray fill
	for _, role := range roles {
		minimums = append(minimums, consoleMinimum{"--cui-c-console-" + role + "-label-primary", slices.Concat(bare, fills("--cui-c-console-"+role+"-accent-quaternary", "--cui-c-console-neutral-fill-tertiary")), 4.5})
	}
	// a banner's icon on its tint
	for _, role := range roles {
		minimums = append(minimums, consoleMinimum{"--cui-c-console-" + role + "-label-primary", fills("--cui-c-console-" + role + "-fill-tertiary"), 4.5})
	}
	// a plain button's, a link's
	for _, fg := range []string{"--cui-c-console-brand-label-primary", "--cui-c-console-brand-label-hover", "--cui-c-console-brand-label-press"} {
		minimums = append(minimums, consoleMinimum{fg, bare, 4.5})
	}
	// a link in a banner's sentence, on the banner's tint
	minimums = append(minimums, consoleMinimum{"--cui-c-console-brand-label-on-tint", tints, 4.5})
	// a gray button's red label, on the base and on its gray
	for _, fg := range []string{"--cui-c-console-error-label-primary", "--cui-c-console-error-label-hover", "--cui-c-console-error-label-press"} {
		minimums = append(minimums, consoleMinimum{fg, slices.Concat(bare, grayFills), 4.5})
	}
	// a field's edge and its red edge in error
	for _, fg := range []string{"--cui-c-console-field-border", "--cui-c-console-error-label-primary"} {
		minimums = append(minimums, consoleMinimum{fg, bare, 3})
	}
	return minimums
}

func TestEachConsoleLabelStandsItsContrastOnEveryFillItIsDrawnOnOverThePageAndACard(t *testing.T) {
	css := readKitCSS(t)
	const page = "--cui-c-console-neutral-background-primary"
	const card = "--cui-c-console-card"
	opaque := [2]string{"#ffffff", "#000000"}
	for _, minimum := range consoleMinimums() {
		for _, on := range minimum.fills {
			for _, base := range [][]string{{page}, {card, page}} {
				layers := slices.Concat(on, base)
				for side, sideName := range sideNames {
					drawn := make([]string, 0, len(layers)+1)
					for _, layer := range layers {
						drawn = append(drawn, css.sides(t, layer)[side])
					}
					ground := over(t, append(drawn, opaque[side])...)
					got := ratio(t, over(t, css.sides(t, minimum.fg)[side], ground), ground)
					check.Hold(t, got >= minimum.least, contrastLine(fmt.Sprintf("%s on %s, %s", minimum.fg, strings.Join(layers, " over "), sideName), got, minimum.least))
				}
			}
		}
	}
}

const trackingPrefix = "--cui-tracking-"

// the table is what was measured; a size no stylesheet reads has no token
func TestATrackingTokenForEachSizeOfTheTableAStylesheetReadsAtTheTablesEm(t *testing.T) {
	css := readKitCSS(t)
	tableEm := make(map[string]float64, len(table.CUITracking))
	var sizes, read []string
	for _, row := range table.CUITracking {
		size := strconv.Itoa(row.Size)
		tableEm[size] = row.Em
		if strings.Contains(css.read, trackingPrefix+size+")") {
			read = append(read, size)
		}
	}
	tracking := css.namesWith(trackingPrefix)
	for _, name := range tracking {
		sizes = append(sizes, strings.TrimPrefix(name, trackingPrefix))
	}
	check.Equal(t, "a letter-spacing for each size of the table a stylesheet reads", strings.Join(sizes, " "), strings.Join(read, " "))
	for _, name := range tracking {
		want, ok := tableEm[strings.TrimPrefix(name, trackingPrefix)]
		if !ok {
			t.Errorf("tokens.css declares %s, a size the tracking table has no row for", name)
			continue
		}
		got, err := strconv.ParseFloat(strings.TrimSuffix(css.vars[name], "em"), 64)
		if err != nil {
			t.Errorf("%s is %s, want %sem", name, css.vars[name], check.Number(want))
			continue
		}
		check.Equal(t, name, check.Number(got), check.Number(want))
	}
}

// a part's removal leaves no slot behind
func TestEveryTokenIsReadByAStylesheet(t *testing.T) {
	css := readKitCSS(t)
	all := css.read + css.tokens
	var unread []string
	for _, name := range css.names {
		if !strings.Contains(all, "var("+name+",") && !strings.Contains(all, "var("+name+")") {
			unread = append(unread, name)
		}
	}
	check.Equal(t, "every token a stylesheet reads", strings.Join(unread, " "), "")
}

func TestEachSetDeclaresTheSlotsThemeAndBaseReadAndNoOther(t *testing.T) {
	css := readKitCSS(t)
	slotsIn := func(files ...string) string {
		var slots []string
		for _, sheet := range css.sheets {
			if !slices.Contains(files, sheet.path) {
				continue
			}
			for _, slot := range setSlot.FindAllString(sheet.text, -1) {
				if !slices.Contains(slots, slot) {
					slots = append(slots, slot)
				}
			}
		}
		sort.Strings(slots)
		return strings.Join(slots, " ")
	}
	read := slotsIn("theme.css", "base.css")
	for _, sheet := range []string{"site.css", "console.css"} {
		check.Equal(t, sheet+" declares the --cui-set-* slots theme.css and base.css read, no more", slotsIn(sheet), read)
	}
}

func TestTheFontStacksNameTheSystemsFaceThenInterAndTheSystemsMono(t *testing.T) {
	css := readKitCSS(t)
	check.Equal(t, "--cui-font", css.value(t, "--cui-font"), `-apple-system, BlinkMacSystemFont, Inter, "Helvetica Neue", Helvetica, Arial, "PingFang TC", "Noto Sans TC", "Noto Sans CJK TC", "Microsoft JhengHei", sans-serif`)
	check.Equal(t, "--cui-font-mono", css.value(t, "--cui-font-mono"), `ui-monospace, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace`)
}

func TestTheFocusRingIsAppleComsWidthColorAndOffset(t *testing.T) {
	css := readKitCSS(t)
	onFocus := func(prop string) string {
		return appleValue(t, appleAt(apple.Home, "button", desktopWidth, prop).in("focus-visible"))
	}
	check.Equal(t, "--cui-focus-ring", css.value(t, "--cui-focus-ring"), "2px solid var(--cui-c-accent)")
	check.Equal(t, "the focus ring is apple.com's width", onFocus("outline-width"), "2px")
	check.Equal(t, "the focus ring is apple.com's color", computedRgb(t, css.sides(t, "--cui-c-accent")[lightSide]), onFocus("outline-color"))
	check.Equal(t, "--cui-focus-ring-offset is apple.com's", css.value(t, "--cui-focus-ring-offset"), onFocus("outline-offset"))
}

func TestTheConsolesShadowsAreAppStoreConnects(t *testing.T) {
	css := readKitCSS(t)
	tb := readToolkit()
	for _, shadow := range []struct{ name, source string }{
		{"--cui-console-shadow-sidebar", "--tb-component-Sidebar-variant-variant-opaque-boxShadow"},
		{"--cui-console-shadow-dialog", "--tb-component-Modal-variant-variant-modal-boxShadow"},
	} {
		check.Equal(t, fmt.Sprintf("%s is App Store Connect's %s", shadow.name, shadow.source), css.value(t, shadow.name), tb.value(t, shadow.source))
	}
}

func TestNoStylesheetWritesAColorOfItsOwn(t *testing.T) {
	for _, sheet := range readKitCSS(t).sheets {
		// a custom property's name is no color (--cui-c-console-gray-fill-hover)
		var decls []string
		for _, match := range declValue.FindAllStringSubmatch(sheet.text, -1) {
			decls = append(decls, match[1])
		}
		values := customProp.ReplaceAllString(strings.Join(decls, " ; "), "")
		literal := colorFunc.FindString(values)
		if literal == "" {
			literal = named.FindString(values)
		}
		if literal != "" {
			t.Errorf("%s writes the color %s, want a token of tokens.css", sheet.path, literal)
		}
	}
}

// rule 1: nothing !important, which a utility on the same element would lose to. base.css's
// reduced-motion block is the exception: it must override every transition a part declares, whatever
// its layer or specificity
func TestNoStylesheetWritesImportantButBaseCSSUnderReducedMotion(t *testing.T) {
	for _, sheet := range readKitCSS(t).sheets {
		still := sheet.text
		if sheet.path == "base.css" {
			if loc := reducedMove.FindStringIndex(still); len(loc) > 0 {
				still = still[:loc[0]] + still[loc[1]:]
			}
		}
		if found := important.FindString(still); found != "" {
			t.Errorf("%s writes %s, want none (rule 1)", sheet.path, found)
		}
	}
}

// the dialog's backdrop reads the scrim, which the toolkit names none of
func TestAConsolePartReadsTheConsolesColorsAlone(t *testing.T) {
	for _, sheet := range readKitCSS(t).sheets {
		if !strings.HasPrefix(sheet.path, filepath.Join("components", "console")) {
			continue
		}
		var other []string
		for _, match := range colorRead.FindAllStringSubmatch(sheet.text, -1) {
			if name := match[1]; !strings.HasPrefix(name, "--cui-c-console-") && name != "--cui-c-scrim" {
				other = append(other, name)
			}
		}
		check.Equal(t, sheet.path+" reads the console's colors alone", strings.Join(other, " "), "")
	}
}

// Node's readdirSync(dir, { recursive: true }) lists breadth first: a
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
