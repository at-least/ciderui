package signedin

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/internal/refgen"
	"github.com/at-least/ciderui/internal/signedinspec"
	"github.com/mxschmitt/playwright-go"
)

// the text JSON.stringify writes: the keys in their order, a nil member left out, a number as
// JavaScript writes the one it parsed
func TestStringifyWritesJSONStringifysText(t *testing.T) {
	t.Parallel()
	sample := ojson.Object{
		{Key: "b", Value: ojson.Number("1.0")},
		{Key: "drop", Value: nil},
		{Key: "a", Value: ojson.Array{
			ojson.Object{{Key: "k", Value: ojson.Bool(true)}},
			ojson.Number("0.500"),
			ojson.Null{},
		}},
	}
	want := `{"b":1,"a":[{"k":true},0.5,null]}`
	if got := stringify(sample); got != want {
		t.Errorf("stringify(%s) = %q, want %q", ojson.MarshalCompact(sample), got, want)
	}
}

// canonical sorts each object's keys in UTF-16 code units, the in-page reader's canon(): U+10000,
// a surrogate pair, sorts before U+FF00
func TestCanonicalSortsKeysAsUTF16Units(t *testing.T) {
	t.Parallel()
	sample := ojson.Object{
		{Key: "b", Value: ojson.Number("1.0")},
		{Key: "a", Value: ojson.Object{
			{Key: "＀", Value: ojson.Bool(true)},
			{Key: "\U00010000", Value: ojson.Bool(false)},
		}},
	}
	want := `{"a":{"` + "\U00010000" + `":false,"` + "＀" + `":true},"b":1}`
	if got := canonical(sample); got != want {
		t.Errorf("canonical(%s) = %q, want %q", ojson.MarshalCompact(sample), got, want)
	}
}

// digest is SHA-256's bytes as JSON numbers, the in-page reader's sha()
func TestDigestIsSHA256AsNumbers(t *testing.T) {
	t.Parallel()
	input := `{"path":"/apps/<app>"}`
	got := digest(input)
	sum := sha256.Sum256([]byte(input))
	if len(got) != len(sum) {
		t.Fatalf("len(digest(%q)) = %d, want %d", input, len(got), len(sum))
	}
	for i, wantByte := range sum {
		if want := ojson.Float(float64(wantByte)); got[i] != want {
			t.Errorf("digest(%q)[%d] = %v, want %v", input, i, got[i], want)
		}
	}
}

// the reader's argument: each member a probe has, in their order
func TestProbeJSONWritesEachMemberAProbeHas(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		probe signedinspec.Probe
		want  string
	}{
		{name: "a name and a selector alone", probe: signedinspec.Probe{Name: "title", Select: "h1"}, want: `[{"name":"title","select":"h1","props":[]}]`},
		{name: "everything", probe: signedinspec.Probe{Name: "tab", Shadow: "amp-nav", Select: "a", Text: "Apps", Nth: 2, Up: 1, Unseen: true, Pseudo: "::before", Props: []string{"color"}, Box: true}, want: `[{"name":"tab","shadow":"amp-nav","select":"a","text":"Apps","nth":2,"up":1,"unseen":true,"pseudo":"::before","props":["color"],"box":true}]`},
	}
	for _, tc := range cases {
		spec := signedinspec.Spec{Probes: []signedinspec.Probe{tc.probe}}
		if got := stringify(specGiven(spec)); got != tc.want {
			t.Errorf("%s: the reader's argument = %s, want %s", tc.name, got, tc.want)
		}
	}
}

// a spec with tokens gives the token spec, its exclude list an array where none was named: a spec reading
// both probes and tokens never reaches the reader (TestCLIFailsASpecThatReadsProbesAndTokens)
func TestSpecGivenGivesTheTokensForATokensSpec(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		tokens *signedinspec.Tokens
		want   string
	}{
		{name: "a prefix and excludes", tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-"}, Exclude: []string{"legacy"}}, want: `{"prefixes":["--tb-"],"exclude":["legacy"]}`},
		{name: "no exclude named", tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-"}}, want: `{"prefixes":["--tb-"],"exclude":[]}`},
	} {
		if got := stringify(specGiven(signedinspec.Spec{Tokens: tc.tokens})); got != tc.want {
			t.Errorf("a tokens spec's argument (%s) = %s, want %s", tc.name, got, tc.want)
		}
	}
}

// the script the page runs is the reader called with the spec's own argument, the tokens reader
// with the download's name too
func TestScriptCallsTheReaderWithTheSpecsArgument(t *testing.T) {
	t.Parallel()
	probes := signedinspec.Spec{Probes: []signedinspec.Probe{{Name: "btn", Select: "button", Props: []string{"color"}}}}
	if got, want := script("button", probes), "await ("+reader+`)([{"name":"btn","select":"button","props":["color"]}])`; got != want {
		t.Errorf("script(button, a probes spec) = %q..., want %q...", got[:60], want[:60])
	}
	tokensSpec := signedinspec.Spec{Tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-"}, Exclude: []string{}}}
	if got, want := script("tokens", tokensSpec), "await ("+tokens+`)({"prefixes":["--tb-"],"exclude":[]}, "tokens.json")`; got != want {
		t.Errorf("script(tokens, a tokens spec) = %q..., want %q...", got[:60], want[:60])
	}
}

// a value as a template literal writes it: a string as itself, undefined for none, an array joined
// by commas
func TestTextWritesAValueAsATemplateLiteralDoes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		value ojson.Value
		want  string
	}{
		{name: "a string", value: ojson.String("/apps/<app>"), want: "/apps/<app>"},
		{name: "none, which a template literal writes undefined", value: nil, want: "undefined"},
		{name: "an array, joined by commas", value: ojson.Array{ojson.Float(1920), ojson.Float(907), ojson.Float(2)}, want: "1920,907,2"},
		{name: "a number", value: ojson.Number("1.50"), want: "1.5"},
	}
	for _, tc := range cases {
		if got := text(tc.value); got != tc.want {
			t.Errorf("text(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestParseCLIArgs(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name string
		args []string
		want cliCommand
	}{
		{name: "login", args: []string{"--login"}, want: cliCommand{flag: "--login"}},
		{name: "check", args: []string{"--check", "button"}, want: cliCommand{flag: "--check", name: "button"}},
		{name: "run", args: []string{"--run", "head"}, want: cliCommand{flag: "--run", name: "head"}},
		{name: "save", args: []string{"--save", "tokens", "tokens.json"}, want: cliCommand{flag: "--save", name: "tokens", file: "tokens.json"}},
		{name: "print script", args: []string{"apps"}, want: cliCommand{name: "apps"}},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseCLIArgs("asc", tc.args)
			if err != nil {
				t.Fatalf("parseCLIArgs(%q) unexpected error: %v", tc.args, err)
			}
			if got != tc.want {
				t.Errorf("parseCLIArgs(%q) = %+v, want %+v", tc.args, got, tc.want)
			}
		})
	}

	invalidCases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "empty", args: nil, wantErr: "usage: go run ./reference/asc --login | --run <spec> | <spec> | --save <spec> <file> | --check <spec>"},
		{name: "login extra arg", args: []string{"--login", "extra"}, wantErr: "usage: go run ./reference/asc --login"},
		{name: "check missing spec", args: []string{"--check"}, wantErr: "usage: go run ./reference/asc --check <spec>"},
		{name: "check extra arg", args: []string{"--check", "button", "extra"}, wantErr: "usage: go run ./reference/asc --check <spec>"},
		{name: "run missing spec", args: []string{"--run"}, wantErr: "usage: go run ./reference/asc --run <spec>"},
		{name: "run extra arg", args: []string{"--run", "head", "extra"}, wantErr: "usage: go run ./reference/asc --run <spec>"},
		{name: "save missing file", args: []string{"--save", "tokens"}, wantErr: "usage: go run ./reference/asc --save <spec> <file>"},
		{name: "save extra arg", args: []string{"--save", "tokens", "a.json", "extra"}, wantErr: "usage: go run ./reference/asc --save <spec> <file>"},
		{name: "spec extra arg", args: []string{"apps", "extra"}, wantErr: "usage: go run ./reference/asc <spec>"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseCLIArgs("asc", tc.args)
			if err == nil || err.Error() != tc.wantErr || got != (cliCommand{}) {
				t.Errorf("parseCLIArgs(%q) = (%+v, %v), want no command and the usage %q", tc.args, got, err, tc.wantErr)
			}
		})
	}
}

func TestSubstitutePath(t *testing.T) {
	t.Parallel()

	ids := map[string]string{
		"app":  "1234567890",
		"team": "11111111-2222-3333-4444-555555555555",
	}

	cases := []struct {
		name    string
		path    string
		ids     map[string]string
		want    string
		wantErr string
	}{
		{name: "no placeholders", path: "/apps", ids: nil, want: "/apps"},
		{name: "app placeholder", path: "/apps/<app>/overview", ids: ids, want: "/apps/1234567890/overview"},
		{name: "team and app", path: "/teams/<team>/apps/<app>", ids: ids, want: "/teams/11111111-2222-3333-4444-555555555555/apps/1234567890"},
		{name: "missing app", path: "/apps/<app>/overview", ids: map[string]string{}, wantErr: "ids.json has no asc.app for /apps/<app>/overview"},
		{name: "missing team", path: "/teams/<team>", ids: map[string]string{"app": "123456"}, wantErr: "ids.json has no asc.team for /teams/<team>"},
		{name: "the first missing of two is named", path: "/teams/<team>/apps/<app>", ids: map[string]string{}, wantErr: "ids.json has no asc.team for /teams/<team>/apps/<app>"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := substitutePath(tc.path, "asc", "ids.json", tc.ids)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("substitutePath(%q) error = %v, want %q", tc.path, err, tc.wantErr)
				}
				if got != "" {
					t.Errorf("substitutePath(%q) = %q with an error, want nothing", tc.path, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("substitutePath(%q) unexpected error: %v", tc.path, err)
			}
			if got != tc.want {
				t.Errorf("substitutePath(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

// the message to the user names no id: a team's UUID and an app's digits become their placeholders
func TestMaskPathIDsHidesTheTeamsAndAppsIDs(t *testing.T) {
	t.Parallel()
	got := maskPathIDs("/teams/11111111-2222-3333-4444-555555555555/apps/6443829102/v12345")
	if want := "/teams/<team>/apps/<app>/v12345"; got != want {
		t.Errorf("maskPathIDs(...) = %q, want %q", got, want)
	}
}

func TestCheckPageURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		url     string
		wantErr string
	}{
		{name: "on the path resolved", url: "https://appstoreconnect.apple.com/apps/6443829102/overview"},
		{name: "sent to the sign-in page, its ids masked", url: "https://idmsa.apple.com/auth/12345678/11111111-2222-3333-4444-555555555555", wantErr: "overview: not on /apps/<app>/overview (sent to idmsa.apple.com/auth/<app>/<team>): sign in again (go run ./reference/asc --login)"},
		{name: "another host on the same path", url: "https://example.com/apps/6443829102/overview"},
	}
	for _, tc := range cases {
		err := checkPageURL(tc.url, "/apps/6443829102/overview", "/apps/<app>/overview", "overview", "asc")
		if got, want := errText(err), tc.wantErr; got != want {
			t.Errorf("%s: checkPageURL(%q) error = %q, want %q", tc.name, tc.url, got, want)
		}
	}
}

// a URL that does not parse is the error, not a message of this package's
func TestCheckPageURLRefusesAURLThatDoesNotParse(t *testing.T) {
	t.Parallel()
	if err := checkPageURL("://bad-url", "/apps", "/apps", "apps", "asc"); err == nil {
		t.Error("checkPageURL(://bad-url) = nil, want an error")
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestHoldsIDOrAddress(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "clean styles", input: `/apps/<app>{"font-size":"14px","line-height":"1.428571"}`, want: false},
		{name: "five digits allowed", input: `height: 12345px`, want: false},
		{name: "six digits flagged", input: `/apps/123456`, want: true},
		{name: "seven digits flagged", input: `/apps/1234567`, want: true},
		{name: "a uuid of letters and digits, none six in a row, flagged", input: `abcdefab-cdef-abcd-efab-cdefabcdefab`, want: true},
		{name: "six digits after a point are a fraction's", input: `line-height: 1.428571`, want: false},
		{name: "uuid flagged", input: `11111111-2222-3333-4444-555555555555`, want: true},
		{name: "email flagged", input: `owner@example.com`, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := holdsIDOrAddress(tc.input); got != tc.want {
				t.Errorf("holdsIDOrAddress(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// a record whose probes are no object fails, saying so: nothing can be counted or read of them
func TestVerifyRecordFailsARecordWhoseProbesAreNoObject(t *testing.T) {
	t.Parallel()
	_, fails := verifyRecord("overview", probeSpec, buildSignedRecord(probeSpec, probeSpec.Path, "probes", ojson.Array{ojson.String("title")}, reader))
	want := []string{"probes is not an object"}
	if !slices.Equal(fails, want) {
		t.Errorf("verifyRecord(a record whose probes are a list) fails = %q, want %q", fails, want)
	}
}

// a record as the reader hands a probes page back: every probe one, in a 1920x907 window at 2x,
// read on the spec's path by the reader
func buildSignedRecord(spec signedinspec.Spec, path string, payloadKey string, payload ojson.Value, readerSrc string) ojson.Object {
	result := ojson.Object{
		{Key: "path", Value: ojson.String(path)},
		{Key: "window", Value: ojson.Array{ojson.Float(1920), ojson.Float(907), ojson.Float(2)}},
		{Key: "browser", Value: ojson.String("Chrome/154.0.0.0")},
		{Key: "date", Value: ojson.String("2026-10-24T03:56:03.339Z")},
		{Key: payloadKey, Value: payload},
		{Key: "probesDigest", Value: digest(canonical(specGiven(spec)))},
		{Key: "readerDigest", Value: digest(readerSrc)},
	}
	return result.With(ojson.Member{Key: "sha256", Value: digest(canonical(result))})
}

// one probe on App Store Connect's overview page, and what the reader read of it
var (
	probeSpec = signedinspec.Spec{
		Path: "/apps/<app>/overview",
		Probes: []signedinspec.Probe{
			{Name: "title", Select: "h1", Props: []string{"font-size"}, Box: true},
		},
	}
	validProbes = ojson.Object{
		{Key: "title", Value: ojson.Object{
			{Key: "html", Value: ojson.String("h1")},
			{Key: "styles", Value: ojson.Object{{Key: "font-size", Value: ojson.String("24px")}}},
		}},
	}
)

// a record the page handed back for the spec's own probes passes, and its summary names the count,
// the kind, the path, the browser, the window and the date
func TestVerifyRecordPassesAProbesRecordThePageHandedBack(t *testing.T) {
	t.Parallel()
	summary, fails := verifyRecord("overview", probeSpec, buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader))
	if len(fails) != 0 {
		t.Fatalf("verifyRecord(valid) fails = %q, want none", fails)
	}
	want := "ok overview: 1 probes, /apps/<app>/overview, Chrome/154.0.0.0, 1920 x 907 x 2, 2026-10-24T03:56:03.339Z"
	if summary != want {
		t.Errorf("verifyRecord(valid) summary = %q, want %q", summary, want)
	}
}

// a tokens record passes for the spec's own token spec
func TestVerifyRecordPassesATokensRecordThePageHandedBack(t *testing.T) {
	t.Parallel()
	spec := signedinspec.Spec{Path: "/apps/<app>/overview", Tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-color-"}}}
	read := ojson.Object{{Key: "--tb-color-bg", Value: ojson.String("rgb(255, 255, 255)")}}
	summary, fails := verifyRecord("tokens", spec, buildSignedRecord(spec, spec.Path, "tokens", read, tokens))
	if len(fails) != 0 {
		t.Fatalf("verifyRecord(valid tokens) fails = %q, want none", fails)
	}
	if want := "ok tokens: 1 tokens, /apps/<app>/overview, Chrome/154.0.0.0, 1920 x 907 x 2, 2026-10-24T03:56:03.339Z"; summary != want {
		t.Errorf("verifyRecord(valid tokens) summary = %q, want %q", summary, want)
	}
}

// a result edited after the page handed it back fails on its digest alone
func TestVerifyRecordFailsAResultWhoseDigestDiffers(t *testing.T) {
	t.Parallel()
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	record = record.With(ojson.Member{Key: "sha256", Value: digest("tampered")})
	_, fails := verifyRecord("overview", probeSpec, record)
	want := []string{"the result is not what the page handed back (its digest differs)"}
	if !slices.Equal(fails, want) {
		t.Errorf("verifyRecord(tampered) fails = %q, want %q", fails, want)
	}
}

// another reader, another path, a probe that matched nothing and the account's own are each
// named, all in one answer
func TestVerifyRecordNamesEachFailOfABadRecord(t *testing.T) {
	t.Parallel()
	badProbes := ojson.Object{
		{Key: "title", Value: ojson.Null{}},
		{Key: "leak", Value: ojson.String("user@example.com")},
	}
	record := buildSignedRecord(probeSpec, "/apps/123456/other", "probes", badProbes, "other-reader")
	_, fails := verifyRecord("overview", probeSpec, record)
	want := []string{
		"the page ran another reader than READER",
		"read on /apps/123456/other, not /apps/<app>/overview",
		"title matched nothing",
		"it holds what may be the account's: an id or an address",
	}
	if !slices.Equal(fails, want) {
		t.Errorf("verifyRecord(bad) fails = %q, want %q", fails, want)
	}
}

// a record read with other probes than the spec's fails naming what was given
func TestVerifyRecordFailsARecordReadWithOtherProbes(t *testing.T) {
	t.Parallel()
	other := probeSpec
	other.Probes = []signedinspec.Probe{{Name: "title", Select: "h2"}}
	_, fails := verifyRecord("overview", probeSpec, buildSignedRecord(other, probeSpec.Path, "probes", validProbes, reader))
	want := []string{"the page was given other probes than pages/overview's"}
	if !slices.Equal(fails, want) {
		t.Errorf("verifyRecord(other probes) fails = %q, want %q", fails, want)
	}
}

// an empty token matched nothing, and a prefix no token begins is named
func TestVerifyRecordFailsAnEmptyTokenAndAPrefixNoTokenBegins(t *testing.T) {
	t.Parallel()
	spec := signedinspec.Spec{Path: "/apps/<app>/overview", Tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-color-", "--tb-font-"}}}
	read := ojson.Object{{Key: "--tb-color-bg", Value: ojson.String("")}}
	_, fails := verifyRecord("tokens", spec, buildSignedRecord(spec, spec.Path, "tokens", read, tokens))
	want := []string{"--tb-color-bg matched nothing", "no token begins --tb-font-"}
	if !slices.Equal(fails, want) {
		t.Errorf("verifyRecord(missing prefix) fails = %q, want %q", fails, want)
	}
}

// the check prints a FAIL line for each fail of a record and returns 1
func TestPrintVerdictPrintsEachFailAndReturnsOne(t *testing.T) {
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	record = record.With(ojson.Member{Key: "sha256", Value: digest("tampered")})
	var status int
	out := stdoutOf(t, func() { status = printVerdict("overview", probeSpec, record) })
	if want := "FAIL overview: the result is not what the page handed back (its digest differs)\n"; status != 1 || out != want {
		t.Errorf("printVerdict(a tampered record) = %d printing %q, want 1 printing %q", status, out, want)
	}
}

// a spec's name alone prints the script the page runs for it
func TestCLIPrintsASpecsScript(t *testing.T) {
	specs := map[string]signedinspec.Spec{"button": probeSpec}
	var status int
	var err error
	out := stdoutOf(t, func() { status, err = (siteCLI{site: "asc", specs: specs}).cli([]string{"button"}) })
	if want := script("button", probeSpec) + "\n"; err != nil || status != 0 || out != want {
		t.Errorf("cli(button) = (%d, %v) printing %d bytes, want (0, nil) printing the spec's script and a newline (%d bytes)", status, err, len(out), len(want))
	}
}

// stdoutOf runs call with the process's standard output caught, and gives what it wrote
func stdoutOf(t *testing.T, call func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	saved := os.Stdout
	os.Stdout = writer
	call()
	os.Stdout = saved
	if closeErr := writer.Close(); closeErr != nil {
		t.Fatalf("close the output's pipe: %v", closeErr)
	}
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read the output: %v", err)
	}
	return string(out)
}

// the reader's output, unwrapped: the result's members and sha256 as an ojson file
func TestUnwrapReaderOutputGivesTheResultWithItsDigest(t *testing.T) {
	t.Parallel()
	got, err := unwrapReaderOutput("apps", []byte(`{"sha256":[1,2,3],"result":{"path":"/apps","probes":{}}}`))
	want := "{\n \"path\": \"/apps\",\n \"probes\": {},\n \"sha256\": [\n  1,\n  2,\n  3\n ]\n}\n"
	if err != nil || string(got) != want {
		t.Errorf("unwrapReaderOutput(the digest before the result) = (%q, %v), want (%q, nil): the result's members, the digest, a newline", got, err, want)
	}
}

// output that is no object, or has no result, is refused naming the spec
func TestUnwrapReaderOutputRefusesOutputWithNoResult(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, raw, wantErr string
	}{
		{name: "an array", raw: `[]`, wantErr: "apps: reader output is not an object"},
		{name: "no result", raw: `{"sha256":[1]}`, wantErr: "apps: reader output has no result object"},
	}
	for _, tc := range cases {
		if got, err := unwrapReaderOutput("apps", []byte(tc.raw)); err == nil || err.Error() != tc.wantErr {
			t.Errorf("%s: unwrapReaderOutput(%s) = (%s, %v), want (nothing, %q)", tc.name, tc.raw, got, err, tc.wantErr)
		}
	}
}

// a record is written only once it passes check: one that fails returns check's status and
// writes nothing into the results
func TestSaveWritesNothingForAFailingRecord(t *testing.T) {
	t.Parallel()
	results := t.TempDir()
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	record = record.With(ojson.Member{Key: "sha256", Value: digest("tampered")})
	status, err := (siteCLI{resultsDir: results}).save("overview", probeSpec, ojson.Marshal(record))
	if err != nil || status != 1 {
		t.Errorf("save(a failing record) = (%d, %v), want (1, nil)", status, err)
	}
	entries, readErr := os.ReadDir(results)
	if readErr != nil {
		t.Fatalf("ReadDir(%s): %v", results, readErr)
	}
	if len(entries) != 0 {
		t.Errorf("save(a failing record) wrote %v, want nothing", entries)
	}
}

// a record that passes is written as results/overview.go and pages.go's entry
func TestSaveWritesTheRecordThatPasses(t *testing.T) {
	t.Parallel()
	results := t.TempDir()
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	status, err := (siteCLI{site: "asc", resultsDir: results}).save("overview", probeSpec, ojson.Marshal(record))
	if err != nil || status != 0 {
		t.Fatalf("save(a passing record) = (%d, %v), want (0, nil)", status, err)
	}
	for _, file := range []string{"overview.go", "pages.go"} {
		if data := string(readFile(t, filepath.Join(results, file))); !strings.Contains(data, `"overview"`) {
			t.Errorf("save wrote %s without the record's name:\n%s", file, data)
		}
	}
}

// what is no JSON, or no object, is refused naming the spec
func TestSaveRefusesWhatIsNoRecord(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, raw, wantErr string
	}{
		{name: "torn JSON", raw: `{"path":`, wantErr: "overview: "},
		{name: "an array", raw: `[]`, wantErr: "overview holds no object"},
	}
	for _, tc := range cases {
		if status, err := (siteCLI{resultsDir: t.TempDir()}).save("overview", probeSpec, []byte(tc.raw)); err == nil || !strings.HasPrefix(err.Error(), tc.wantErr) || status != 0 {
			t.Errorf("%s: save(%s) = (%d, %v), want (0, an error starting %q)", tc.name, tc.raw, status, err, tc.wantErr)
		}
	}
}

// --save reads the file and writes the record in it, as --run would have
func TestCLISaveWritesTheRecordInTheFile(t *testing.T) {
	t.Parallel()
	results := t.TempDir()
	file := filepath.Join(t.TempDir(), "button.json")
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	if writeErr := os.WriteFile(file, ojson.Marshal(record), 0o644); writeErr != nil {
		t.Fatalf("WriteFile(%s): %v", file, writeErr)
	}
	specs := map[string]signedinspec.Spec{"button": probeSpec}
	status, err := (siteCLI{site: "asc", specs: specs, resultsDir: results}).cli([]string{"--save", "button", file})
	if err != nil || status != 0 {
		t.Errorf("cli(--save button file) = (%d, %v), want (0, nil)", status, err)
	}
	if _, statErr := os.Stat(filepath.Join(results, "button.go")); statErr != nil {
		t.Errorf("--save wrote no button.go: %v", statErr)
	}
}

// a spec the site has none of is refused naming where the specs are
func TestCLIFailsASpecTheSiteHasNoneFor(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"nowhere"}, {"--run", "nowhere"}, {"--save", "nowhere", "f.json"}, {"--check", "nowhere"}} {
		if status, err := (siteCLI{site: "asc"}).cli(args); err == nil || err.Error() != `no spec "nowhere" in reference/asc/pages` || status != 0 {
			t.Errorf("cli(%q) = (%d, %v), want (0, no spec \"nowhere\" in reference/asc/pages)", args, status, err)
		}
	}
}

// a site holding a spec that reads both probes and tokens is refused before any spec is read or
// browser opened: its probes would never be read, and nothing would say so
func TestCLIFailsASpecThatReadsProbesAndTokens(t *testing.T) {
	t.Parallel()
	both := signedinspec.Spec{Path: "/apps/<app>/overview", Probes: []signedinspec.Probe{{Name: "p", Select: "a"}}, Tokens: &signedinspec.Tokens{Prefixes: []string{"--tb-"}}}
	specs := map[string]signedinspec.Spec{"button": probeSpec, "tokens": both}
	for _, args := range [][]string{{"button"}, {"tokens"}, {"--run", "button"}, {"--save", "button", "f.json"}, {"--check", "button"}} {
		if status, err := (siteCLI{site: "asc", specs: specs}).cli(args); err == nil || err.Error() != "tokens: a spec reads probes or tokens, not both" || status != 0 {
			t.Errorf("cli(%q) with a spec reading both = (%d, %v), want (0, tokens: a spec reads probes or tokens, not both)", args, status, err)
		}
	}
}

// a check of a spec that has no record yet is refused naming where the records are
func TestCLIFailsARecordTheSiteHasNoneFor(t *testing.T) {
	t.Parallel()
	specs := map[string]signedinspec.Spec{"button": probeSpec}
	status, err := (siteCLI{site: "asc", specs: specs}).cli([]string{"--check", "button"})
	if err == nil || err.Error() != `no record "button" in reference/asc/results` || status != 0 {
		t.Errorf("cli(--check button) with no record = (%d, %v), want (0, no record \"button\" in reference/asc/results)", status, err)
	}
}

// --check of a record the page handed back for its spec passes: exit 0, the ok line printed
func TestCLICheckPassesARecordThePageHandedBackPrintingItsOkLine(t *testing.T) {
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	page, err := refgen.SignedInFromJSON("button", record)
	if err != nil {
		t.Fatalf("SignedInFromJSON(a record that passes) error = %v, want nil", err)
	}
	cli := siteCLI{site: "asc", specs: map[string]signedinspec.Spec{"button": probeSpec}, records: map[string]reference.SignedInPage{"button": page}}
	var status int
	var checkErr error
	out := stdoutOf(t, func() { status, checkErr = cli.cli([]string{"--check", "button"}) })
	if want := "ok button: 1 probes, /apps/<app>/overview, Chrome/154.0.0.0, 1920 x 907 x 2, 2026-10-24T03:56:03.339Z\n"; checkErr != nil || status != 0 || out != want {
		t.Errorf("--check button with the record passing = (%d, %v) printing %q, want (0, nil) printing %q", status, checkErr, out, want)
	}
}

// --check of a record read with other probes than its spec's fails the command, printing each fail
func TestCLICheckFailsARecordReadWithOtherProbes(t *testing.T) {
	record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
	page, err := refgen.SignedInFromJSON("button", record)
	if err != nil {
		t.Fatalf("SignedInFromJSON(a record the page handed back) error = %v, want nil", err)
	}
	other := probeSpec
	other.Probes = []signedinspec.Probe{{Name: "title", Select: "h2"}}
	cli := siteCLI{site: "asc", specs: map[string]signedinspec.Spec{"button": other}, records: map[string]reference.SignedInPage{"button": page}}
	var status int
	var checkErr error
	out := stdoutOf(t, func() { status, checkErr = cli.cli([]string{"--check", "button"}) })
	if want := "FAIL button: the page was given other probes than pages/button's\n"; checkErr != nil || status != 1 || out != want {
		t.Errorf("--check button, a record read with other probes = (%d, %v) printing %q, want (1, nil) printing %q", status, checkErr, out, want)
	}
}

// --save of a file that is not there is the read's error
func TestCLISaveFailsWhenTheFileIsNotThere(t *testing.T) {
	t.Parallel()
	specs := map[string]signedinspec.Spec{"button": probeSpec}
	if _, err := (siteCLI{site: "asc", specs: specs, resultsDir: t.TempDir()}).cli([]string{"--save", "button", filepath.Join(t.TempDir(), "missing.json")}); err == nil {
		t.Error("cli(--save button missing.json) error = nil, want the read's error")
	}
}

// ids.json is read before the command that launches Chrome does: none before any is saved
func TestIDsAreNoneBeforeAnyIsSaved(t *testing.T) {
	t.Parallel()
	got, err := (siteCLI{profileDir: t.TempDir()}).ids()
	if err != nil || got != nil {
		t.Errorf("ids() before any is saved = (%v, %v), want (nil, nil)", got, err)
	}
}

// what the file holds for the site is given back, under each placeholder's name; a file with no
// entry for the site gives none
func TestIDsGiveWhatTheFileHoldsForTheSite(t *testing.T) {
	t.Parallel()
	profileDir := t.TempDir()
	saved := `{"asc":{"app":"1234567890","team":"11111111-2222-3333-4444-555555555555"},"developer-account":{"team":"other"}}`
	if writeErr := os.WriteFile(filepath.Join(profileDir, "ids.json"), []byte(saved), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(ids.json): %v", writeErr)
	}
	got, err := (siteCLI{site: "asc", profileDir: profileDir}).ids()
	if err != nil || got["app"] != "1234567890" || got["team"] != "11111111-2222-3333-4444-555555555555" || len(got) != 2 {
		t.Errorf("ids() with the site's entry = (%v, %v), want asc's app and team alone", got, err)
	}
	if got, err := (siteCLI{site: "feedback-assistant", profileDir: profileDir}).ids(); err != nil || got != nil {
		t.Errorf("ids() with no entry for the site = (%v, %v), want (nil, nil)", got, err)
	}
}

// a file that is no JSON is said with its path
func TestIDsFailWithAFileThatIsNoJSON(t *testing.T) {
	t.Parallel()
	profileDir := t.TempDir()
	path := filepath.Join(profileDir, "ids.json")
	if writeErr := os.WriteFile(path, []byte(`{"asc":`), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(ids.json): %v", writeErr)
	}
	if got, err := (siteCLI{site: "asc", profileDir: profileDir}).ids(); err == nil || !strings.HasPrefix(err.Error(), path+": ") || got != nil {
		t.Errorf("ids() of a torn file = (%v, %v), want (nil, an error naming %s)", got, err, path)
	}
}

// cookies.json is read once the command that launches Chrome starts: none before --login's
// first save
func TestCookiesAreNoneBeforeTheFirstLogin(t *testing.T) {
	t.Parallel()
	got, err := (siteCLI{profileDir: t.TempDir()}).cookies()
	if err != nil || got != nil {
		t.Errorf("cookies() before --login = (%v, %v), want (nil, nil)", got, err)
	}
}

// what the file holds is given back, each cookie as it was saved
func TestCookiesGiveWhatTheFileHolds(t *testing.T) {
	t.Parallel()
	profileDir := t.TempDir()
	const savedJSON = `[{"name":"myacinfo","value":"secret","domain":".apple.com","path":"/"}]`
	if writeErr := os.WriteFile(filepath.Join(profileDir, "cookies.json"), []byte(savedJSON), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(cookies.json): %v", writeErr)
	}
	got, err := (siteCLI{profileDir: profileDir}).cookies()
	if err != nil || len(got) != 1 || got[0].Name != "myacinfo" || got[0].Value != "secret" || got[0].Domain == nil || *got[0].Domain != ".apple.com" || got[0].Path == nil || *got[0].Path != "/" {
		t.Errorf("cookies() after --login = (%+v, %v), want myacinfo=secret for .apple.com at / and nil", got, err)
	}
}

// a file Chrome cannot be given back is said with its path
func TestCookiesFailWithAFileThatIsNoJSON(t *testing.T) {
	t.Parallel()
	profileDir := t.TempDir()
	path := filepath.Join(profileDir, "cookies.json")
	if writeErr := os.WriteFile(path, []byte(`[{"name":`), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(cookies.json): %v", writeErr)
	}
	if _, err := (siteCLI{profileDir: profileDir}).cookies(); err == nil || !strings.HasPrefix(err.Error(), path+": ") {
		t.Errorf("cookies() of a torn file = %v, want an error naming %s", err, path)
	}
}

// the first page of the context is taken where there is one, and one is opened where there is none
func TestFirstPageTakesTheContextsFirstPageOrOpensOne(t *testing.T) {
	t.Parallel()
	page, second, opened := &blankPage{}, &blankPage{}, &blankPage{}
	for _, tc := range []struct {
		name   string
		pages  []playwright.Page
		want   playwright.Page
		opened int
	}{
		{name: "a context holding a page", pages: []playwright.Page{page}, want: page},
		{name: "a context holding two pages", pages: []playwright.Page{page, second}, want: page},
		{name: "a context holding no page", want: opened, opened: 1},
	} {
		context := &contextDouble{pages: tc.pages, opened: opened}
		got, err := firstPage(context)
		if err != nil || got != tc.want || context.newPages != tc.opened {
			t.Errorf("firstPage(%s) = (%v, %v) after opening %d, want the page %v after opening %d", tc.name, got, err, context.newPages, tc.want, tc.opened)
		}
	}
}

// blankPage is a page standing for one of the context's
type blankPage struct {
	playwright.Page
}

// contextDouble is a browser context: the pages it holds, and the one it opens
type contextDouble struct {
	playwright.BrowserContext
	pages    []playwright.Page
	opened   playwright.Page
	newPages int
}

func (c *contextDouble) Pages() []playwright.Page { return c.pages }

func (c *contextDouble) NewPage() (playwright.Page, error) {
	c.newPages++
	return c.opened, nil
}

// each failure of the 5s save is returned for --login to print: the window may never close, and a
// silent one leaves the next run signed out with no cause shown
func TestKeepCookies(t *testing.T) {
	nan := math.NaN()
	readFails := errors.New("chrome closed its connection")
	cases := []struct {
		name    string
		read    func(urls ...string) ([]playwright.Cookie, error)
		path    string
		wantErr bool
	}{
		{name: "readFails", read: func(urls ...string) ([]playwright.Cookie, error) { return nil, readFails }, path: filepath.Join(t.TempDir(), "cookies.json"), wantErr: true},
		{name: "aCookieNoJSONHolds", read: func(urls ...string) ([]playwright.Cookie, error) {
			return []playwright.Cookie{{Name: "myacinfo", Expires: nan}}, nil
		}, path: filepath.Join(t.TempDir(), "cookies.json"), wantErr: true},
		{name: "noDirectoryToWriteTo", read: func(urls ...string) ([]playwright.Cookie, error) { return []playwright.Cookie{}, nil }, path: filepath.Join(t.TempDir(), "missing", "cookies.json"), wantErr: true},
		{name: "written", read: func(urls ...string) ([]playwright.Cookie, error) {
			return []playwright.Cookie{{Name: "myacinfo", Value: "secret", Domain: ".apple.com", Path: "/"}}, nil
		}, path: filepath.Join(t.TempDir(), "cookies.json")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := keepCookies(tc.read, tc.path)
			if (err != nil) != tc.wantErr {
				t.Errorf("keepCookies(%s) = %v, wantErr %v", tc.name, err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			got, readErr := os.ReadFile(tc.path)
			if readErr != nil {
				t.Fatalf("ReadFile(%s): %v", tc.path, readErr)
			}
			var cookies []playwright.Cookie
			if jsonErr := json.Unmarshal(got, &cookies); jsonErr != nil || len(cookies) != 1 || cookies[0].Name != "myacinfo" || cookies[0].Value != "secret" {
				t.Errorf("keepCookies wrote %s, want myacinfo=secret: %v", got, jsonErr)
			}
			if info, statErr := os.Stat(tc.path); statErr != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("the cookies file's mode = %v (%v), want 0600: the session's own", info, statErr)
			}
		})
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	return data
}
