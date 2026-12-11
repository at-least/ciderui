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
	lucidePkg = npmPkg{name: "lucide-static", version: LucideVersion, sha256: "62773cd2ee411ad2e37c1973d1e4c4b49f9a6c57da6b5d5d0abca08756ba75f1"}
	// package.json's, which the TypeScript sweeps read: one axe-core in both halves
	axePkg = npmPkg{name: "axe-core", version: "4.14.1", sha256: "e6b0ce02b84d892e2e33e403485e7f3d6c29e2be6df65daf44d89ba564139745"}
)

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

func (c Cache) FetchLucide() (string, error) {
	return c.ensurePkg(lucidePkg, filepath.Join(c.dir, lucidePkg.sha256, "package"))
}

func (c Cache) FetchAxe() (string, error) {
	return c.ensurePkg(axePkg, filepath.Join(c.dir, axePkg.sha256, "package"))
}

// the test image (Linux) runs the browser half alone, which reads Tailwind, Zola and axe, and needs no Lucide: only
// the host's build-lucide reads it. The host (a Mac) runs the gate's own checks too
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

func (c Cache) FetchZola() (Program, error) { return c.program(c.fetchZola) }

func (c Cache) program(fetch func() (string, error)) (Program, error) {
	bin, err := fetch()
	if err != nil {
		return Program{}, err
	}
	return Program{bin: bin, env: c.env}, nil
}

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

func npmURL(name, version string) string {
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
