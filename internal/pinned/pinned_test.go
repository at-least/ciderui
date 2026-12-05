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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func forbidHTTP(t *testing.T) *http.Client {
	t.Helper()
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			t.Errorf("unexpected HTTP request to %s", req.URL)
			return nil, errors.New("network disabled in offline test")
		}),
	}
}

type tarEntry struct {
	name string
	body string
}

func makeTarGz(t *testing.T, entries []tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for _, entry := range entries {
		hdr := &tar.Header{
			Name:     entry.name,
			Typeflag: tar.TypeReg,
			Mode:     0o644,
			Size:     int64(len(entry.body)),
		}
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

func writeSeedFile(t *testing.T, filePath string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s): %v", filepath.Dir(filePath), err)
	}
	if err := os.WriteFile(filePath, data, mode); err != nil {
		t.Fatalf("WriteFile(%s): %v", filePath, err)
	}
}

func TestUnsupportedPlatform(t *testing.T) {
	t.Parallel()
	// @invariant: linux/amd64 is lab, which runs `ciderui css` alone: Tailwind is pinned there and no other
	// tool, the image being linux/arm64 and the host darwin/arm64
	if asset, err := resolvePlatform("Tailwind", tailwindAssets, "linux/amd64"); err != nil || asset.url == "" {
		t.Errorf("resolvePlatform(Tailwind, linux/amd64) = (%+v, %v), want a pin", asset, err)
	}
	for _, platform := range []string{"windows/amd64", "darwin/amd64", "linux/amd64"} {
		dir := filepath.Join(t.TempDir(), "cache")
		testCache := cache{
			dir:      dir,
			platform: platform,
			client:   forbidHTTP(t),
			env:      nil,
		}
		for _, tc := range []struct {
			tool string
			fn   func() (string, error)
		}{
			{tool: "Tailwind", fn: testCache.tailwind},
			{tool: "Zola", fn: testCache.zola},
			{tool: "Node", fn: testCache.node},
		} {
			if tc.tool == "Tailwind" && platform == "linux/amd64" {
				continue
			}
			got, err := tc.fn()
			wantErr := fmt.Sprintf("pinned: no %s binary pinned for %s", tc.tool, platform)
			if err == nil || err.Error() != wantErr || got != "" {
				t.Errorf("%s(%q) = (%q, %v), want (\"\", %q)", tc.tool, platform, got, err, wantErr)
			}
		}
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Cache.Dir %s stat = %v, want ErrNotExist on unsupported platform", dir, err)
		}
	}
}

func TestNPMURLAndCatalog(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		version string
		want    string
	}{
		{
			name:    "lucide-static",
			version: "1.61.0",
			want:    "https://registry.npmjs.org/lucide-static/-/lucide-static-1.61.0.tgz",
		},
		{
			name:    "jsdom",
			version: "31.0.1",
			want:    "https://registry.npmjs.org/jsdom/-/jsdom-31.0.1.tgz",
		},
		{
			name:    "@exodus/bytes",
			version: "1.16.0",
			want:    "https://registry.npmjs.org/@exodus%2fbytes/-/bytes-1.16.0.tgz",
		},
	} {
		if got := npmURL(tc.name, tc.version); got != tc.want {
			t.Errorf("npmURL(%q, %q) = %q, want %q", tc.name, tc.version, got, tc.want)
		}
	}

	if LucideVersion != "1.61.0" {
		t.Errorf("LucideVersion = %q, want %q", LucideVersion, "1.61.0")
	}
	if len(jsdomPkgs) != 28 {
		t.Errorf("len(jsdomPkgs) = %d, want 28", len(jsdomPkgs))
	}

	seen := make(map[string]bool, len(jsdomPkgs))
	for _, pkg := range jsdomPkgs {
		if seen[pkg.name] {
			t.Errorf("duplicate jsdomPkgs entry %q", pkg.name)
		}
		seen[pkg.name] = true
		if decoded, err := hex.DecodeString(pkg.sha256); err != nil || len(decoded) != sha256.Size || strings.ToLower(pkg.sha256) != pkg.sha256 {
			t.Errorf("jsdomPkgs[%q].sha256 = %q, want 64-char lowercase hex", pkg.name, pkg.sha256)
		}
	}
	for _, table := range []map[string]binAsset{tailwindAssets, zolaAssets, nodeAssets} {
		for platform, asset := range table {
			if decoded, err := hex.DecodeString(asset.sha256); err != nil || len(decoded) != sha256.Size || strings.ToLower(asset.sha256) != asset.sha256 {
				t.Errorf("asset[%q].sha256 = %q, want 64-char lowercase hex", platform, asset.sha256)
			}
		}
	}
}

func TestUtilitiesEntry(t *testing.T) {
	t.Parallel()
	got := UtilitiesEntry("/tmp/kit/utilities.css", `"/app/pages/*.go"`, `not "/app/pages/*_test.go"`, `inline("px-8 md:px-8")`)
	want := "@import \"/tmp/kit/utilities.css\";\n" +
		"@source \"/app/pages/*.go\";\n" +
		"@source not \"/app/pages/*_test.go\";\n" +
		"@source inline(\"px-8 md:px-8\");\n"
	if got != want {
		t.Errorf("UtilitiesEntry(...) =\n%s\nwant:\n%s", got, want)
	}

	gotEmpty := UtilitiesEntry("/tmp/kit/utilities.css")
	wantEmpty := "@import \"/tmp/kit/utilities.css\";\n"
	if gotEmpty != wantEmpty {
		t.Errorf("UtilitiesEntry(no sources) = %q, want %q", gotEmpty, wantEmpty)
	}
}

func TestWithTMPDIR(t *testing.T) {
	t.Parallel()
	orig := []string{"PATH=/usr/bin", "TMPDIR=/old/one", "TMPDIR_EXTRA=keep", "TMPDIR=/old/two"}
	before := slices.Clone(orig)
	got := withTMPDIR(orig, "/isolated/tw")
	want := []string{"PATH=/usr/bin", "TMPDIR_EXTRA=keep", "TMPDIR=/isolated/tw"}
	if !slices.Equal(got, want) {
		t.Errorf("withTMPDIR(%v, \"/isolated/tw\") = %v, want %v", before, got, want)
	}
	if !slices.Equal(orig, before) {
		t.Errorf("withTMPDIR mutated caller slice to %v, want %v", orig, before)
	}
}

func TestUserCache(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", xdg)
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

func TestFetchErrorsAndWarmCacheReadOnlySafety(t *testing.T) {
	t.Parallel()
	twAsset := tailwindAssets["linux/arm64"]

	// @invariant: non-200 HTTP status fails naming the URL and status without creating Dir
	statusDir := filepath.Join(t.TempDir(), "status-cache")
	statusCache := cache{
		dir:      statusDir,
		platform: "linux/arm64",
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusServiceUnavailable,
					Status:     "503 Service Unavailable",
					Body:       io.NopCloser(strings.NewReader("unavailable")),
				}, nil
			}),
		},
		env: nil,
	}
	if got, err := statusCache.tailwind(); err == nil || err.Error() != "pinned: fetch "+twAsset.url+": 503 Service Unavailable" || got != "" {
		t.Errorf("tailwind(503) = (%q, %v), want 503 fetch error", got, err)
	}
	if _, err := os.Stat(statusDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("tailwind(503) left %s: %v, want ErrNotExist", statusDir, err)
	}

	// @invariant: SHA-256 mismatch leaves neither destination file nor staging temp file
	badBody := "corrupt binary bytes"
	badSum := sha256.Sum256([]byte(badBody))
	badHex := hex.EncodeToString(badSum[:])
	mismatchDir := t.TempDir()
	mismatchCache := cache{
		dir:      mismatchDir,
		platform: "linux/arm64",
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Body:       io.NopCloser(strings.NewReader(badBody)),
				}, nil
			}),
		},
		env: nil,
	}
	wantMismatch := fmt.Sprintf("pinned: %s has sha256 %s, pinned %s", twAsset.url, badHex, twAsset.sha256)
	if got, err := mismatchCache.tailwind(); err == nil || err.Error() != wantMismatch || got != "" {
		t.Errorf("tailwind(bad sha256) = (%q, %v), want (\"\", %q)", got, err, wantMismatch)
	}
	entries, err := os.ReadDir(filepath.Join(mismatchDir, twAsset.sha256))
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", mismatchDir, err)
	}
	if len(entries) != 0 {
		t.Errorf("mismatch left entries %v in cache dir, want none", entries)
	}

	// @invariant: warm cache makes zero HTTP requests and zero chmod/write mutations
	payload := []byte("#!/bin/sh\necho ok\n")
	sum := sha256.Sum256(payload)
	sumHex := hex.EncodeToString(sum[:])
	var hits atomic.Int32
	warmDir := t.TempDir()
	coldCache := cache{
		dir:      warmDir,
		platform: "linux/arm64",
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				hits.Add(1)
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Body:       io.NopCloser(bytes.NewReader(payload)),
				}, nil
			}),
		},
		env: nil,
	}
	const assetURL = "https://example.invalid/bin/tool-linux-x64"
	dest, err := coldCache.fetch(assetURL, sumHex, 0o755)
	if err != nil {
		t.Fatalf("cold fetch(%s) error = %v, want nil", assetURL, err)
	}
	if gotHits := hits.Load(); gotHits != 1 {
		t.Errorf("cold fetch HTTP hits = %d, want 1", gotHits)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("Stat(%s): %v", dest, err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("fetched binary mode = %v, want executable", info.Mode())
	}

	parentDir := filepath.Dir(dest)
	if err = os.Chmod(dest, 0o555); err != nil {
		t.Fatalf("Chmod(%s, 0555): %v", dest, err)
	}
	if err = os.Chmod(parentDir, 0o555); err != nil {
		t.Fatalf("Chmod(%s, 0555): %v", parentDir, err)
	}
	t.Cleanup(func() {
		if chmodErr := os.Chmod(parentDir, 0o755); chmodErr != nil {
			t.Errorf("restore dir mode: %v", chmodErr)
		}
		if chmodErr := os.Chmod(dest, 0o755); chmodErr != nil {
			t.Errorf("restore file mode: %v", chmodErr)
		}
	})

	roCache := cache{
		dir:      warmDir,
		platform: "linux/arm64",
		client:   forbidHTTP(t),
		env:      nil,
	}
	gotDest, err := roCache.fetch(assetURL, sumHex, 0o755)
	if err != nil || gotDest != dest {
		t.Errorf("warm read-only fetch(%s) = (%q, %v), want (%q, nil)", assetURL, gotDest, err, dest)
	}
}

func TestUnpackFileZolaAndNode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testCache := cache{
		dir:      dir,
		platform: "linux/arm64",
		client:   forbidHTTP(t),
		env:      nil,
	}

	zolaPin := zolaAssets["linux/arm64"]
	zolaTgz := filepath.Join(dir, zolaPin.sha256, path.Base(zolaPin.url))
	writeSeedFile(t, zolaTgz, makeTarGz(t, []tarEntry{
		{name: "LICENSE", body: "MIT"},
		{name: "man/zola.1", body: ".TH ZOLA"},
		{name: "./zola", body: "fake-zola-bin"},
	}), 0o644)

	zolaBin, err := testCache.zola()
	wantZola := filepath.Join(dir, zolaPin.sha256, "zola")
	if err != nil || zolaBin != wantZola {
		t.Fatalf("zola() = (%q, %v), want (%q, nil)", zolaBin, err, wantZola)
	}
	zolaBytes, err := os.ReadFile(zolaBin)
	if err != nil || string(zolaBytes) != "fake-zola-bin" {
		t.Errorf("ReadFile(%s) = (%q, %v), want (\"fake-zola-bin\", nil)", zolaBin, zolaBytes, err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, zolaPin.sha256, "LICENSE")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("zola() extracted extra LICENSE file: %v", statErr)
	}
	if err = os.Remove(zolaTgz); err != nil {
		t.Fatalf("Remove(%s): %v", zolaTgz, err)
	}
	if got, zolaErr := testCache.zola(); zolaErr != nil || got != wantZola {
		t.Errorf("warm zola() without tarball = (%q, %v), want (%q, nil)", got, zolaErr, wantZola)
	}

	// @invariant: Node is pinned for the host alone, where test/axe runs it
	hostCache := cache{dir: dir, platform: "darwin/arm64", client: forbidHTTP(t), env: nil}
	nodePin := nodeAssets["darwin/arm64"]
	nodeTgz := filepath.Join(dir, nodePin.sha256, path.Base(nodePin.url))
	nodeRoot := path.Dir(nodePin.member)
	writeSeedFile(t, nodeTgz, makeTarGz(t, []tarEntry{
		{name: nodeRoot + "/README.md", body: "docs"},
		{name: nodePin.member, body: "fake-node-bin"},
		{name: nodeRoot + "/include/node.h", body: "headers"},
	}), 0o644)

	nodeBin, err := hostCache.node()
	wantNode := filepath.Join(dir, nodePin.sha256, "node")
	if err != nil || nodeBin != wantNode {
		t.Fatalf("Node() = (%q, %v), want (%q, nil)", nodeBin, err, wantNode)
	}
	nodeBytes, err := os.ReadFile(nodeBin)
	if err != nil || string(nodeBytes) != "fake-node-bin" {
		t.Errorf("ReadFile(%s) = (%q, %v), want (\"fake-node-bin\", nil)", nodeBin, nodeBytes, err)
	}

	missingTgz := filepath.Join(dir, "missing.tar.gz")
	writeSeedFile(t, missingTgz, makeTarGz(t, []tarEntry{{name: "other", body: "x"}}), 0o644)
	missingDest := filepath.Join(dir, "out-bin")
	if got, err := unpackFile(missingTgz, "bin/target", missingDest, 0o755); err == nil || got != "" {
		t.Errorf("unpackFile(missing member) = (%q, %v), want error", got, err)
	}
	if _, err := os.Stat(missingDest); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unpackFile(missing member) created %s: %v", missingDest, err)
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

// @invariant: the image's list fetches the browser half's tools with none of the host's present (no request is
// made for Node, Lucide or jsdom), and the host's list every tool: a missing one fails naming its URL
func TestUnpackDirPackagesJSDomAndFetchLists(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testCache := cache{
		dir:      dir,
		platform: "linux/arm64",
		client:   forbidHTTP(t),
		env:      nil,
	}

	twPin := tailwindAssets["linux/arm64"]
	writeSeedFile(t, filepath.Join(dir, twPin.sha256, path.Base(twPin.url)), []byte("tw"), 0o755)
	zolaPin := zolaAssets["linux/arm64"]
	writeSeedFile(t, filepath.Join(dir, zolaPin.sha256, "zola"), []byte("zola"), 0o755)
	writeSeedFile(t, filepath.Join(dir, axePkg.sha256, path.Base(npmURL(axePkg.name, axePkg.version))), makeTarGz(t, []tarEntry{
		{name: "./package/axe.min.js", body: "window.axe={}"},
	}), 0o644)

	if err := testCache.fetchEach(toolsFor("linux")); err != nil {
		t.Fatalf("fetchEach(the image's list) error = %v, want nil", err)
	}
	axeDir, axeErr := testCache.axe()
	if axeErr != nil {
		t.Fatalf("axe() error = %v, want nil", axeErr)
	}
	if data, readErr := os.ReadFile(filepath.Join(axeDir, "axe.min.js")); readErr != nil || string(data) != "window.axe={}" {
		t.Errorf("Axe axe.min.js = (%q, %v), want (\"window.axe={}\", nil)", data, readErr)
	}

	// @invariant: the host reads every tool: one its list lacks fails naming the URL, nothing downloaded
	hostDir := t.TempDir()
	host := func(client *http.Client) cache {
		return cache{dir: hostDir, platform: "darwin/arm64", client: client, env: nil}
	}
	hostCache := host(forbidHTTP(t))
	writeSeedFile(t, filepath.Join(hostDir, tailwindAssets["darwin/arm64"].sha256, path.Base(tailwindAssets["darwin/arm64"].url)), []byte("tw"), 0o755)
	writeSeedFile(t, filepath.Join(hostDir, zolaAssets["darwin/arm64"].sha256, "zola"), []byte("zola"), 0o755)
	writeSeedFile(t, filepath.Join(hostDir, axePkg.sha256, path.Base(npmURL(axePkg.name, axePkg.version))), makeTarGz(t, []tarEntry{
		{name: "./package/axe.min.js", body: "window.axe={}"},
	}), 0o644)
	lucideURL := npmURL(lucidePkg.name, lucidePkg.version)
	var hits atomic.Int32
	shortCache := host(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			hits.Add(1)
			return nil, errors.New("offline")
		}),
	})
	wantShort := `pinned: Get "` + lucideURL + `": offline`
	if err := shortCache.fetchEach(toolsFor("darwin")); err == nil || err.Error() != wantShort {
		t.Errorf("fetchEach(the host's list) without Lucide = %v, want %q", err, wantShort)
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("fetchEach(the host's list) without Lucide made %d requests, want 1", got)
	}

	writeSeedFile(t, filepath.Join(hostDir, lucidePkg.sha256, path.Base(lucideURL)), makeTarGz(t, []tarEntry{
		{name: "package/package.json", body: `{"version":"1.61.0"}`},
		{name: "package/icons/check.svg", body: "<svg/>"},
	}), 0o644)
	writeSeedFile(t, filepath.Join(hostDir, nodeAssets["darwin/arm64"].sha256, "node"), []byte("node"), 0o755)

	// @invariant: pre-existing node_modules/<pkg> skips fetch and tar extraction, while
	// non-"package" single top-level archive directories unpack cleanly to node_modules/<pkg>
	treeDir := filepath.Join(hostDir, "jsdom-"+jsdomVersion)
	for i, pkg := range jsdomPkgs {
		if i == 0 {
			writeSeedFile(t, filepath.Join(treeDir, "node_modules", pkg.name, "index.js"), []byte("warm-"+pkg.name), 0o644)
			continue
		}
		rootName := "package"
		if i%2 == 1 {
			rootName = "custom-root"
		}
		tgz := filepath.Join(hostDir, pkg.sha256, path.Base(npmURL(pkg.name, pkg.version)))
		writeSeedFile(t, tgz, makeTarGz(t, []tarEntry{
			{name: rootName + "/index.js", body: "mod-" + pkg.name},
		}), 0o644)
	}

	if err := hostCache.fetchEach(toolsFor("darwin")); err != nil {
		t.Fatalf("fetchEach(the host's list) error = %v, want nil", err)
	}
	lucideDir, err := hostCache.lucide()
	if err != nil {
		t.Fatalf("lucide() error = %v, want nil", err)
	}
	if data, readErr := os.ReadFile(filepath.Join(lucideDir, "icons", "check.svg")); readErr != nil || string(data) != "<svg/>" {
		t.Errorf("Lucide check.svg = (%q, %v), want (\"<svg/>\", nil)", data, readErr)
	}
	gotTree, err := hostCache.jsdom()
	if err != nil || gotTree != treeDir {
		t.Fatalf("JSDom() = (%q, %v), want (%q, nil)", gotTree, err, treeDir)
	}
	for i, pkg := range jsdomPkgs {
		wantBody := "mod-" + pkg.name
		if i == 0 {
			wantBody = "warm-" + pkg.name
		}
		modFile := filepath.Join(gotTree, "node_modules", filepath.FromSlash(pkg.name), "index.js")
		data, err := os.ReadFile(modFile)
		if err != nil || string(data) != wantBody {
			t.Errorf("ReadFile(%s) = (%q, %v), want (%q, nil)", modFile, data, err, wantBody)
		}
	}
}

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
		workDir := t.TempDir()
		tgz := filepath.Join(workDir, "bad.tgz")
		writeSeedFile(t, tgz, makeTarGz(t, tc.entries), 0o644)
		destDir := filepath.Join(workDir, "sub", "package")
		if got, err := unpackDir(tgz, destDir); err == nil || got != "" {
			t.Errorf("unpackDir(%s) = (%q, %v), want error", tc.label, got, err)
		}
		if _, err := os.Stat(destDir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("unpackDir(%s) left %s: %v", tc.label, destDir, err)
		}
		if _, err := os.Stat(filepath.Join(workDir, "evil.js")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("unpackDir(%s) escaped to parent dir: %v", tc.label, err)
		}
		if subEntries, err := os.ReadDir(filepath.Join(workDir, "sub")); err == nil && len(subEntries) != 0 {
			t.Errorf("unpackDir(%s) left staging entries %v, want none", tc.label, subEntries)
		}
	}
}

// @trap: not t.Parallel() because this test writes and execs a temp script; a concurrent
// test's fork() can inherit the open write FD and trigger Linux ETXTBSY (golang/go#22315)
func TestConcurrentFetchAndUnpackDir(t *testing.T) {
	const workers = 16

	// @invariant: concurrent fetchers close write FDs and chmod 0o755 before atomic publish,
	// leaving one executable file with zero .fetch-* leftovers; exec runs after wg.Wait so
	// sibling goroutines' open temp-file FDs cannot trigger Linux ETXTBSY (golang/go#22315)
	script := []byte("#!/bin/sh\nprintf ok\n")
	sum := sha256.Sum256(script)
	sumHex := hex.EncodeToString(sum[:])
	fetchDir := t.TempDir()
	wantFetchPath := filepath.Join(fetchDir, sumHex, "race-tool")
	testCache := cache{
		dir:      fetchDir,
		platform: "linux/arm64",
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Body:       io.NopCloser(bytes.NewReader(script)),
				}, nil
			}),
		},
		env: nil,
	}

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

	// @invariant: concurrent unpackDir callers racing on os.Rename both succeed and leave
	// zero .unpack-* directories behind
	unpackRoot := t.TempDir()
	tgz := filepath.Join(unpackRoot, "pkg.tgz")
	writeSeedFile(t, tgz, makeTarGz(t, []tarEntry{
		{name: "package/a.js", body: "alpha"},
		{name: "package/sub/b.js", body: "beta"},
	}), 0o644)
	destDir := filepath.Join(unpackRoot, "out", "package")

	unpackErrs := make([]error, workers)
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
	if data, readErr := os.ReadFile(filepath.Join(destDir, "sub", "b.js")); readErr != nil || string(data) != "beta" {
		t.Errorf("ReadFile(sub/b.js) = (%q, %v), want (\"beta\", nil)", data, readErr)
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
func TestRunTailwindSuccessAndFailure(t *testing.T) {
	cacheDir := t.TempDir()
	callerTmp := t.TempDir()
	twPin := tailwindAssets["linux/arm64"]
	fakeBin := filepath.Join(cacheDir, twPin.sha256, path.Base(twPin.url))

	// @invariant: uses POSIX /bin/sh builtins only so the test needs no PATH on NixOS
	fakeScript := `#!/bin/sh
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
	writeSeedFile(t, fakeBin, []byte(fakeScript), 0o755)

	testCache := cache{
		dir:      cacheDir,
		platform: "linux/arm64",
		client:   forbidHTTP(t),
		env:      []string{"TMPDIR=" + callerTmp, "KEEP_VAR=present"},
	}

	workDir := t.TempDir()
	entryPath := filepath.Join(workDir, "entry.css")
	writeSeedFile(t, entryPath, []byte(`@import "utilities.css";`), 0o644)
	outPath := filepath.Join(workDir, "out.css")

	if err := testCache.runTailwind(entryPath, outPath); err != nil {
		t.Fatalf("runTailwind(success) error = %v, want nil", err)
	}
	outBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", outPath, err)
	}
	outCSS := string(outBytes)
	const prefix = "/* tmpdir="
	const mid = " keep=present */.px-8{padding-inline:2rem}"
	if !strings.HasPrefix(outCSS, prefix) || !strings.HasSuffix(outCSS, mid) {
		t.Fatalf("RunTailwind output = %q, want %q...%q", outCSS, prefix, mid)
	}
	childTmp := strings.TrimSuffix(strings.TrimPrefix(outCSS, prefix), mid)
	if childTmp == "" || childTmp == callerTmp {
		t.Errorf("child TMPDIR = %q, want isolated dir distinct from %q", childTmp, callerTmp)
	}
	if _, statErr := os.Stat(childTmp); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("child TMPDIR %s stat = %v, want ErrNotExist after RunTailwind returns", childTmp, statErr)
	}
	if left, readErr := os.ReadDir(callerTmp); readErr != nil || len(left) != 0 {
		t.Errorf("caller TMPDIR entries = %v (%v), want empty", left, readErr)
	}

	dirTarget := filepath.Join(workDir, "existing-dir")
	if err = os.Mkdir(dirTarget, 0o755); err != nil {
		t.Fatalf("Mkdir(%s): %v", dirTarget, err)
	}
	err = testCache.runTailwind(entryPath, dirTarget)
	wantErr := "tailwindcss: exit status 1\ntailwindcss v4.3.3 progress\n   Error: EISDIR: illegal operation on a directory, open " + dirTarget
	if err == nil || err.Error() != wantErr {
		t.Errorf("RunTailwind(EISDIR) error = %v, want %q", err, wantErr)
	}
}
