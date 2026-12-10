// Package signedin reads Apple's signed-in reference sites with a Chrome profile and an ids.json kept outside the
// repository, so no account id is committed.
package signedin

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/internal/refgen"
	"github.com/at-least/ciderui/internal/signedinspec"
	"github.com/mxschmitt/playwright-go"
)

// loginWidth is --login's window: a desktop's, where each site's sign-in page fits.
const loginWidth = 1920

// textSettles is ms waited after a page's text appears, every page's.
const textSettles = 3000

func specGiven(spec signedinspec.Spec) ojson.Value {
	if spec.Tokens != nil {
		tokens := *spec.Tokens
		tokens.Exclude = listed(tokens.Exclude)
		return jsonValue(tokens)
	}
	probes := make([]signedinspec.Probe, len(spec.Probes))
	for i, probe := range spec.Probes {
		probe.Props = listed(probe.Props)
		probes[i] = probe
	}
	return jsonValue(probes)
}

func listed(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

// it panics where encoding/json fails, which only a field of a kind it cannot write can make
func jsonValue(v any) ojson.Value {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	value, err := ojson.Parse(raw)
	if err != nil {
		panic(err)
	}
	return value
}

func stringify(val ojson.Value) string {
	var buf bytes.Buffer
	writeJSON(&buf, val, false)
	return buf.String()
}

// keys sorted in UTF-16 order as the in-page reader's canon() sorts them, so digests match byte for byte
func canonical(val ojson.Value) string {
	var buf bytes.Buffer
	writeJSON(&buf, val, true)
	return buf.String()
}

func writeJSON(buf *bytes.Buffer, val ojson.Value, sorted bool) {
	switch typed := val.(type) {
	case ojson.Object:
		members := slices.Clone(typed)
		if sorted {
			slices.SortStableFunc(members, func(left, right ojson.Member) int { return cmpString(left.Key, right.Key) })
		}
		buf.WriteByte('{')
		first := true
		for _, member := range members {
			if member.Value == nil {
				continue
			}
			if !first {
				buf.WriteByte(',')
			}
			first = false
			buf.Write(ojson.Marshal(ojson.String(member.Key)))
			buf.WriteByte(':')
			writeJSON(buf, member.Value, sorted)
		}
		buf.WriteByte('}')
	case ojson.Array:
		buf.WriteByte('[')
		for i, elem := range typed {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeJSON(buf, elem, sorted)
		}
		buf.WriteByte(']')
	case ojson.Number:
		// a number as JavaScript writes the one it parsed, whatever the
		// file's literal; save refuses a file holding one no float64 holds,
		// and every other value is Go's
		number, err := strconv.ParseFloat(string(typed), 64)
		if err != nil {
			panic(fmt.Sprintf("signedin: %q is no number", typed))
		}
		buf.WriteString(string(ojson.Float(number)))
	default:
		buf.Write(ojson.Marshal(typed))
	}
}

// floats refuses a number no float64 holds (1e400), which writeJSON could not write as JavaScript does
func floats(val ojson.Value) error {
	switch typed := val.(type) {
	case ojson.Object:
		for _, member := range typed {
			if err := floats(member.Value); err != nil {
				return err
			}
		}
	case ojson.Array:
		for _, elem := range typed {
			if err := floats(elem); err != nil {
				return err
			}
		}
	case ojson.Number:
		if _, err := strconv.ParseFloat(string(typed), 64); err != nil {
			return fmt.Errorf("%s is no float64", typed)
		}
	}
	return nil
}

// Array.prototype.sort's default order: UTF-16 code units, which differs
// from Go's byte order only past U+FFFF
func cmpString(left, right string) int {
	return slices.Compare(utf16Units(left), utf16Units(right))
}

func utf16Units(input string) []uint16 {
	var units []uint16
	for _, ch := range input {
		if ch >= 0x10000 {
			ch -= 0x10000
			units = append(units, uint16(0xD800+(ch>>10)), uint16(0xDC00+(ch&0x3FF)))
			continue
		}
		units = append(units, uint16(ch))
	}
	return units
}

// matches the in-page reader's sha(): SHA-256 bytes as JSON numbers
func digest(input string) ojson.Array {
	sum := sha256.Sum256([]byte(input))
	out := make(ojson.Array, 0, len(sum))
	for _, octet := range sum {
		out = append(out, ojson.Float(float64(octet)))
	}
	return out
}

type siteCLI struct {
	site       string
	origin     string
	profileDir string
	resultsDir string
	specs      map[string]signedinspec.Spec
	records    map[string]reference.SignedInPage
	out        io.Writer
	errOut     io.Writer
}

func (c siteCLI) idsFile() string     { return filepath.Join(c.profileDir, "ids.json") }
func (c siteCLI) cookiesFile() string { return filepath.Join(c.profileDir, "cookies.json") }

// Site is a signed-in site as its command reads it: Name is its folder under reference/, Specs its pages' specs
// and Records its results'.
type Site struct {
	Name    string
	Origin  string
	Specs   map[string]signedinspec.Spec
	Records map[string]reference.SignedInPage
}

// Process is what a site's main hands the command of the process it runs in: Args the command line after the
// program's name, Home the user's home folder, which holds the Chrome profile and ids.json.
type Process struct {
	Args           []string
	Repo           kit.Repo
	Home           string
	Stdout, Stderr io.Writer
}

func CLI(site Site, process Process) int {
	runner := siteCLI{
		site:       site.Name,
		origin:     site.Origin,
		profileDir: filepath.Join(process.Home, "Library", "Application Support", "ciderui-signed-in"),
		resultsDir: process.Repo.ResultsDir(site.Name),
		specs:      site.Specs,
		records:    site.Records,
		out:        process.Stdout,
		errOut:     process.Stderr,
	}
	status, err := runner.cli(process.Args)
	if err != nil {
		// the status says it failed whether or not stderr takes the message
		if _, writeErr := fmt.Fprintln(process.Stderr, err); writeErr != nil {
			return 1
		}
		return 1
	}
	return status
}

// verb is what a command line asks for: a flag, or printScript for a bare <spec>
type verb string

const (
	login       verb = "--login"
	runSpec     verb = "--run"
	saveFile    verb = "--save"
	checkRecord verb = "--check"
	printScript verb = "<spec>"
)

type cliCommand struct {
	verb verb
	name string
	file string
}

func parseCLIArgs(site string, args []string) (cliCommand, error) {
	if len(args) == 0 {
		return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s --login | --run <spec> | <spec> | --save <spec> <file> | --check <spec>", site)
	}
	switch args[0] {
	case "--login":
		if len(args) != 1 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s --login", site)
		}
		return cliCommand{verb: login}, nil
	case "--check", "--run":
		if len(args) != 2 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s %s <spec>", site, args[0])
		}
		return cliCommand{verb: verb(args[0]), name: args[1]}, nil
	case "--save":
		if len(args) != 3 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s --save <spec> <file>", site)
		}
		return cliCommand{verb: saveFile, name: args[1], file: args[2]}, nil
	default:
		if len(args) != 1 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s <spec>", site)
		}
		return cliCommand{verb: printScript, name: args[0]}, nil
	}
}

func (c siteCLI) cli(args []string) (int, error) {
	cmd, err := parseCLIArgs(c.site, args)
	if err != nil {
		return 0, err
	}
	if err := signedinspec.Refused(c.specs); err != nil {
		return 0, err
	}
	switch cmd.verb {
	case login:
		cookies, err := c.cookies()
		if err != nil {
			return 0, err
		}
		return 0, c.login(cookies)
	case runSpec:
		spec, err := c.spec(cmd.name)
		if err != nil {
			return 0, err
		}
		cookies, err := c.cookies()
		if err != nil {
			return 0, err
		}
		ids, err := c.ids()
		if err != nil {
			return 0, err
		}
		raw, err := c.run(cmd.name, spec, cookies, ids)
		if err != nil {
			return 0, err
		}
		return c.save(cmd.name, spec, raw)
	case saveFile:
		spec, err := c.spec(cmd.name)
		if err != nil {
			return 0, err
		}
		raw, err := os.ReadFile(cmd.file)
		if err != nil {
			return 0, err
		}
		return c.save(cmd.name, spec, raw)
	case printScript:
		spec, err := c.spec(cmd.name)
		if err != nil {
			return 0, err
		}
		_, err = fmt.Fprintln(c.out, script(cmd.name, spec))
		return 0, err
	case checkRecord:
		spec, err := c.spec(cmd.name)
		if err != nil {
			return 0, err
		}
		record, ok := c.records[cmd.name]
		if !ok {
			return 0, fmt.Errorf("no record %q in reference/%s/results", cmd.name, c.site)
		}
		return printVerdict(c.out, cmd.name, spec, refgen.SignedInJSON(record))
	}
	panic("cli: parseCLIArgs gave the verb " + strconv.Quote(string(cmd.verb)) + ", which cli does not run")
}

func (c siteCLI) spec(name string) (signedinspec.Spec, error) {
	spec, ok := c.specs[name]
	if !ok {
		return signedinspec.Spec{}, fmt.Errorf("no spec %q in reference/%s/pages", name, c.site)
	}
	return spec, nil
}

// a record is written only once it passes check: what fails it (a probe
// that matched nothing, an id) never reaches the repository; its ok line is
// printed once it also decodes as a record
func (c siteCLI) save(name string, spec signedinspec.Spec, raw []byte) (int, error) {
	parsed, err := ojson.Parse(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	file, ok := parsed.(ojson.Object)
	if !ok {
		return 0, fmt.Errorf("%s holds no object", name)
	}
	if err = floats(file); err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	summary, fails := verifyRecord(name, spec, file)
	if len(fails) > 0 {
		return printFails(c.out, name, fails)
	}
	page, err := refgen.SignedInFromJSON(name, file)
	if err != nil {
		return 0, err
	}
	if _, err := fmt.Fprintln(c.out, summary); err != nil {
		return 0, err
	}
	return 0, refgen.AddSignedInPage(c.resultsDir, c.site, page)
}

func script(name string, spec signedinspec.Spec) string {
	return "await " + pageCall(name, spec)
}

func pageCall(name string, spec signedinspec.Spec) string {
	if spec.Tokens != nil {
		return fmt.Sprintf("(%s)(%s, %s)", tokens, stringify(specGiven(spec)), ojson.Marshal(ojson.String(name+".json")))
	}
	return fmt.Sprintf("(%s)(%s)", reader, stringify(specGiven(spec)))
}

// nothing of the account in what was read: no id (six digits or more, not
// a fraction's; a UUID), no address
var (
	uuidOrAddress   = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-|@`)
	uuidPattern     = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	digits          = regexp.MustCompile(`[0-9]+`)
	pathPlaceholder = regexp.MustCompile(`<(app|team)>`)
	longDigits      = regexp.MustCompile(`\d{6,}`)
)

// /(?<![\d.])\d{6,}/ in JavaScript: Go's regexp has no lookbehind; a run of six
// digits or more not after a digit or a point is a maximal run not after a point
func holdsID(input string) bool {
	for _, loc := range digits.FindAllStringIndex(input, -1) {
		if loc[1]-loc[0] >= 6 && (loc[0] == 0 || input[loc[0]-1] != '.') {
			return true
		}
	}
	return false
}

func holdsIDOrAddress(input string) bool { return holdsID(input) || uuidOrAddress.MatchString(input) }

// a JavaScript value as a template literal writes it
func text(val ojson.Value) string {
	switch typed := val.(type) {
	case ojson.String:
		return string(typed)
	case nil:
		return "undefined"
	case ojson.Array:
		parts := make([]string, len(typed))
		for i, elem := range typed {
			parts[i] = text(elem)
		}
		return strings.Join(parts, ",")
	default:
		return stringify(typed)
	}
}

func verifyRecord(name string, spec signedinspec.Spec, file ojson.Object) (string, []string) {
	var result ojson.Object
	for _, member := range file {
		if member.Key != "sha256" {
			result = append(result, member)
		}
	}
	same := func(left, right ojson.Value) bool { return stringify(left) == stringify(right) }
	kind, readerName, readerSource, read := "probes", "READER", reader, result.Get("probes")
	if spec.Tokens != nil {
		kind, readerName, readerSource, read = "tokens", "TOKENS", tokens, result.Get("tokens")
	}
	var fails []string
	if !same(digest(canonical(result)), file.Get("sha256")) {
		fails = append(fails, "the result is not what the page handed back (its digest differs)")
	}
	if !same(result.Get("probesDigest"), digest(canonical(specGiven(spec)))) {
		fails = append(fails, fmt.Sprintf("the page was given other %s than pages/%s's", kind, name))
	}
	if !same(result.Get("readerDigest"), digest(readerSource)) {
		fails = append(fails, "the page ran another reader than "+readerName)
	}
	if readPath := text(result.Get("path")); readPath != spec.Path {
		fails = append(fails, fmt.Sprintf("read on %s, not %s", readPath, spec.Path))
	}
	entries, ok := read.(ojson.Object)
	if !ok {
		fails = append(fails, kind+" is not an object")
	}
	for _, member := range entries {
		if _, null := member.Value.(ojson.Null); null || member.Value == ojson.String("") {
			fails = append(fails, member.Key+" matched nothing")
		}
	}
	if spec.Tokens != nil {
		for _, prefix := range spec.Tokens.Prefixes {
			if !slices.ContainsFunc(entries, func(member ojson.Member) bool { return strings.HasPrefix(member.Key, prefix) }) {
				fails = append(fails, "no token begins "+prefix)
			}
		}
	}
	window, _ := result.Get("window").(ojson.Array)
	if len(window) == 0 || text(window[0]) != strconv.Itoa(spec.Width) {
		fails = append(fails, fmt.Sprintf("read in a window %s, not pages/%s's %d wide", text(window), name, spec.Width))
	}
	if holdsIDOrAddress(text(result.Get("path")) + stringify(read)) {
		fails = append(fails, "it holds what may be the account's: an id or an address")
	}
	if len(fails) > 0 {
		return "", fails
	}
	sizes := make([]string, len(window))
	for i, dim := range window {
		sizes[i] = text(dim)
	}
	summary := fmt.Sprintf("ok %s: %d %s, %s, %s, %s, %s", name, len(entries), kind, text(result.Get("path")), text(result.Get("browser")), strings.Join(sizes, " x "), text(result.Get("date")))
	return summary, nil
}

func printVerdict(out io.Writer, name string, spec signedinspec.Spec, file ojson.Object) (int, error) {
	summary, fails := verifyRecord(name, spec, file)
	if len(fails) > 0 {
		return printFails(out, name, fails)
	}
	_, err := fmt.Fprintln(out, summary)
	return 0, err
}

func printFails(out io.Writer, name string, fails []string) (int, error) {
	for _, fail := range fails {
		if _, err := fmt.Fprintf(out, "FAIL %s: %s\n", name, fail); err != nil {
			return 0, err
		}
	}
	return 1, nil
}

func (c siteCLI) substitutePath(specPath string, ids map[string]string) (string, error) {
	var missing error
	resolved := pathPlaceholder.ReplaceAllStringFunc(specPath, func(match string) string {
		key := match[1 : len(match)-1]
		if ids[key] == "" && missing == nil {
			missing = fmt.Errorf("%s has no %s.%s for %s", c.idsFile(), c.site, key, specPath)
		}
		return ids[key]
	})
	if missing != nil {
		return "", missing
	}
	return resolved, nil
}

func maskPathIDs(path string) string {
	masked := uuidPattern.ReplaceAllString(path, "<team>")
	return longDigits.ReplaceAllString(masked, "<app>")
}

// sentPage is where a spec's page was sent: specPath is the spec's Path, path the same with its ids filled in,
// which no message names
type sentPage struct {
	name, specPath, path string
}

func (c siteCLI) checkPageURL(sent sentPage, pageURL string) error {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return err
	}
	if parsed.EscapedPath() != sent.path {
		return fmt.Errorf("%s: not on %s (sent to %s%s): sign in again (go run ./reference/%s --login)", sent.name, sent.specPath, parsed.Host, maskPathIDs(parsed.EscapedPath()), c.site)
	}
	return nil
}

func unwrapReaderOutput(name string, raw []byte) ([]byte, error) {
	got, err := ojson.Parse(raw)
	if err != nil {
		return nil, err
	}
	handed, ok := got.(ojson.Object)
	if !ok {
		return nil, fmt.Errorf("%s: reader output is not an object", name)
	}
	result, ok := handed.Get("result").(ojson.Object)
	if !ok {
		return nil, fmt.Errorf("%s: reader output has no result object", name)
	}
	sum := handed.Get("sha256")
	if sum == nil {
		return nil, fmt.Errorf("%s: reader output has no sha256", name)
	}
	return append(ojson.Marshal(result.With(ojson.Member{Key: "sha256", Value: sum})), '\n'), nil
}

// Apple's session cookies have no expiry and Chrome drops them on quit, so --login saves them to cookies.json and each launch restores them.
func (c siteCLI) chrome(width int, cookies []playwright.OptionalCookie) (*playwright.Playwright, playwright.BrowserContext, error) {
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, nil, fmt.Errorf("playwright: %w", err)
	}
	context, err := driver.Chromium.LaunchPersistentContext(c.profileDir, playwright.BrowserTypeLaunchPersistentContextOptions{
		Channel:           playwright.String("chrome"),
		Headless:          playwright.Bool(false),
		Viewport:          &playwright.Size{Width: width, Height: 907},
		DeviceScaleFactor: playwright.Float(2),
	})
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("launch chrome: %w", err), driver.Stop())
	}
	if err := context.AddCookies(cookies); err != nil {
		context.Close()
		return nil, nil, errors.Join(fmt.Errorf("add cookies: %w", err), driver.Stop())
	}
	return driver, context, nil
}

func (c siteCLI) cookies() ([]playwright.OptionalCookie, error) {
	cookiesPath := c.cookiesFile()
	raw, err := os.ReadFile(cookiesPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cookies []playwright.OptionalCookie
	if err := json.Unmarshal(raw, &cookies); err != nil {
		return nil, fmt.Errorf("%s: %w", cookiesPath, err)
	}
	return cookies, nil
}

func firstPage(context playwright.BrowserContext) (playwright.Page, error) {
	if pages := context.Pages(); len(pages) > 0 {
		return pages[0], nil
	}
	return context.NewPage()
}

func (c siteCLI) login(cookies []playwright.OptionalCookie) (err error) {
	pw, context, err := c.chrome(loginWidth, cookies)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, pw.Stop()) }()
	page, err := firstPage(context)
	if err != nil {
		return err
	}
	if _, err := page.Goto(c.origin); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(c.out, "sign in to %s in the window, then quit Chrome\n", c.origin); err != nil {
		return err
	}
	closed := make(chan struct{})
	context.OnClose(func(playwright.BrowserContext) { close(closed) })
	cookiesPath := c.cookiesFile()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if keepErr := keepCookies(context.Cookies, cookiesPath); keepErr != nil {
				if _, err := fmt.Fprintln(c.errOut, "keep cookies:", keepErr); err != nil {
					return err
				}
			}
		case <-closed:
			return nil
		}
	}
}

// called every 5s while --login's window is open, because closing a macOS Chrome
// window leaves the process alive without triggering close.
func keepCookies(read func(urls ...string) ([]playwright.Cookie, error), cookiesPath string) error {
	cookies, err := read()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return os.WriteFile(cookiesPath, raw, 0o600)
}

func (c siteCLI) ids() (map[string]string, error) {
	idsPath := c.idsFile()
	raw, err := os.ReadFile(idsPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all map[string]map[string]string
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("%s: %w", idsPath, err)
	}
	return all[c.site], nil
}

func (c siteCLI) run(name string, spec signedinspec.Spec, cookies []playwright.OptionalCookie, ids map[string]string) (out []byte, err error) {
	resolvedPath, err := c.substitutePath(spec.Path, ids)
	if err != nil {
		return nil, err
	}
	pw, context, err := c.chrome(spec.Width, cookies)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, pw.Stop()) }()
	defer context.Close()
	page, err := firstPage(context)
	if err != nil {
		return nil, err
	}
	if _, err = page.Goto(c.origin+resolvedPath, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateLoad, Timeout: playwright.Float(120000)}); err != nil {
		return nil, err
	}
	// App Store Connect renders its body via script ~2s after load.
	if _, err = page.WaitForFunction("() => document.body.innerText.trim().length > 0", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(60000)}); err != nil {
		return nil, err
	}
	page.WaitForTimeout(textSettles)
	// the sign-in redirect can come after the load; nothing is written then.
	// The message names the spec's path, never the ids
	if err = c.checkPageURL(sentPage{name: name, specPath: spec.Path, path: resolvedPath}, page.URL()); err != nil {
		return nil, err
	}
	if spec.Click != "" {
		if err = page.Click(spec.Click); err != nil {
			return nil, err
		}
		page.WaitForTimeout(1500)
	}
	if spec.Hover != "" {
		if err = page.Hover(spec.Hover); err != nil {
			return nil, err
		}
		page.WaitForTimeout(800)
	}
	if spec.Tokens != nil {
		download, downloadErr := page.ExpectDownload(func() error {
			_, evalErr := page.Evaluate(pageCall(name, spec))
			return evalErr
		})
		if downloadErr != nil {
			return nil, downloadErr
		}
		file, pathErr := download.Path()
		if pathErr != nil {
			return nil, pathErr
		}
		if out, err = os.ReadFile(file); err != nil {
			return nil, err
		}
		return out, nil
	}
	// the page's own JSON.stringify of what the reader handed back, so
	// the record keeps its keys' order
	rawVal, err := page.Evaluate(pageCall(name, spec) + ".then((v) => JSON.stringify(v))")
	if err != nil {
		return nil, err
	}
	jsonText, ok := rawVal.(string)
	if !ok {
		return nil, fmt.Errorf("%s: the reader gave %T", name, rawVal)
	}
	return unwrapReaderOutput(name, []byte(jsonText))
}
