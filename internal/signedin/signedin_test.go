package signedin

import (
	"crypto/sha256"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/signedinspec"
	"github.com/mxschmitt/playwright-go"
)

func TestStringifyAndCanonical(t *testing.T) {
	t.Parallel()

	sample := ojson.Object{
		{Key: "b", Value: ojson.Number("1.0")},
		{Key: "drop", Value: nil},
		{Key: "a", Value: ojson.Array{
			ojson.Object{
				{Key: "\uFF00", Value: ojson.Bool(true)},
				{Key: "\U00010000", Value: ojson.Bool(false)},
			},
			ojson.Number("0.500"),
			ojson.Null{},
		}},
	}

	gotStringify := stringify(sample)
	wantStringify := `{"b":1,"a":[{"` + "\uFF00" + `":true,"` + "\U00010000" + `":false},0.5,null]}`
	if gotStringify != wantStringify {
		t.Errorf("stringify() = %q, want %q", gotStringify, wantStringify)
	}

	// @invariant: U+10000 encodes as surrogate pair 0xD800 0xDC00, which sorts
	// before U+FF00 in JavaScript's UTF-16 key order
	gotCanonical := canonical(sample)
	wantCanonical := `{"a":[{"` + "\U00010000" + `":false,"` + "\uFF00" + `":true},0.5,null],"b":1}`
	if gotCanonical != wantCanonical {
		t.Errorf("canonical() = %q, want %q", gotCanonical, wantCanonical)
	}
}

func TestDigest(t *testing.T) {
	t.Parallel()

	input := `{"path":"/apps/<app>"}`
	got := digest(input)
	sum := sha256.Sum256([]byte(input))
	if len(got) != len(sum) {
		t.Fatalf("len(digest()) = %d, want %d", len(got), len(sum))
	}
	for i, wantByte := range sum {
		want := ojson.Float(float64(wantByte))
		if got[i] != want {
			t.Errorf("digest()[%d] = %v, want %v", i, got[i], want)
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
		name string
		args []string
	}{
		{name: "empty", args: nil},
		{name: "login extra arg", args: []string{"--login", "extra"}},
		{name: "check missing spec", args: []string{"--check"}},
		{name: "check extra arg", args: []string{"--check", "button", "extra"}},
		{name: "run missing spec", args: []string{"--run"}},
		{name: "run extra arg", args: []string{"--run", "head", "extra"}},
		{name: "save missing file", args: []string{"--save", "tokens"}},
		{name: "save extra arg", args: []string{"--save", "tokens", "a.json", "extra"}},
		{name: "spec extra arg", args: []string{"apps", "extra"}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseCLIArgs("asc", tc.args)
			if err == nil {
				t.Errorf("parseCLIArgs(%q) = %+v, want error", tc.args, got)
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
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := substitutePath(tc.path, "asc", "ids.json", tc.ids)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("substitutePath(%q) = %q, want error %q", tc.path, got, tc.wantErr)
				}
				if err.Error() != tc.wantErr {
					t.Errorf("substitutePath(%q) error = %q, want %q", tc.path, err.Error(), tc.wantErr)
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

func TestMaskPathIDsAndCheckPageURL(t *testing.T) {
	t.Parallel()

	masked := maskPathIDs("/teams/11111111-2222-3333-4444-555555555555/apps/6443829102/v12345")
	wantMasked := "/teams/<team>/apps/<app>/v12345"
	if masked != wantMasked {
		t.Errorf("maskPathIDs() = %q, want %q", masked, wantMasked)
	}

	if err := checkPageURL("https://appstoreconnect.apple.com/apps/6443829102/overview", "/apps/6443829102/overview", "/apps/<app>/overview", "overview", "asc"); err != nil {
		t.Errorf("checkPageURL(matching) = %v, want nil", err)
	}

	err := checkPageURL("https://idmsa.apple.com/auth/12345678/11111111-2222-3333-4444-555555555555", "/apps/6443829102/overview", "/apps/<app>/overview", "overview", "asc")
	if err == nil {
		t.Fatal("checkPageURL(redirect) = nil, want error")
	}
	wantErr := "overview: not on /apps/<app>/overview (sent to idmsa.apple.com/auth/<app>/<team>): sign in again (go run ./reference/asc --login)"
	if err.Error() != wantErr {
		t.Errorf("checkPageURL(redirect) error = %q, want %q", err.Error(), wantErr)
	}

	if err := checkPageURL("://bad-url", "/apps", "/apps", "apps", "asc"); err == nil {
		t.Error("checkPageURL(invalid URL) = nil, want error")
	}
}

func TestHasPrivateData(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "clean styles", input: `/apps/<app>{"font-size":"14px","line-height":"1.428571"}`, want: false},
		{name: "five digits allowed", input: `height: 12345px`, want: false},
		{name: "six digits flagged", input: `/apps/123456`, want: true},
		{name: "uuid flagged", input: `11111111-2222-3333-4444-555555555555`, want: true},
		{name: "email flagged", input: `owner@example.com`, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := hasPrivateData(tc.input); got != tc.want {
				t.Errorf("hasPrivateData(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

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

func TestVerifyRecord(t *testing.T) {
	t.Parallel()

	probeSpec := signedinspec.Spec{
		Path: "/apps/<app>/overview",
		Probes: []signedinspec.Probe{
			{Name: "title", Select: "h1", Props: []string{"font-size"}, Box: true},
		},
	}
	validProbes := ojson.Object{
		{Key: "title", Value: ojson.Object{
			{Key: "html", Value: ojson.String("h1")},
			{Key: "styles", Value: ojson.Object{{Key: "font-size", Value: ojson.String("24px")}}},
		}},
	}

	t.Run("valid probe record", func(t *testing.T) {
		t.Parallel()
		record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
		summary, fails := verifyRecord("overview", probeSpec, record)
		if len(fails) != 0 {
			t.Fatalf("verifyRecord(valid) fails = %q, want none", fails)
		}
		wantSummary := "ok overview: 1 probes, /apps/<app>/overview, Chrome/154.0.0.0, 1920 x 907 x 2, 2026-10-24T03:56:03.339Z"
		if summary != wantSummary {
			t.Errorf("verifyRecord(valid) summary = %q, want %q", summary, wantSummary)
		}
	})

	t.Run("valid token record", func(t *testing.T) {
		t.Parallel()
		tokenSpec := signedinspec.Spec{
			Path:   "/apps/<app>/overview",
			Tokens: &signedinspec.TokenSpec{Prefixes: []string{"--tb-color-"}, Exclude: []string{"legacy"}},
		}
		validTokens := ojson.Object{{Key: "--tb-color-bg", Value: ojson.String("rgb(255, 255, 255)")}}
		record := buildSignedRecord(tokenSpec, tokenSpec.Path, "tokens", validTokens, tokens)
		summary, fails := verifyRecord("tokens", tokenSpec, record)
		if len(fails) != 0 {
			t.Fatalf("verifyRecord(valid tokens) fails = %q, want none", fails)
		}
		wantSummary := "ok tokens: 1 tokens, /apps/<app>/overview, Chrome/154.0.0.0, 1920 x 907 x 2, 2026-10-24T03:56:03.339Z"
		if summary != wantSummary {
			t.Errorf("verifyRecord(valid tokens) summary = %q, want %q", summary, wantSummary)
		}
	})

	t.Run("tampered digest", func(t *testing.T) {
		t.Parallel()
		record := buildSignedRecord(probeSpec, probeSpec.Path, "probes", validProbes, reader)
		record = record.With(ojson.Member{Key: "sha256", Value: digest("tampered")})
		_, fails := verifyRecord("overview", probeSpec, record)
		want := []string{"the result is not what the page handed back (its digest differs)"}
		if !slices.Equal(fails, want) {
			t.Errorf("verifyRecord(tampered) fails = %q, want %q", fails, want)
		}
	})

	t.Run("wrong path, reader, null probe, and private data", func(t *testing.T) {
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
	})

	t.Run("missing token prefix and empty value", func(t *testing.T) {
		t.Parallel()
		tokenSpec := signedinspec.Spec{
			Path:   "/apps/<app>/overview",
			Tokens: &signedinspec.TokenSpec{Prefixes: []string{"--tb-color-", "--tb-font-"}},
		}
		badTokens := ojson.Object{{Key: "--tb-color-bg", Value: ojson.String("")}}
		record := buildSignedRecord(tokenSpec, tokenSpec.Path, "tokens", badTokens, tokens)
		_, fails := verifyRecord("tokens", tokenSpec, record)
		want := []string{
			"--tb-color-bg matched nothing",
			"no token begins --tb-font-",
		}
		if !slices.Equal(fails, want) {
			t.Errorf("verifyRecord(missing prefix) fails = %q, want %q", fails, want)
		}
	})
}

func TestUnwrapReaderOutput(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"result":{"path":"/apps","probes":{}},"sha256":[1,2,3]}`)
	got, err := unwrapReaderOutput("apps", raw)
	if err != nil {
		t.Fatalf("unwrapReaderOutput(valid) unexpected error: %v", err)
	}
	want := "{\n \"path\": \"/apps\",\n \"probes\": {},\n \"sha256\": [\n  1,\n  2,\n  3\n ]\n}\n"
	if string(got) != want {
		t.Errorf("unwrapReaderOutput(valid) = %q, want %q", string(got), want)
	}

	if _, err := unwrapReaderOutput("apps", []byte(`[]`)); err == nil {
		t.Error("unwrapReaderOutput(array) = nil error, want error")
	}
	if _, err := unwrapReaderOutput("apps", []byte(`{"sha256":[1]}`)); err == nil {
		t.Error("unwrapReaderOutput(no result) = nil error, want error")
	}
}

func TestScript(t *testing.T) {
	t.Parallel()

	probeScript := script("button", signedinspec.Spec{Probes: []signedinspec.Probe{{Name: "btn", Select: "button", Props: []string{"color"}}}})
	if !strings.HasPrefix(probeScript, "await (async function reader(probes)") {
		t.Errorf("script(probes) prefix = %q, want reader invocation", probeScript[:min(len(probeScript), 40)])
	}

	tokenScript := script("tokens", signedinspec.Spec{Tokens: &signedinspec.TokenSpec{Prefixes: []string{"--tb-"}, Exclude: []string{}}})
	if !strings.HasPrefix(tokenScript, "await (async function tokens(spec, file)") || !strings.HasSuffix(tokenScript, `, "tokens.json")`) {
		t.Errorf("script(tokens) = %q, want tokens invocation with filename", tokenScript)
	}
}

// @invariant: cookies.json is read once the command that launches Chrome starts: none before --login's
// first save, what the file holds after it, and a file Chrome cannot read back from is said with its path
func TestCookies(t *testing.T) {
	profileDir := t.TempDir()
	missing := siteCLI{profileDir: profileDir}
	got, err := missing.cookies()
	if err != nil || got != nil {
		t.Errorf("cookies() before --login = (%v, %v), want (nil, nil)", got, err)
	}
	path := filepath.Join(profileDir, "cookies.json")
	const savedJSON = `[{"name":"myacinfo","value":"secret","domain":".apple.com","path":"/"}]`
	if writeErr := os.WriteFile(path, []byte(savedJSON), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(%s): %v", savedJSON, writeErr)
	}
	saved := siteCLI{profileDir: profileDir}
	got, err = saved.cookies()
	if err != nil || len(got) != 1 || got[0].Name != "myacinfo" || got[0].Value != "secret" || got[0].Domain == nil || *got[0].Domain != ".apple.com" || got[0].Path == nil || *got[0].Path != "/" {
		t.Errorf("cookies() after --login = (%+v, %v), want myacinfo=secret for .apple.com at / and nil", got, err)
	}
	const tornJSON = `[{"name":`
	if writeErr := os.WriteFile(path, []byte(tornJSON), 0o600); writeErr != nil {
		t.Fatalf("WriteFile(%s): %v", tornJSON, writeErr)
	}
	torn := siteCLI{profileDir: profileDir}
	if _, err = torn.cookies(); err == nil || !strings.HasPrefix(err.Error(), path+": ") {
		t.Errorf("cookies() of a torn file = %v, want an error naming %s", err, path)
	}
}

// @invariant: each failure of the 5s save is returned for --login to print: the window may never close, and a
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
			const want = `[{"name":"myacinfo","value":"secret","domain":".apple.com","path":"/","expires":0,"httpOnly":false,"secure":false,"sameSite":null,"partitionKey":null}]`
			if string(got) != want {
				t.Errorf("keepCookies wrote %s, want %s", got, want)
			}
		})
	}
}
