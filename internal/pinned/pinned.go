package pinned

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

const LucideVersion = "1.61.0"

const (
	// one version builds dist/ and, through `ciderui css`, a site's own
	// utilities, so the two sheets cannot part
	tailwindVersion = "4.3.3"

	// the theme's min_version (zola/theme.toml): its checks build with the
	// oldest Zola a site may use
	zolaVersion = "0.23.6"

	nodeVersion  = "26.13.1"
	jsdomVersion = "31.0.1"
)

type binAsset struct {
	url    string
	sha256 string
	member string
}

type npmPkg struct {
	name    string
	version string
	sha256  string
}

// sums are the upstream release SHA-256 digests for each platform archive or binary
var (
	tailwindAssets = map[string]binAsset{
		"linux/amd64":  {url: "https://github.com/tailwindlabs/tailwindcss/releases/download/v" + tailwindVersion + "/tailwindcss-linux-x64", sha256: "dc61b3ac6b8c9ca874c0cc4c57b2409791a64c5540404ca5f5367360babc313a"},
		"linux/arm64":  {url: "https://github.com/tailwindlabs/tailwindcss/releases/download/v" + tailwindVersion + "/tailwindcss-linux-arm64", sha256: "55fd0b241214eff3de1e8ee4f22796662f2d2e7a49bcfca7477cfd0bac398195"},
		"darwin/arm64": {url: "https://github.com/tailwindlabs/tailwindcss/releases/download/v" + tailwindVersion + "/tailwindcss-macos-arm64", sha256: "cdf646702987a743464dff4d9c60fd4480d1c1e73dd819a9a67f1078815dce9d"},
	}
	zolaAssets = map[string]binAsset{
		"linux/arm64":  {url: "https://github.com/getzola/zola/releases/download/v" + zolaVersion + "/zola-v" + zolaVersion + "-aarch64-unknown-linux-gnu.tar.gz", sha256: "266448fffbf7c7004ca399d0e76dd699541771096d8a42aede98cebe2a029d02", member: "zola"},
		"darwin/arm64": {url: "https://github.com/getzola/zola/releases/download/v" + zolaVersion + "/zola-v" + zolaVersion + "-aarch64-apple-darwin.tar.gz", sha256: "cbffbd29b3f59c3f52633507c8cb945a7a02d8b1399b43b235f5932912297aa3", member: "zola"},
	}
	nodeAssets = map[string]binAsset{
		"darwin/arm64": {url: "https://nodejs.org/dist/v" + nodeVersion + "/node-v" + nodeVersion + "-darwin-arm64.tar.gz", sha256: "aec2514ea1ceb2ba52455e9ec65986f6749a06dd759e5db2a72e6889668c9735", member: "node-v" + nodeVersion + "-darwin-arm64/bin/node"},
	}
	lucidePkg = npmPkg{name: "lucide-static", version: LucideVersion, sha256: "62773cd2ee411ad2e37c1973d1e4c4b49f9a6c57da6b5d5d0abca08756ba75f1"}
	axePkg    = npmPkg{name: "axe-core", version: "4.14.0", sha256: "2277b0a3ef47af9b52497faa3e71598e86e0a0e5e6eb295207a5657ede4709af"}
)

// jsdom's full dependency tree at jsdomVersion, resolved so every package's version range holds in a flat node_modules
var jsdomPkgs = []npmPkg{
	{name: "jsdom", version: jsdomVersion, sha256: "53b0b47dbcebe37833e4cbcf162d9fc628a038eeddcb1e68255a4957381da109"},
	{name: "@exodus/bytes", version: "1.16.0", sha256: "bc5282c79f68d01e1516385aee4ffbe6ba955f023e685f3cf2fd3ffcb00c8841"},
	{name: "bcp-47", version: "2.1.2", sha256: "d7100614c780c98e9e28e1c0237771f8ef097eaa9b743ea84771cd6cdc0775ea"},
	{name: "is-alphabetical", version: "2.0.1", sha256: "85dddfd165e6ac37b3229c3b1c181b92d1fdde68fd5a46acf8b14696c9729f81"},
	{name: "is-alphanumerical", version: "2.0.1", sha256: "b6f98de1bfab7ed76025357018b57593bacd2d177985cd04bbd2a5059d3ea92b"},
	{name: "is-decimal", version: "2.0.1", sha256: "62b6375ccb0869ca7c26ccb1e5049de4c4f272157894360b50cf8466fc4c1beb"},
	{name: "bcp-47-match", version: "2.0.3", sha256: "7e6ccde5bbfe3e633dd154fe74ca2130caf1de11b640febada3fce2852cd1ce6"},
	{name: "data-urls", version: "8.0.0", sha256: "8a63ac9cde6d1c8e207769473c4cc5d19d5623f320431864a683bd368652da20"},
	{name: "whatwg-mimetype", version: "5.0.0", sha256: "381cefd6ed7b22bff38372719eb71c037b7554ad798ab71b8fd605763c37aed8"},
	{name: "whatwg-url", version: "17.3.0", sha256: "e12439d177634a6570ac58b762bcb3e34fb7631ff4922a7b0a9628a8acf6d70b"},
	{name: "tr46", version: "7.0.0", sha256: "71ae6e18972e8cccfb5fe09a5e1a47ad2897e8e13c9c10029168e8fa4a03c71d"},
	{name: "punycode", version: "2.3.1", sha256: "e4ce59f9fbac44349abab87279ab658f6b4614916bec5e088ae3be9323e193bb"},
	{name: "webidl-conversions", version: "8.0.1", sha256: "016809c2063e0f2066d11deec4fa7d563455b454fab66c3563ab5b52cccbb9e9"},
	{name: "decimal.js", version: "10.6.0", sha256: "433210122e8149972f64054c54b0ce0872e5f15a3c5835aab57ff1a8e6d071b1"},
	{name: "html-encoding-sniffer", version: "7.0.0", sha256: "eb8d28f85e3fff74434b29557c4fc66b6039f8f92d3e812492426a54c8368a7a"},
	{name: "is-potential-custom-element-name", version: "1.0.1", sha256: "b6e425bb136422af133754814046a640c1573349755c63130c424abcee398621"},
	{name: "lru-cache", version: "11.5.4", sha256: "4d7302945be1fe13be399cfc95a901221a7d9ec45a61d2c381eae5d42cd60923"},
	{name: "parse5", version: "8.1.1", sha256: "d5de6c6b89fb1bd6574cb236d19a19f6635a6630e41f127a88b72c177f6ca321"},
	{name: "entities", version: "9.0.0", sha256: "f93f36ae30dbc07243b5ca8e060dee3713fc60968a9475715606c54fa48b48d9"},
	{name: "parse5-parser-stream", version: "8.1.1", sha256: "9783fa8800fabd715c524ca8e7e600c93ad2afa9279abfccc4995b2957b97a70"},
	{name: "saxes", version: "6.0.0", sha256: "1cdf52fbbe1ccbd175c365d2b8e63f46e590e74aff23fa6a44a6ec51522e96db"},
	{name: "xmlchars", version: "2.2.0", sha256: "bdf900298963e4bd95b76aa95e96d29f05687e6ae662d617061778267b576da8"},
	{name: "tough-cookie", version: "6.1.0", sha256: "e1e5627d3651f97ba6e760bf4628cb0736ad1a2fed3e371fa3b6e2af5b850676"},
	{name: "tldts", version: "7.6.4", sha256: "238277d11177dc599bf8e4e12fc2f266a6613ac1956c042590e22ae9ab8a507f"},
	{name: "tldts-core", version: "7.6.4", sha256: "65b36e2a76189c163e44f81ca662ec77ee06e3252d8620b38a9a809691de98f5"},
	{name: "undici", version: "8.14.0", sha256: "e41288e92a03127b8a420325f8bed0675a83be0b5a2aef0d94d2a6b12a13470d"},
	{name: "w3c-xmlserializer", version: "6.0.0", sha256: "39f71a0e53077678990e1d339a1d9f18c5212737e349fbbd61da37c3e97286a1"},
	{name: "xml-name-validator", version: "5.0.0", sha256: "3d40b1428dae32a6328ea20543abaafb72101a2652a95f43ec8757fef213f0be"},
}

type Cache struct {
	dir      string
	platform string
	client   *http.Client
	env      []string
}

func New(dir string, env []string, client *http.Client) *Cache {
	return &Cache{
		dir:      filepath.Join(dir, "ciderui"),
		platform: runtime.GOOS + "/" + runtime.GOARCH,
		client:   client,
		env:      env,
	}
}

func (c Cache) fetchTailwind() (string, error) {
	asset, err := resolvePlatform("Tailwind", tailwindAssets, c.platform)
	if err != nil {
		return "", err
	}
	return c.fetch(asset.url, asset.sha256, 0o755)
}

func (c Cache) fetchZola() (string, error) { return c.archivedBin("Zola", zolaAssets) }

func (c Cache) fetchNode() (string, error) { return c.archivedBin("Node", nodeAssets) }

func (c Cache) FetchLucide() (string, error) {
	return c.ensurePkg(lucidePkg, filepath.Join(c.dir, lucidePkg.sha256, "package"))
}

func (c Cache) FetchAxe() (string, error) {
	return c.ensurePkg(axePkg, filepath.Join(c.dir, axePkg.sha256, "package"))
}

func (c Cache) FetchJSDom() (string, error) {
	tree := jsdomTree(c.dir, jsdomPkgs)
	for _, pkg := range jsdomPkgs {
		if _, err := c.ensurePkg(pkg, filepath.Join(tree, "node_modules", filepath.FromSlash(pkg.name))); err != nil {
			return "", err
		}
	}
	return tree, nil
}

func jsdomTree(dir string, pkgs []npmPkg) string {
	sum := sha256.New()
	for _, pkg := range pkgs {
		fmt.Fprintf(sum, "%s@%s %s\n", pkg.name, pkg.version, pkg.sha256)
	}
	return filepath.Join(dir, "jsdom-"+hex.EncodeToString(sum.Sum(nil)))
}

// the test image (Linux) runs the browser half alone, which reads Tailwind, Zola and axe: Node, Lucide and jsdom it
// could not run. The host (a Mac) runs the gate's own checks too, which read all six
type tool struct {
	name  string
	fetch func(Cache) (string, error)
}

var imageTools = toolList{
	{name: "tailwind", fetch: Cache.fetchTailwind},
	{name: "zola", fetch: Cache.fetchZola},
	{name: "axe", fetch: Cache.FetchAxe},
}

var hostTools = toolList{
	{name: "tailwind", fetch: Cache.fetchTailwind},
	{name: "zola", fetch: Cache.fetchZola},
	{name: "lucide", fetch: Cache.FetchLucide},
	{name: "axe", fetch: Cache.FetchAxe},
	{name: "node", fetch: Cache.fetchNode},
	{name: "jsdom", fetch: Cache.FetchJSDom},
}

type toolList []tool

func (l toolList) names() []string {
	names := make([]string, len(l))
	for i, tool := range l {
		names[i] = tool.name
	}
	return names
}

func (c Cache) fetchEach(tools toolList) error {
	for _, tool := range tools {
		if _, err := tool.fetch(c); err != nil {
			return err
		}
	}
	return nil
}

// the host (a Mac) fetches the host's list, the image (Linux) the image's: no other system runs a check
func toolsFor(platform string) toolList {
	if goos, _, _ := strings.Cut(platform, "/"); goos == "darwin" {
		return hostTools
	}
	return imageTools
}

// every tool this machine's checks read, so that no check downloads one in the middle of its run
func (c Cache) Fetch() error { return c.fetchEach(toolsFor(c.platform)) }

// Tailwind is the pinned Tailwind CLI, fetched; Run downloads nothing
type Tailwind struct {
	bin string
	env []string
}

// FetchTailwind fetches the pinned Tailwind where the cache lacks it
func (c Cache) FetchTailwind() (Tailwind, error) {
	bin, err := c.fetchTailwind()
	if err != nil {
		return Tailwind{}, err
	}
	return Tailwind{bin: bin, env: c.env}, nil
}

func (t Tailwind) Run(entryPath, outPath string) error {
	// Tailwind's standalone Bun binary extracts .node addons into TMPDIR without
	// O_EXCL, colliding when parallel processes share /tmp; progress prints on stderr
	tmpDir, err := os.MkdirTemp("", "ciderui-tw-*")
	if err != nil {
		return fmt.Errorf("pinned: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	cmd := exec.Command(t.bin, "-i", entryPath, "-o", outPath, "--minify")
	cmd.Env = withTMPDIR(t.env, tmpDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("tailwindcss: %w\n%s", err, msg)
		}
		return fmt.Errorf("tailwindcss: %w", err)
	}
	return nil
}

// Program is a pinned binary, fetched, run in the cache's environment; Run downloads nothing
type Program struct {
	bin string
	env []string
}

// FetchNode fetches the pinned Node where the cache lacks it
func (c Cache) FetchNode() (Program, error) { return c.program(c.fetchNode) }

// FetchZola fetches the pinned Zola where the cache lacks it
func (c Cache) FetchZola() (Program, error) { return c.program(c.fetchZola) }

func (c Cache) program(fetch func() (string, error)) (Program, error) {
	bin, err := fetch()
	if err != nil {
		return Program{}, err
	}
	return Program{bin: bin, env: c.env}, nil
}

// Run returns what the program wrote to stdout and stderr together
func (p Program) Run(args ...string) ([]byte, error) {
	cmd := exec.Command(p.bin, args...)
	cmd.Env = p.env
	return cmd.CombinedOutput()
}

func UtilitiesEntry(utilities string, sources ...string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "@import %q;\n", utilities)
	for _, source := range sources {
		fmt.Fprintf(&builder, "@source %s;\n", source)
	}
	return builder.String()
}

func resolvePlatform(tool string, assets map[string]binAsset, platform string) (binAsset, error) {
	asset, ok := assets[platform]
	if !ok {
		return binAsset{}, fmt.Errorf("pinned: no %s binary pinned for %s", tool, platform)
	}
	return asset, nil
}

// the npm registry serves scoped tarballs at /@scope%2fpkg/-/pkg-version.tgz
func npmURL(name, version string) string {
	if scope, pkg, ok := strings.Cut(name, "/"); ok {
		return "https://registry.npmjs.org/" + scope + "%2f" + pkg + "/-/" + pkg + "-" + version + ".tgz"
	}
	return "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"
}

func withTMPDIR(env []string, tmpDir string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, "TMPDIR=") {
			out = append(out, kv)
		}
	}
	return append(out, "TMPDIR="+tmpDir)
}

func (c Cache) archivedBin(tool string, assets map[string]binAsset) (string, error) {
	asset, err := resolvePlatform(tool, assets, c.platform)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(c.dir, asset.sha256, path.Base(asset.member))
	if _, statErr := os.Stat(dest); statErr == nil {
		return dest, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("pinned: %w", statErr)
	}
	tgz, err := c.fetch(asset.url, asset.sha256, 0o644)
	if err != nil {
		return "", err
	}
	return unpackFile(tgz, asset.member, dest, 0o755)
}

func (c Cache) ensurePkg(pkg npmPkg, destDir string) (string, error) {
	exists, err := dirExists(destDir)
	if err != nil {
		return "", err
	}
	if exists {
		return destDir, nil
	}
	tgz, err := c.fetch(npmURL(pkg.name, pkg.version), pkg.sha256, 0o644)
	if err != nil {
		return "", err
	}
	return unpackDir(tgz, destDir)
}

func (c Cache) fetch(url, sha256Hex string, mode fs.FileMode) (string, error) {
	dir := filepath.Join(c.dir, sha256Hex)
	dest := filepath.Join(dir, path.Base(url))
	if _, statErr := os.Stat(dest); statErr == nil {
		return dest, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("pinned: %w", statErr)
	}

	res, err := c.client.Get(url)
	if err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("pinned: fetch %s: %s", url, res.Status)
	}

	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	// chmod and close before rename: a warm cache never mutates permissions, and
	// closing the write FD before rename prevents ETXTBSY when a concurrent caller execs dest
	tmp, err := os.CreateTemp(dir, ".fetch-*")
	if err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, sum), res.Body); err != nil {
		tmp.Close()
		return "", fmt.Errorf("pinned: fetch %s: %w", url, err)
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != sha256Hex {
		tmp.Close()
		return "", fmt.Errorf("pinned: %s has sha256 %s, pinned %s", url, got, sha256Hex)
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return "", fmt.Errorf("pinned: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	if err := publishFile(tmpName, dest); err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	return dest, nil
}

func unpackFile(tarballPath, member, dest string, mode fs.FileMode) (string, error) {
	if _, statErr := os.Stat(dest); statErr == nil {
		return dest, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("pinned: %w", statErr)
	}

	archiveFile, err := os.Open(tarballPath)
	if err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	defer archiveFile.Close()
	gz, err := gzip.NewReader(archiveFile)
	if err != nil {
		return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
	}
	archive := tar.NewReader(gz)
	for {
		hdr, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return "", fmt.Errorf("pinned: unpack %s: %s not found in archive", tarballPath, member)
		}
		if err != nil {
			return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if memberName(hdr.Name) != member {
			continue
		}
		if err = os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		tmp, err := os.CreateTemp(filepath.Dir(dest), ".unpack-*")
		if err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		tmpName := tmp.Name()
		defer os.Remove(tmpName)
		if _, err := io.Copy(tmp, archive); err != nil {
			tmp.Close()
			return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
		}
		if err := tmp.Chmod(mode); err != nil {
			tmp.Close()
			return "", fmt.Errorf("pinned: %w", err)
		}
		if err := tmp.Close(); err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		if err := publishFile(tmpName, dest); err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		return dest, nil
	}
}

// link(2) never replaces an already-published dest, preventing a racing
// goroutine's fork() from inheriting a write FD to an inode that Rename swaps onto dest
func publishFile(tmpName, dest string) error {
	err := os.Link(tmpName, dest)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return nil
	}
	return os.Rename(tmpName, dest)
}

func unpackDir(tarballPath, destDir string) (string, error) {
	exists, err := dirExists(destDir)
	if err != nil {
		return "", err
	}
	if exists {
		return destDir, nil
	}

	archiveFile, err := os.Open(tarballPath)
	if err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	defer archiveFile.Close()
	gz, err := gzip.NewReader(archiveFile)
	if err != nil {
		return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
	}
	if err = os.MkdirAll(filepath.Dir(destDir), 0o755); err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	tmpRoot, err := os.MkdirTemp(filepath.Dir(destDir), ".unpack-*")
	if err != nil {
		return "", fmt.Errorf("pinned: %w", err)
	}
	defer os.RemoveAll(tmpRoot)

	var topDir string
	archive := tar.NewReader(gz)
	for {
		hdr, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		first, rel, ok := packagePath(hdr.Name)
		if !ok {
			return "", fmt.Errorf("pinned: unpack %s: invalid archive path %q", tarballPath, hdr.Name)
		}
		if topDir == "" {
			topDir = first
		} else if first != topDir {
			return "", fmt.Errorf("pinned: unpack %s: multiple top-level directories (%q and %q)", tarballPath, topDir, first)
		}
		outFile := filepath.Join(tmpRoot, topDir, filepath.FromSlash(rel))
		if err = os.MkdirAll(filepath.Dir(outFile), 0o755); err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		outHandle, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
		if _, err := io.Copy(outHandle, archive); err != nil {
			outHandle.Close()
			return "", fmt.Errorf("pinned: unpack %s: %w", tarballPath, err)
		}
		if err := outHandle.Close(); err != nil {
			return "", fmt.Errorf("pinned: %w", err)
		}
	}
	if topDir == "" {
		return "", fmt.Errorf("pinned: unpack %s: archive contains no files", tarballPath)
	}
	// POSIX rename onto a non-empty destDir placed by a concurrent process
	// fails with ENOTEMPTY/EEXIST; destDir is complete whenever it exists
	if err := os.Rename(filepath.Join(tmpRoot, topDir), destDir); err != nil {
		if exists, statErr := dirExists(destDir); statErr != nil || !exists {
			return "", errors.Join(fmt.Errorf("pinned: %w", err), statErr)
		}
	}
	return destDir, nil
}

func memberName(name string) string { return filepath.ToSlash(strings.TrimPrefix(name, "./")) }

// packagePath splits an archive member's name into its top directory and its path under it; not ok for a name
// with no directory, or one that would leave it
func packagePath(name string) (top, rel string, ok bool) {
	top, rel, ok = strings.Cut(memberName(name), "/")
	if !ok || top == "" || top == "." || top == ".." || !fs.ValidPath(rel) || rel == "." {
		return "", "", false
	}
	return top, rel, true
}

// dirExists is false for a path with nothing there, and an error where it could not look or something other than a
// directory is there
func dirExists(dirPath string) (bool, error) {
	info, err := os.Stat(dirPath)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("pinned: %w", err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("pinned: %s is no directory", dirPath)
	}
	return true, nil
}
