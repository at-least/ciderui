package pinned

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// @invariant: linux/amd64 is lab, which runs `ciderui css` alone: Tailwind is pinned there and no other
// tool, the image being linux/arm64 and the host darwin/arm64
func TestTailwindIsPinnedForLabAndNothingElseIs(t *testing.T) {
	t.Parallel()
	if asset, err := resolvePlatform("Tailwind", tailwindAssets, "linux/amd64"); err != nil || asset.url == "" {
		t.Errorf("resolvePlatform(Tailwind, linux/amd64) = (%+v, %v), want a pin", asset, err)
	}
	if _, err := resolvePlatform("Zola", zolaAssets, "linux/amd64"); err == nil {
		t.Errorf("resolvePlatform(Zola, linux/amd64) error = nil, want none pinned")
	}
	if _, err := resolvePlatform("Node", nodeAssets, "linux/amd64"); err == nil {
		t.Errorf("resolvePlatform(Node, linux/amd64) error = nil, want none pinned")
	}
}

// @invariant: a platform nothing is pinned for is refused by name before anything is fetched or made
func TestToolsRefuseAPlatformNothingIsPinnedFor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		platform string
		tool     string
		call     func(cache) (string, error)
	}{
		{platform: "windows/amd64", tool: "Tailwind", call: cache.tailwind},
		{platform: "windows/amd64", tool: "Zola", call: cache.zola},
		{platform: "windows/amd64", tool: "Node", call: cache.node},
		{platform: "darwin/amd64", tool: "Tailwind", call: cache.tailwind},
		{platform: "darwin/amd64", tool: "Zola", call: cache.zola},
		{platform: "darwin/amd64", tool: "Node", call: cache.node},
		{platform: "linux/amd64", tool: "Zola", call: cache.zola},
		{platform: "linux/amd64", tool: "Node", call: cache.node},
	}
	for _, tc := range cases {
		t.Run(tc.tool+" "+tc.platform, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "cache")
			testCache := offline(t).cache(dir, tc.platform)
			want := fmt.Sprintf("pinned: no %s binary pinned for %s", tc.tool, tc.platform)
			if got, err := tc.call(testCache); err == nil || err.Error() != want || got != "" {
				t.Errorf("%s(%q) = (%q, %v), want (\"\", %q)", tc.tool, tc.platform, got, err, want)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("after the refusal %s exists (Stat error = %v), want ErrNotExist", dir, err)
			}
		})
	}
}

// @external: the npm registry serves scoped tarballs at /@scope%2fpkg/-/pkg-version.tgz
func TestNPMURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, version, want string
	}{
		{name: "lucide-static", version: "1.61.0", want: "https://registry.npmjs.org/lucide-static/-/lucide-static-1.61.0.tgz"},
		{name: "jsdom", version: "31.0.1", want: "https://registry.npmjs.org/jsdom/-/jsdom-31.0.1.tgz"},
		{name: "@exodus/bytes", version: "1.16.0", want: "https://registry.npmjs.org/@exodus%2fbytes/-/bytes-1.16.0.tgz"},
	}
	for _, tc := range cases {
		if got := npmURL(tc.name, tc.version); got != tc.want {
			t.Errorf("npmURL(%q, %q) = %q, want %q", tc.name, tc.version, got, tc.want)
		}
	}
}

// @external: sums are the upstream release SHA-256 digests: each is 64 lowercase hex characters, and Lucide's
// package is at the version go/lucide holds
func TestEveryPinnedSumIsASha256(t *testing.T) {
	t.Parallel()
	isSum := func(sum string) bool {
		decoded, err := hex.DecodeString(sum)
		return err == nil && len(decoded) == sha256.Size && strings.ToLower(sum) == sum
	}
	seen := make(map[string]bool, len(jsdomPkgs))
	for _, pkg := range jsdomPkgs {
		if seen[pkg.name] {
			t.Errorf("jsdomPkgs names %q twice", pkg.name)
		}
		seen[pkg.name] = true
		if !isSum(pkg.sha256) {
			t.Errorf("jsdomPkgs[%q].sha256 = %q, want 64-char lowercase hex", pkg.name, pkg.sha256)
		}
	}
	for _, table := range []struct {
		name   string
		assets map[string]binAsset
	}{{name: "tailwind", assets: tailwindAssets}, {name: "zola", assets: zolaAssets}, {name: "node", assets: nodeAssets}} {
		for platform, asset := range table.assets {
			if !isSum(asset.sha256) {
				t.Errorf("%sAssets[%q].sha256 = %q, want 64-char lowercase hex", table.name, platform, asset.sha256)
			}
		}
	}
	if !isSum(lucidePkg.sha256) || !isSum(axePkg.sha256) {
		t.Errorf("lucide's sum %q, axe's %q, want 64-char lowercase hex", lucidePkg.sha256, axePkg.sha256)
	}
	if lucidePkg.version != LucideVersion {
		t.Errorf("lucidePkg.version = %q, want LucideVersion %q", lucidePkg.version, LucideVersion)
	}
}

func TestUtilitiesEntry(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		sources []string
		want    string
	}{
		{name: "no source", sources: nil, want: "@import \"/tmp/kit/utilities.css\";\n"},
		{name: "sources", sources: []string{`"/app/pages/*.go"`, `not "/app/pages/*_test.go"`, `inline("px-8 md:px-8")`}, want: "@import \"/tmp/kit/utilities.css\";\n" +
			"@source \"/app/pages/*.go\";\n" +
			"@source not \"/app/pages/*_test.go\";\n" +
			"@source inline(\"px-8 md:px-8\");\n"},
	}
	for _, tc := range cases {
		if got := UtilitiesEntry("/tmp/kit/utilities.css", tc.sources...); got != tc.want {
			t.Errorf("UtilitiesEntry(%s) =\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
	}
}

// @invariant: the child's TMPDIR is the one given, in place of the caller's; the caller's list is not touched
func TestWithTMPDIRReplacesTheCallersTMPDIR(t *testing.T) {
	t.Parallel()
	env := []string{"PATH=/usr/bin", "TMPDIR=/old/one", "TMPDIR_EXTRA=keep", "TMPDIR=/old/two"}
	want := []string{"PATH=/usr/bin", "TMPDIR_EXTRA=keep", "TMPDIR=/isolated/tw"}
	if got := withTMPDIR(env, "/isolated/tw"); !slices.Equal(got, want) {
		t.Errorf("withTMPDIR(%v, \"/isolated/tw\") = %v, want %v", env, got, want)
	}
}

// @invariant: withTMPDIR makes a list of its own: the caller's environment is as it was
func TestWithTMPDIRLeavesTheCallersListAsItWas(t *testing.T) {
	t.Parallel()
	before := []string{"PATH=/usr/bin", "TMPDIR=/old/one"}
	env := slices.Clone(before)
	withTMPDIR(env, "/isolated/tw")
	if !slices.Equal(env, before) {
		t.Errorf("after withTMPDIR the caller's list is %v, want %v", env, before)
	}
}

func TestUserCache(t *testing.T) {
	gotCache, err := userCache()
	if err != nil {
		t.Fatalf("userCache() error = %v, want nil", err)
	}
	userDir, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("os.UserCacheDir(): %v", err)
	}
	wantDir := filepath.Join(userDir, "ciderui")
	if gotCache.dir != wantDir {
		t.Errorf("userCache().dir = %q, want %q", gotCache.dir, wantDir)
	}
	wantPlatform := runtime.GOOS + "/" + runtime.GOARCH
	if gotCache.platform != wantPlatform {
		t.Errorf("userCache().platform = %q, want %q", gotCache.platform, wantPlatform)
	}
	if gotCache.client != http.DefaultClient {
		t.Errorf("userCache().client = %v, want http.DefaultClient", gotCache.client)
	}
	if len(gotCache.env) == 0 {
		t.Errorf("len(userCache().env) = 0, want host environment")
	}
}

// @invariant: an answer that is not 200 fails naming the URL and the status, and no cache directory is made
func TestFetchFailsAnAnswerThatIsNotOK(t *testing.T) {
	t.Parallel()
	twAsset := tailwindAssets["linux/arm64"]
	statusDir := filepath.Join(t.TempDir(), "status-cache")
	statusCache := answering(http.StatusServiceUnavailable, "unavailable").cache(statusDir, "linux/arm64")
	want := fmt.Sprintf("pinned: fetch %s: %d %s", twAsset.url, http.StatusServiceUnavailable, http.StatusText(http.StatusServiceUnavailable))
	if got, err := statusCache.tailwind(); err == nil || err.Error() != want || got != "" {
		t.Errorf("tailwind() on a 503 = (%q, %v), want (\"\", %q)", got, err, want)
	}
	if _, err := os.Stat(statusDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the 503 left %s (Stat error = %v), want ErrNotExist", statusDir, err)
	}
}

// @invariant: a file whose sum is not the pinned one is refused naming both sums, leaving neither the file nor
// a staging one
func TestFetchRefusesAFileWhoseSumDiffers(t *testing.T) {
	t.Parallel()
	twAsset := tailwindAssets["linux/arm64"]
	badSum := sha256.Sum256([]byte("corrupt binary bytes"))
	badHex := hex.EncodeToString(badSum[:])
	dir := t.TempDir()
	testCache := answering(http.StatusOK, "corrupt binary bytes").cache(dir, "linux/arm64")
	want := fmt.Sprintf("pinned: %s has sha256 %s, pinned %s", twAsset.url, badHex, twAsset.sha256)
	if got, err := testCache.tailwind(); err == nil || err.Error() != want || got != "" {
		t.Errorf("tailwind() on another file = (%q, %v), want (\"\", %q)", got, err, want)
	}
	entries, err := os.ReadDir(filepath.Join(dir, twAsset.sha256))
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	if len(entries) != 0 {
		t.Errorf("the refusal left %v in the cache, want none", entries)
	}
}

// @invariant: a fetched file is published at <cache>/<sum>/<name> with the mode asked
func TestFetchGivesTheFileItsModeAndOneRequest(t *testing.T) {
	t.Parallel()
	payload := []byte("#!/bin/sh\necho ok\n")
	sumHex := sumOf(payload)
	server := answering(http.StatusOK, string(payload))
	const assetURL = "https://example.invalid/bin/tool-linux-x64"
	dest, err := server.cache(t.TempDir(), "linux/arm64").fetch(assetURL, sumHex, 0o755)
	if err != nil {
		t.Fatalf("fetch(%s) error = %v, want nil", assetURL, err)
	}
	if want := filepath.Join(filepath.Dir(dest), "tool-linux-x64"); dest != want {
		t.Errorf("fetch(%s) = %q, want %q", assetURL, dest, want)
	}
	if hits := server.hits.Load(); hits != 1 {
		t.Errorf("fetch made %d requests, want 1", hits)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("Stat(%s): %v", dest, err)
	}
	if got := string(readFile(t, dest)); got != string(payload) {
		t.Errorf("the fetched file holds %q, want %q", got, payload)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("the fetched file's mode = %#o, want 0755", info.Mode().Perm())
	}
}

// @invariant: a warm cache makes no request and writes nothing: a read-only cache serves the file
func TestWarmCacheFetchesNothing(t *testing.T) {
	t.Parallel()
	payload := []byte("#!/bin/sh\necho ok\n")
	sumHex := sumOf(payload)
	const assetURL = "https://example.invalid/bin/tool-linux-x64"
	dir := t.TempDir()
	dest, err := answering(http.StatusOK, string(payload)).cache(dir, "linux/arm64").fetch(assetURL, sumHex, 0o755)
	if err != nil {
		t.Fatalf("fetch(%s) error = %v, want nil", assetURL, err)
	}
	for _, file := range []string{dest, filepath.Dir(dest)} {
		if chmodErr := os.Chmod(file, 0o555); chmodErr != nil {
			t.Fatalf("Chmod(%s, 0555): %v", file, chmodErr)
		}
		t.Cleanup(func() {
			if restoreErr := os.Chmod(file, 0o755); restoreErr != nil {
				t.Errorf("restore %s to 0755: %v", file, restoreErr)
			}
		})
	}
	gotDest, err := offline(t).cache(dir, "linux/arm64").fetch(assetURL, sumHex, 0o755)
	if err != nil || gotDest != dest {
		t.Errorf("warm fetch(%s) = (%q, %v), want (%q, nil)", assetURL, gotDest, err, dest)
	}
}

// @invariant: a file already published is left as it is: link(2) never replaces it, so a racing reader's
// fork() inherits no write descriptor (the @trap above publishFile)
func TestPublishFileLeavesAFileAlreadyThere(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tmp := filepath.Join(dir, ".fetch-new")
	dest := filepath.Join(dir, "tool")
	writeSeedFile(t, tmp, []byte("new"), 0o755)
	writeSeedFile(t, dest, []byte("published"), 0o755)
	if err := publishFile(tmp, dest); err != nil {
		t.Fatalf("publishFile(%s, %s) error = %v, want nil", tmp, dest, err)
	}
	if got := string(readFile(t, dest)); got != "published" {
		t.Errorf("after publishFile the file holds %q, want the one already there", got)
	}
}

// @invariant: a file not there yet is published under its name
func TestPublishFilePublishesANewFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tmp := filepath.Join(dir, ".fetch-new")
	dest := filepath.Join(dir, "tool")
	writeSeedFile(t, tmp, []byte("new"), 0o755)
	if err := publishFile(tmp, dest); err != nil {
		t.Fatalf("publishFile(%s, %s) error = %v, want nil", tmp, dest, err)
	}
	if got := string(readFile(t, dest)); got != "new" {
		t.Errorf("after publishFile the file holds %q, want the new one", got)
	}
}

// @invariant: Zola is the member the pin names, taken out of its archive executable at <sum>/zola; no other
// member is extracted
func TestZolaUnpacksTheMemberThePinNames(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testCache := offline(t).cache(dir, "linux/arm64")
	pin := zolaAssets["linux/arm64"]
	seedTar(t, filepath.Join(dir, pin.sha256, path.Base(pin.url)),
		tarEntry{name: "LICENSE", body: "MIT"},
		tarEntry{name: "man/zola.1", body: ".TH ZOLA"},
		tarEntry{name: "./zola", body: "fake-zola-bin"},
	)
	want := filepath.Join(dir, pin.sha256, "zola")
	got, err := testCache.zola()
	if err != nil || got != want {
		t.Fatalf("zola() = (%q, %v), want (%q, nil)", got, err, want)
	}
	if body := string(readFile(t, want)); body != "fake-zola-bin" {
		t.Errorf("the unpacked zola holds %q, want the archive's member", body)
	}
	if info, err := os.Stat(want); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("the unpacked zola's mode = %v (%v), want 0755", info, err)
	}
	if _, err := os.Stat(filepath.Join(dir, pin.sha256, "LICENSE")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("zola() extracted LICENSE too (Stat error = %v), want ErrNotExist", err)
	}
}

// @invariant: an unpacked binary is warm without its archive
func TestUnpackedBinaryIsWarmWithoutItsArchive(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testCache := offline(t).cache(dir, "linux/arm64")
	pin := zolaAssets["linux/arm64"]
	want := filepath.Join(dir, pin.sha256, "zola")
	writeSeedFile(t, want, []byte("fake-zola-bin"), 0o755)
	if got, err := testCache.zola(); err != nil || got != want {
		t.Errorf("zola() with the binary there and no archive = (%q, %v), want (%q, nil)", got, err, want)
	}
}

// @invariant: Node is pinned for the host alone; its member is deep in the archive and lands at <sum>/node
func TestNodeUnpacksFromItsMemberPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hostCache := offline(t).cache(dir, "darwin/arm64")
	pin := nodeAssets["darwin/arm64"]
	root := path.Dir(pin.member)
	seedTar(t, filepath.Join(dir, pin.sha256, path.Base(pin.url)),
		tarEntry{name: root + "/README.md", body: "docs"},
		tarEntry{name: pin.member, body: "fake-node-bin"},
		tarEntry{name: root + "/include/node.h", body: "headers"},
	)
	want := filepath.Join(dir, pin.sha256, "node")
	got, err := hostCache.node()
	if err != nil || got != want {
		t.Fatalf("node() = (%q, %v), want (%q, nil)", got, err, want)
	}
	if body := string(readFile(t, want)); body != "fake-node-bin" {
		t.Errorf("the unpacked node holds %q, want the archive's member", body)
	}
}

// @invariant: an archive without the member is refused naming it, and nothing is written where it would land
func TestUnpackFileRefusesAnArchiveWithoutTheMember(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tgz := filepath.Join(dir, "missing.tar.gz")
	seedTar(t, tgz, tarEntry{name: "other", body: "x"})
	dest := filepath.Join(dir, "out-bin")
	if got, err := unpackFile(tgz, "bin/target", dest, 0o755); err == nil || err.Error() != "pinned: unpack "+tgz+": bin/target not found in archive" || got != "" {
		t.Errorf("unpackFile(an archive without the member) = (%q, %v), want (\"\", the member named)", got, err)
	}
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unpackFile made %s (Stat error = %v), want ErrNotExist", dest, err)
	}
}

// @invariant: each list names its tools in order, the host's every one the gate's checks read (a tool left off
// downloads in the middle of a test) and the image's none it cannot run
func TestFetchLists(t *testing.T) {
	t.Parallel()
	if got, want := toolsFor("darwin").names(), []string{"tailwind", "zola", "lucide", "axe", "node", "jsdom"}; !slices.Equal(got, want) {
		t.Errorf("the host's list: %v, want %v", got, want)
	}
	if got, want := toolsFor("linux").names(), []string{"tailwind", "zola", "axe"}; !slices.Equal(got, want) {
		t.Errorf("the image's list: %v, want %v", got, want)
	}
}

// @external: a cache with the image's three tools seeded, as scripts/fetch leaves it: nothing is left to request
func imageCache(t *testing.T) cache {
	t.Helper()
	dir := t.TempDir()
	testCache := offline(t).cache(dir, "linux/arm64")
	twPin := tailwindAssets["linux/arm64"]
	writeSeedFile(t, filepath.Join(dir, twPin.sha256, path.Base(twPin.url)), []byte("tw"), 0o755)
	zolaPin := zolaAssets["linux/arm64"]
	writeSeedFile(t, filepath.Join(dir, zolaPin.sha256, "zola"), []byte("zola"), 0o755)
	writeSeedFile(t, filepath.Join(dir, axePkg.sha256, path.Base(npmURL(axePkg.name, axePkg.version))), makeTarGz(t, tarEntry{name: "./package/axe.min.js", body: "window.axe={}"}), 0o644)
	return testCache
}

// @invariant: the image's list fetches the browser half's tools with none of the host's present (no request is
// made for Node, Lucide or jsdom): axe's package is unpacked under its sum
func TestImageListFetchesWithNoneOfTheHostsTools(t *testing.T) {
	t.Parallel()
	testCache := imageCache(t)
	if err := testCache.fetchEach(toolsFor("linux")); err != nil {
		t.Fatalf("fetchEach(the image's list) error = %v, want nil", err)
	}
	axeDir, err := testCache.axe()
	if err != nil {
		t.Fatalf("axe() error = %v, want nil", err)
	}
	if want := filepath.Join(testCache.dir, axePkg.sha256, "package"); axeDir != want {
		t.Errorf("axe() = %q, want %q", axeDir, want)
	}
	if data := string(readFile(t, filepath.Join(axeDir, "axe.min.js"))); data != "window.axe={}" {
		t.Errorf("axe's package holds %q, want the archive's member", data)
	}
}

// @invariant: the host reads every tool: one its list lacks fails naming the URL, after the one request for it
func TestHostListFailsNamingTheToolItLacks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lucideURL := npmURL(lucidePkg.name, lucidePkg.version)
	server := failing(errors.New("offline"))
	shortCache := server.cache(dir, "darwin/arm64")
	for file, body := range map[string][]byte{
		filepath.Join(dir, tailwindAssets["darwin/arm64"].sha256, path.Base(tailwindAssets["darwin/arm64"].url)): []byte("tw"),
		filepath.Join(dir, zolaAssets["darwin/arm64"].sha256, "zola"):                                            []byte("zola"),
		filepath.Join(dir, nodeAssets["darwin/arm64"].sha256, "node"):                                            []byte("node"),
	} {
		writeSeedFile(t, file, body, 0o755)
	}
	writeSeedFile(t, filepath.Join(dir, axePkg.sha256, path.Base(npmURL(axePkg.name, axePkg.version))), makeTarGz(t, tarEntry{name: "./package/axe.min.js", body: "window.axe={}"}), 0o644)
	want := `pinned: Get "` + lucideURL + `": offline`
	if err := shortCache.fetchEach(toolsFor("darwin")); err == nil || err.Error() != want {
		t.Errorf("fetchEach(the host's list) without Lucide = %v, want %q", err, want)
	}
	if hits := server.hits.Load(); hits != 1 {
		t.Errorf("fetchEach(the host's list) without Lucide made %d requests, want 1", hits)
	}
}

// @invariant: the host's list, with every tool seeded, fetches with nothing to request; Lucide's package is
// unpacked under its sum
func TestHostListFetchesAndLucideUnpacks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	host := offline(t).cache(dir, "darwin/arm64")
	for file, body := range map[string][]byte{
		filepath.Join(dir, tailwindAssets["darwin/arm64"].sha256, path.Base(tailwindAssets["darwin/arm64"].url)): []byte("tw"),
		filepath.Join(dir, zolaAssets["darwin/arm64"].sha256, "zola"):                                            []byte("zola"),
		filepath.Join(dir, nodeAssets["darwin/arm64"].sha256, "node"):                                            []byte("node"),
	} {
		writeSeedFile(t, file, body, 0o755)
	}
	writeSeedFile(t, filepath.Join(dir, axePkg.sha256, path.Base(npmURL(axePkg.name, axePkg.version))), makeTarGz(t, tarEntry{name: "./package/axe.min.js", body: "window.axe={}"}), 0o644)
	writeSeedFile(t, filepath.Join(dir, lucidePkg.sha256, path.Base(npmURL(lucidePkg.name, lucidePkg.version))), makeTarGz(t, tarEntry{name: "package/package.json", body: `{"version":"1.61.0"}`}, tarEntry{name: "package/icons/check.svg", body: "<svg/>"}), 0o644)
	seedJSDom(t, dir)
	if err := host.fetchEach(toolsFor("darwin")); err != nil {
		t.Fatalf("fetchEach(the host's list) error = %v, want nil", err)
	}
	lucideDir, err := host.lucide()
	if err != nil {
		t.Fatalf("lucide() error = %v, want nil", err)
	}
	if data := string(readFile(t, filepath.Join(lucideDir, "icons", "check.svg"))); data != "<svg/>" {
		t.Errorf("Lucide's icons/check.svg holds %q, want the archive's member", data)
	}
}

// @external: jsdom's 28 tarballs under their sums, the first package already unpacked warm, the rest under
// alternating top-level directories (package, custom-root)
func seedJSDom(t *testing.T, dir string) string {
	t.Helper()
	tree := filepath.Join(dir, "jsdom-"+jsdomVersion)
	for i, pkg := range jsdomPkgs {
		if i == 0 {
			writeSeedFile(t, filepath.Join(tree, "node_modules", pkg.name, "index.js"), []byte("warm-"+pkg.name), 0o644)
			continue
		}
		root := "package"
		if i%2 == 1 {
			root = "custom-root"
		}
		seedTar(t, filepath.Join(dir, pkg.sha256, path.Base(npmURL(pkg.name, pkg.version))), tarEntry{name: root + "/index.js", body: "mod-" + pkg.name})
	}
	return tree
}

// @invariant: jsdom is a tree at <cache>/jsdom-<version>: a package already there stays (nothing is requested),
// and each other is unpacked into node_modules/<name> whatever its archive's top-level directory
func TestJSDomUnpacksEachPackageOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tree := seedJSDom(t, dir)
	gotTree, err := offline(t).cache(dir, "darwin/arm64").jsdom()
	if err != nil || gotTree != tree {
		t.Fatalf("jsdom() = (%q, %v), want (%q, nil)", gotTree, err, tree)
	}
	for i, pkg := range jsdomPkgs {
		want := "mod-" + pkg.name
		if i == 0 {
			want = "warm-" + pkg.name
		}
		modFile := filepath.Join(tree, "node_modules", filepath.FromSlash(pkg.name), "index.js")
		if data := string(readFile(t, modFile)); data != want {
			t.Errorf("jsdom's %s/index.js holds %q, want %q", pkg.name, data, want)
		}
	}
}

// @invariant: an archive that could escape its directory, or is no package, is refused and leaves nothing: no
// destination, no staging directory
func TestUnpackDirRefusesUnsafeAndMalformedArchives(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		label   string
		entries []tarEntry
	}{
		{label: "parent-traversal", entries: []tarEntry{{name: "package/../../evil.js", body: "bad"}}},
		{label: "leading-dotdot", entries: []tarEntry{{name: "../evil.js", body: "bad"}}},
		{label: "rooted-path", entries: []tarEntry{{name: "/etc/passwd", body: "bad"}}},
		{label: "root-file", entries: []tarEntry{{name: "index.js", body: "bad"}}},
		{label: "two-top-dirs", entries: []tarEntry{{name: "pkgA/a.js", body: "a"}, {name: "pkgB/b.js", body: "b"}}},
		{label: "empty-archive", entries: nil},
	} {
		t.Run(tc.label, func(t *testing.T) {
			workDir := t.TempDir()
			tgz := filepath.Join(workDir, "bad.tgz")
			seedTar(t, tgz, tc.entries...)
			destDir := filepath.Join(workDir, "sub", "package")
			if got, err := unpackDir(tgz, destDir); err == nil || got != "" {
				t.Errorf("unpackDir(%s) = (%q, %v), want (\"\", an error)", tc.label, got, err)
			}
			if _, err := os.Stat(destDir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("unpackDir(%s) left %s (Stat error = %v), want ErrNotExist", tc.label, destDir, err)
			}
			if _, err := os.Stat(filepath.Join(workDir, "evil.js")); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("unpackDir(%s) escaped to the parent (Stat error = %v), want ErrNotExist", tc.label, err)
			}
			if subEntries, err := os.ReadDir(filepath.Join(workDir, "sub")); err == nil && len(subEntries) != 0 {
				t.Errorf("unpackDir(%s) left staging entries %v, want none", tc.label, subEntries)
			}
		})
	}
}

// @trap: not t.Parallel() because this test writes and execs a temp script; a concurrent
// test's fork() can inherit the open write FD and trigger Linux ETXTBSY (golang/go#22315)
//
// @invariant: concurrent fetchers close write FDs and chmod 0o755 before the publish, leaving one executable
// file with zero .fetch-* leftovers; exec runs after every fetch returned, so no sibling's open temp-file FD
// triggers Linux ETXTBSY
func TestConcurrentFetchesPublishOneExecutableThatRuns(t *testing.T) {
	const workers = 16
	script := []byte("#!/bin/sh\nprintf ok\n")
	sumHex := sumOf(script)
	fetchDir := t.TempDir()
	wantFetchPath := filepath.Join(fetchDir, sumHex, "race-tool")
	testCache := answering(http.StatusOK, string(script)).cache(fetchDir, "linux/arm64")

	fetchErrs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			fetchedPath, err := testCache.fetch("https://example.invalid/bin/race-tool", sumHex, 0o755)
			if err != nil {
				fetchErrs[i] = err
				return
			}
			if fetchedPath != wantFetchPath {
				fetchErrs[i] = fmt.Errorf("fetch path = %q, want %q", fetchedPath, wantFetchPath)
				return
			}
			info, err := os.Stat(fetchedPath)
			if err != nil {
				fetchErrs[i] = fmt.Errorf("stat(%s): %w", fetchedPath, err)
				return
			}
			if perm := info.Mode().Perm(); perm != 0o755 {
				fetchErrs[i] = fmt.Errorf("mode(%s) = %#o, want 0755", fetchedPath, perm)
			}
		})
	}
	wg.Wait()
	for i, err := range fetchErrs {
		if err != nil {
			t.Errorf("concurrent fetch worker %d: %v", i, err)
		}
	}
	leftFetch, err := os.ReadDir(filepath.Join(fetchDir, sumHex))
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", fetchDir, err)
	}
	if len(leftFetch) != 1 || leftFetch[0].Name() != "race-tool" {
		t.Errorf("fetch dir entries = %v, want [race-tool]", leftFetch)
	}
	if out, execErr := exec.Command(wantFetchPath).CombinedOutput(); execErr != nil || string(out) != "ok" {
		t.Errorf("exec(%s) = (%q, %v), want (\"ok\", nil)", wantFetchPath, out, execErr)
	}
}

// @invariant: concurrent unpackDir callers racing on os.Rename both succeed and leave zero .unpack-*
// directories behind
func TestConcurrentUnpackDirsLeaveOneDirectory(t *testing.T) {
	const workers = 16
	unpackRoot := t.TempDir()
	tgz := filepath.Join(unpackRoot, "pkg.tgz")
	seedTar(t, tgz, tarEntry{name: "package/a.js", body: "alpha"}, tarEntry{name: "package/sub/b.js", body: "beta"})
	destDir := filepath.Join(unpackRoot, "out", "package")

	unpackErrs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			got, unpackErr := unpackDir(tgz, destDir)
			if unpackErr != nil {
				unpackErrs[i] = unpackErr
				return
			}
			if got != destDir {
				unpackErrs[i] = fmt.Errorf("got %q, want %q", got, destDir)
			}
		})
	}
	wg.Wait()
	for i, unpackErr := range unpackErrs {
		if unpackErr != nil {
			t.Errorf("concurrent unpackDir worker %d: %v", i, unpackErr)
		}
	}
	if data := string(readFile(t, filepath.Join(destDir, "sub", "b.js"))); data != "beta" {
		t.Errorf("sub/b.js holds %q, want the archive's member", data)
	}
	leftUnpack, err := os.ReadDir(filepath.Join(unpackRoot, "out"))
	if err != nil {
		t.Fatalf("ReadDir(out): %v", err)
	}
	if len(leftUnpack) != 1 || leftUnpack[0].Name() != "package" {
		t.Errorf("unpack parent entries = %v, want [package]", leftUnpack)
	}
}

// @trap: not t.Parallel() because this test writes and execs a temp script; a concurrent
// test's fork() can inherit the open write FD and trigger Linux ETXTBSY (golang/go#22315)
//
// @external: a Tailwind standing in for the pinned binary, /bin/sh builtins only so the test needs no PATH on
// NixOS: it writes the output with its TMPDIR and KEEP_VAR, and fails when the output is a directory
const fakeTailwind = `#!/bin/sh
if [ "$1" != "-i" ] || [ "$3" != "-o" ] || [ "$5" != "--minify" ]; then
	printf 'unexpected args: %s\n' "$*" >&2
	exit 2
fi
if [ ! -f "$2" ]; then
	printf 'missing entry: %s\n' "$2" >&2
	exit 2
fi
: > "$TMPDIR/bun-addon.node"
printf 'tailwindcss v4.3.3 progress\n' >&2
if [ -d "$4" ]; then
	printf '   Error: EISDIR: illegal operation on a directory, open %s   \n' "$4" >&2
	exit 1
fi
printf '/* tmpdir=%s keep=%s */.px-8{padding-inline:2rem}' "$TMPDIR" "$KEEP_VAR" > "$4"
`

// @external: a cache with the fake Tailwind seeded at its pin, with a caller's TMPDIR and KEEP_VAR in its environment
func tailwindCache(t *testing.T) cache {
	t.Helper()
	cacheDir := t.TempDir()
	twPin := tailwindAssets["linux/arm64"]
	writeSeedFile(t, filepath.Join(cacheDir, twPin.sha256, path.Base(twPin.url)), []byte(fakeTailwind), 0o755)
	testCache := offline(t).cache(cacheDir, "linux/arm64")
	testCache.env = []string{"TMPDIR=" + t.TempDir(), "KEEP_VAR=present"}
	return testCache
}

// @invariant: RunTailwind runs the pinned binary (-i entry -o out --minify) with a TMPDIR of its own in place of
// the caller's, the rest of the environment kept, and removes that TMPDIR after
func TestRunTailwindRunsThePinnedBinaryWithItsOwnTMPDIR(t *testing.T) {
	testCache := tailwindCache(t)
	callerTmp := strings.TrimPrefix(testCache.env[0], "TMPDIR=")
	workDir := t.TempDir()
	entryPath := filepath.Join(workDir, "entry.css")
	writeSeedFile(t, entryPath, []byte(`@import "utilities.css";`), 0o644)
	outPath := filepath.Join(workDir, "out.css")

	if err := testCache.runTailwind(entryPath, outPath); err != nil {
		t.Fatalf("runTailwind(%s, %s) error = %v, want nil", entryPath, outPath, err)
	}
	const prefix, mid = "/* tmpdir=", " keep=present */.px-8{padding-inline:2rem}"
	outCSS := string(readFile(t, outPath))
	if !strings.HasPrefix(outCSS, prefix) || !strings.HasSuffix(outCSS, mid) {
		t.Fatalf("the output = %q, want %q...%q", outCSS, prefix, mid)
	}
	childTmp := strings.TrimSuffix(strings.TrimPrefix(outCSS, prefix), mid)
	if childTmp == "" || childTmp == callerTmp || !strings.HasPrefix(childTmp, os.TempDir()) {
		t.Errorf("the child's TMPDIR = %q, want a directory of its own, not the caller's %q", childTmp, callerTmp)
	}
	if _, statErr := os.Stat(childTmp); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("the child's TMPDIR %s is still there (Stat error = %v), want ErrNotExist after the run", childTmp, statErr)
	}
	if left, readErr := os.ReadDir(callerTmp); readErr != nil || len(left) != 0 {
		t.Errorf("the caller's TMPDIR holds %v (%v), want nothing", left, readErr)
	}
}

// @invariant: a Tailwind that fails fails the run with Tailwind's own output after the error, trimmed
func TestRunTailwindFailsWithTailwindsOutput(t *testing.T) {
	testCache := tailwindCache(t)
	workDir := t.TempDir()
	entryPath := filepath.Join(workDir, "entry.css")
	writeSeedFile(t, entryPath, []byte(`@import "utilities.css";`), 0o644)
	dirTarget := filepath.Join(workDir, "existing-dir")
	if err := os.Mkdir(dirTarget, 0o755); err != nil {
		t.Fatalf("Mkdir(%s): %v", dirTarget, err)
	}
	want := "tailwindcss: exit status 1\ntailwindcss v4.3.3 progress\n   Error: EISDIR: illegal operation on a directory, open " + dirTarget
	if err := testCache.runTailwind(entryPath, dirTarget); err == nil || err.Error() != want {
		t.Errorf("runTailwind(onto a directory) error = %v, want %q", err, want)
	}
}

// @external: an origin standing in for GitHub's or the registry's: the one answer it gives every request, and
// a count of the requests that came
type httpDouble struct {
	code   int
	body   string
	err    error
	hits   atomic.Int32
	forbid *testing.T
}

func answering(code int, body string) *httpDouble { return &httpDouble{code: code, body: body} }

func failing(err error) *httpDouble { return &httpDouble{err: err} }

// @invariant: a cache that must fetch nothing: a request that comes fails the test
func offline(t *testing.T) *httpDouble {
	t.Helper()
	return &httpDouble{forbid: t}
}

func (d *httpDouble) cache(dir, platform string) cache {
	return cache{dir: dir, platform: platform, client: &http.Client{Transport: d}, env: nil}
}

func (d *httpDouble) RoundTrip(req *http.Request) (*http.Response, error) {
	if d.forbid != nil {
		d.forbid.Errorf("unexpected HTTP request to %s", req.URL)
		return nil, errors.New("network disabled in offline test")
	}
	d.hits.Add(1)
	return &http.Response{
		StatusCode: d.code,
		Status:     fmt.Sprintf("%d %s", d.code, http.StatusText(d.code)),
		Body:       io.NopCloser(strings.NewReader(d.body)),
	}, d.err
}

// @external: a member of a tar archive the tests write
type tarEntry struct {
	name string
	body string
}

func makeTarGz(t *testing.T, entries ...tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for _, entry := range entries {
		hdr := &tar.Header{Name: entry.name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(entry.body))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar WriteHeader(%q): %v", entry.name, err)
		}
		if _, err := tw.Write([]byte(entry.body)); err != nil {
			t.Fatalf("tar Write(%q): %v", entry.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar Close: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip Close: %v", err)
	}
	return buf.Bytes()
}

// @external: an archive written where the cache would have fetched it
func seedTar(t *testing.T, tgz string, entries ...tarEntry) {
	t.Helper()
	writeSeedFile(t, tgz, makeTarGz(t, entries...), 0o644)
}

func writeSeedFile(t *testing.T, filePath string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(filePath), err)
	}
	if err := os.WriteFile(filePath, data, mode); err != nil {
		t.Fatalf("WriteFile(%s): %v", filePath, err)
	}
}

func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readFile(t *testing.T, filePath string) []byte {
	t.Helper()
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", filePath, err)
	}
	return data
}
