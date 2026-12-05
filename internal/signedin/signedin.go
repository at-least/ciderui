// Package signedin implements the CLI for reading Apple's signed-in reference sites
// using a shared Chrome profile and ids.json stored outside the repository so no account IDs are committed.
//
//	go run ./reference/<site> --login          sign in via Chrome
//	go run ./reference/<site> --run <spec>     read and save via Playwright
//	go run ./reference/<site> <spec>           print in-page script
//	go run ./reference/<site> --save <spec> <file>
//	go run ./reference/<site> --check <spec>
package signedin

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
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

func probeJSON(p signedinspec.Probe) ojson.Object {
	out := ojson.Object{{Key: "name", Value: ojson.String(p.Name)}}
	add := func(key string, value ojson.Value) { out = append(out, ojson.Member{Key: key, Value: value}) }
	if p.Shadow != "" {
		add("shadow", ojson.String(p.Shadow))
	}
	add("select", ojson.String(p.Select))
	if p.Text != "" {
		add("text", ojson.String(p.Text))
	}
	if p.Nth != 0 {
		add("nth", ojson.Float(float64(p.Nth)))
	}
	if p.Up != 0 {
		add("up", ojson.Float(float64(p.Up)))
	}
	if p.Unseen {
		add("unseen", ojson.Bool(true))
	}
	if p.Pseudo != "" {
		add("pseudo", ojson.String(p.Pseudo))
	}
	add("props", stringArray(p.Props))
	if p.Box {
		add("box", ojson.Bool(true))
	}
	return out
}

func tokenSpecJSON(spec signedinspec.TokenSpec) ojson.Object {
	return ojson.Object{
		{Key: "prefixes", Value: stringArray(spec.Prefixes)},
		{Key: "exclude", Value: stringArray(spec.Exclude)},
	}
}

// @invariant: the reader's argument and what its digest is of: the probes, or the
// token spec
func specGiven(spec signedinspec.Spec) ojson.Value {
	if spec.Tokens != nil {
		return tokenSpecJSON(*spec.Tokens)
	}
	probes := make(ojson.Array, 0, len(spec.Probes))
	for _, item := range spec.Probes {
		probes = append(probes, probeJSON(item))
	}
	return probes
}

func stringArray(values []string) ojson.Array {
	out := make(ojson.Array, 0, len(values))
	for _, value := range values {
		out = append(out, ojson.String(value))
	}
	return out
}

// @invariant: JSON.stringify(val) with no indent; panics if val holds a
// non-UTF-8 string or an ojson.Number that is not a number
func stringify(val ojson.Value) string {
	var buf bytes.Buffer
	writeJSON(&buf, val, false)
	return buf.String()
}

// @invariant: JSON.stringify(val) with no indent and each object's keys sorted
// in UTF-16 order, matching the in-page reader's canon() so digests match byte
// for byte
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
		// @invariant: a number as JavaScript writes the one it parsed, whatever the
		// file's literal
		num, err := strconv.ParseFloat(string(typed), 64)
		if err != nil {
			panic(fmt.Sprintf("signedin: %q is no number", typed))
		}
		buf.WriteString(string(ojson.Float(num)))
	default:
		buf.Write(ojson.Marshal(typed))
	}
}

// @external: Array.prototype.sort's default order: UTF-16 code units, which differs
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

// @invariant: matches the in-page reader's sha(): SHA-256 bytes as JSON numbers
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
}

func (c siteCLI) idsFile() string     { return filepath.Join(c.profileDir, "ids.json") }
func (c siteCLI) cookiesFile() string { return filepath.Join(c.profileDir, "cookies.json") }

// CLI is the command line over reference/<site>'s specs and its records (results/
// pages.go's Pages), so every signed-in site is read and checked by the one reader.
// resultsDir is reference/<site>/results, where --run and --save write a record.
// origin is the site's. It returns the process exit code.
func CLI(site, origin string, specs map[string]signedinspec.Spec, records map[string]reference.SignedInPage) int {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	runner := siteCLI{
		site:       site,
		origin:     origin,
		profileDir: filepath.Join(homeDir, "Library", "Application Support", "ciderui-signed-in"),
		resultsDir: filepath.Join(kit.Root, "reference", site, "results"),
		specs:      specs,
		records:    records,
	}
	status, err := runner.cli(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return status
}

type cliCommand struct {
	flag string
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
		return cliCommand{flag: "--login"}, nil
	case "--check", "--run":
		if len(args) != 2 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s %s <spec>", site, args[0])
		}
		return cliCommand{flag: args[0], name: args[1]}, nil
	case "--save":
		if len(args) != 3 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s --save <spec> <file>", site)
		}
		return cliCommand{flag: "--save", name: args[1], file: args[2]}, nil
	default:
		if len(args) != 1 {
			return cliCommand{}, fmt.Errorf("usage: go run ./reference/%s <spec>", site)
		}
		return cliCommand{name: args[0]}, nil
	}
}

func (c siteCLI) cli(args []string) (int, error) {
	cmd, err := parseCLIArgs(c.site, args)
	if err != nil {
		return 0, err
	}
	if cmd.flag == "--login" {
		cookies, err := c.cookies()
		if err != nil {
			return 0, err
		}
		return 0, c.login(cookies)
	}
	spec, ok := c.specs[cmd.name]
	if !ok {
		return 0, fmt.Errorf("no spec %q in reference/%s/pages", cmd.name, c.site)
	}
	switch cmd.flag {
	case "--run":
		cookies, err := c.cookies()
		if err != nil {
			return 0, err
		}
		raw, err := c.run(cmd.name, spec, cookies)
		if err != nil {
			return 0, err
		}
		return c.save(cmd.name, spec, raw)
	case "--save":
		raw, err := os.ReadFile(cmd.file)
		if err != nil {
			return 0, err
		}
		return c.save(cmd.name, spec, raw)
	case "":
		fmt.Println(script(cmd.name, spec))
		return 0, nil
	}
	record, ok := c.records[cmd.name]
	if !ok {
		return 0, fmt.Errorf("no record %q in reference/%s/results", cmd.name, c.site)
	}
	return check(cmd.name, spec, refgen.SignedInJSON(record)), nil
}

// @invariant: a record is written only once it passes check: what fails it (a probe
// that matched nothing, an id) never reaches the repository
func (c siteCLI) save(name string, spec signedinspec.Spec, raw []byte) (int, error) {
	parsed, err := ojson.Parse(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	file, ok := parsed.(ojson.Object)
	if !ok {
		return 0, fmt.Errorf("%s holds no object", name)
	}
	if status := check(name, spec, file); status != 0 {
		return status, nil
	}
	page, err := refgen.SignedInFromJSON(name, file)
	if err != nil {
		return 0, err
	}
	return 0, refgen.WriteSignedIn(c.resultsDir, c.site, page)
}

// @invariant: the script the page runs: its reader called with the spec's own
func script(name string, spec signedinspec.Spec) string {
	if spec.Tokens != nil {
		return fmt.Sprintf("await (%s)(%s, %s)", tokens, stringify(specGiven(spec)), ojson.Marshal(ojson.String(name+".json")))
	}
	return fmt.Sprintf("await (%s)(%s)", reader, stringify(specGiven(spec)))
}

// @invariant: nothing of the account in what was read: no id (six digits or more, not
// a fraction's; a UUID), no address
var (
	uuidOrAddress   = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-|@`)
	uuidPattern     = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	digits          = regexp.MustCompile(`[0-9]+`)
	pathPlaceholder = regexp.MustCompile(`<(app|team)>`)
	longDigits      = regexp.MustCompile(`\d{6,}`)
)

// @trap: /(?<![\d.])\d{6,}/ in JavaScript: Go's regexp has no lookbehind; a run of six
// digits or more not after a digit or a point is a maximal run not after a point
func holdsID(input string) bool {
	for _, loc := range digits.FindAllStringIndex(input, -1) {
		if loc[1]-loc[0] >= 6 && (loc[0] == 0 || input[loc[0]-1] != '.') {
			return true
		}
	}
	return false
}

func hasPrivateData(input string) bool { return holdsID(input) || uuidOrAddress.MatchString(input) }

// @invariant: a JavaScript value as a template literal writes it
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

// @invariant: file is the record as the page handed it back, its result's members and
// sha256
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
	if hasPrivateData(text(result.Get("path")) + stringify(read)) {
		fails = append(fails, "it holds what may be the account's: an id or an address")
	}
	if len(fails) > 0 {
		return "", fails
	}
	window, _ := result.Get("window").(ojson.Array)
	sizes := make([]string, len(window))
	for i, dim := range window {
		sizes[i] = text(dim)
	}
	summary := fmt.Sprintf("ok %s: %d %s, %s, %s, %s, %s", name, len(entries), kind, text(result.Get("path")), text(result.Get("browser")), strings.Join(sizes, " x "), text(result.Get("date")))
	return summary, nil
}

func check(name string, spec signedinspec.Spec, file ojson.Object) int {
	summary, fails := verifyRecord(name, spec, file)
	if len(fails) > 0 {
		for _, fail := range fails {
			fmt.Printf("FAIL %s: %s\n", name, fail)
		}
		return 1
	}
	fmt.Println(summary)
	return 0
}

func substitutePath(specPath, site, idsPath string, ids map[string]string) (string, error) {
	var missing error
	resolved := pathPlaceholder.ReplaceAllStringFunc(specPath, func(match string) string {
		key := match[1 : len(match)-1]
		if ids[key] == "" && missing == nil {
			missing = fmt.Errorf("%s has no %s.%s for %s", idsPath, site, key, specPath)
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

func checkPageURL(pageURL, expectedPath, specPath, name, site string) error {
	parsed, err := url.Parse(pageURL)
	if err != nil {
		return err
	}
	if parsed.EscapedPath() != expectedPath {
		return fmt.Errorf("%s: not on %s (sent to %s%s): sign in again (go run ./reference/%s --login)", name, specPath, parsed.Host, maskPathIDs(parsed.EscapedPath()), site)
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
	return append(ojson.Marshal(result.With(ojson.Member{Key: "sha256", Value: handed.Get("sha256")})), '\n'), nil
}

// @external: Apple's session cookies have no expiry and Chrome drops them on quit, so --login saves them to cookies.json and each launch restores them.
// cookies is what the file held; none before the first --login.
func (c siteCLI) chrome(cookies []playwright.OptionalCookie) (*playwright.Playwright, playwright.BrowserContext, error) {
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, nil, fmt.Errorf("playwright: %w", err)
	}
	context, err := driver.Chromium.LaunchPersistentContext(c.profileDir, playwright.BrowserTypeLaunchPersistentContextOptions{
		Channel:           playwright.String("chrome"),
		Headless:          playwright.Bool(false),
		Viewport:          &playwright.Size{Width: 1920, Height: 907},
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
	pw, context, err := c.chrome(cookies)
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
	fmt.Printf("sign in to %s in the window, then quit Chrome\n", c.origin)
	closed := make(chan struct{})
	context.OnClose(func(playwright.BrowserContext) { close(closed) })
	cookiesPath := c.cookiesFile()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if keepErr := keepCookies(context.Cookies, cookiesPath); keepErr != nil {
				fmt.Fprintln(os.Stderr, "keep cookies:", keepErr)
			}
		case <-closed:
			return nil
		}
	}
}

// @external: called every 5s while --login's window is open, because closing a macOS Chrome
// window leaves the process alive without triggering close.
// @invariant: each failure is returned for login to print: a silent one leaves the next run
// signed out with no cause shown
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

func (c siteCLI) run(name string, spec signedinspec.Spec, cookies []playwright.OptionalCookie) (out []byte, err error) {
	idsPath := c.idsFile()
	ids := map[string]string{}
	if raw, readErr := os.ReadFile(idsPath); readErr == nil {
		var all map[string]map[string]string
		if unmarshalErr := json.Unmarshal(raw, &all); unmarshalErr != nil {
			return nil, fmt.Errorf("%s: %w", idsPath, unmarshalErr)
		}
		if len(all[c.site]) > 0 {
			ids = all[c.site]
		}
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return nil, readErr
	}
	resolvedPath, err := substitutePath(spec.Path, c.site, idsPath, ids)
	if err != nil {
		return nil, err
	}
	wait := spec.Wait
	if wait == 0 {
		wait = 3000
	}
	pw, context, err := c.chrome(cookies)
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
	// @external: App Store Connect renders its body via script ~2s after load.
	if _, err = page.WaitForFunction("() => document.body.innerText.trim().length > 0", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(60000)}); err != nil {
		return nil, err
	}
	page.WaitForTimeout(float64(wait))
	// @external: the sign-in redirect can come after the load; nothing is written then.
	// The message names the spec's path, never the ids
	if err = checkPageURL(page.URL(), resolvedPath, spec.Path, name, c.site); err != nil {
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
			_, evalErr := page.Evaluate(fmt.Sprintf("(%s)(%s, %s)", tokens, stringify(specGiven(spec)), ojson.Marshal(ojson.String(name+".json"))))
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
	// @invariant: the page's own JSON.stringify of what the reader handed back, so
	// the record keeps its keys' order
	rawVal, err := page.Evaluate(fmt.Sprintf("(%s)(%s).then((v) => JSON.stringify(v))", reader, stringify(specGiven(spec))))
	if err != nil {
		return nil, err
	}
	jsonText, ok := rawVal.(string)
	if !ok {
		return nil, fmt.Errorf("%s: the reader gave %T", name, rawVal)
	}
	return unwrapReaderOutput(name, []byte(jsonText))
}
