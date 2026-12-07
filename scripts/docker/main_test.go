package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const runDockerMain = "DOCKER_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runDockerMain) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runSubprocess(t *testing.T, extraEnv []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	var env []string
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "UPDATE_GOLDEN=") && !strings.HasPrefix(entry, "CIDERUI_CHROME=") && !strings.HasPrefix(entry, runDockerMain+"=") {
			env = append(env, entry)
		}
	}
	cmd.Env = append(env, extraEnv...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run subprocess %v: %v", args, err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func TestMainRefusesUpdateGoldenButOneOnStderrAndExitsTwo(t *testing.T) {
	for _, value := range []string{"true", "0"} {
		// no docker on the subprocess's PATH: were the refusal dropped, nothing could start
		code, stdout, stderr := runSubprocess(t, []string{runDockerMain + "=1", "UPDATE_GOLDEN=" + value, "PATH=" + t.TempDir()}, "go", "test", "./components/site/btn")
		if want := "docker: UPDATE_GOLDEN=" + value + " is refused: a record is re-recorded by UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser <package>\n"; code != 2 || stdout != "" || stderr != want {
			t.Errorf("UPDATE_GOLDEN=%q: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q stderr=%q", value, code, stdout, stderr, "", want)
		}
	}
}

// CIDERUI_CHROME=true read as off builds the image without Chrome, and the probe then fails for a browser
// it was told it had
func TestMainRefusesChromeButOneOnStderrAndExitsTwo(t *testing.T) {
	for _, value := range []string{"true", "0"} {
		// no docker on the subprocess's PATH: were the refusal dropped, nothing could start
		code, stdout, stderr := runSubprocess(t, []string{runDockerMain + "=1", "CIDERUI_CHROME=" + value, "PATH=" + t.TempDir()}, "go", "run", "./reference/apple.com")
		if want := "docker: CIDERUI_CHROME=" + value + " is refused: the image with Google Chrome too, for a probe of a page Playwright's Chromium cannot play, is built by CIDERUI_CHROME=1 go run ./scripts/docker go run ./reference/<site>\n"; code != 2 || stdout != "" || stderr != want {
			t.Errorf("CIDERUI_CHROME=%q: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q stderr=%q", value, code, stdout, stderr, "", want)
		}
	}
}

// each switch is on at "1" alone and off unset or empty, one apart from the other: an empty
// UPDATE_GOLDEN forwards no recording into the container
func TestSwitchesReadsEachOnAtOneAndOffEmpty(t *testing.T) {
	for _, tc := range []struct {
		updateGolden, chrome      string
		wantRecording, wantChrome bool
	}{
		{updateGolden: "", chrome: "", wantRecording: false, wantChrome: false},
		{updateGolden: "1", chrome: "", wantRecording: true, wantChrome: false},
		{updateGolden: "", chrome: "1", wantRecording: false, wantChrome: true},
		{updateGolden: "1", chrome: "1", wantRecording: true, wantChrome: true},
	} {
		recording, chrome, err := switches(tc.updateGolden, tc.chrome)
		if err != nil || recording != tc.wantRecording || chrome != tc.wantChrome {
			t.Errorf("switches(%q, %q) = (%t, %t, %v), want (%t, %t, nil)", tc.updateGolden, tc.chrome, recording, chrome, err, tc.wantRecording, tc.wantChrome)
		}
	}
}

// a run says how many pictures it left to look at: those in test/pictures-changed, none where no
// picture changed and the directory was never made
func TestChangedPicturesCountsWhatTheRunLeftToLookAt(t *testing.T) {
	root := t.TempDir()
	if got, err := changedPictures(root); err != nil || got != 0 {
		t.Errorf("changedPictures(no directory) = (%d, %v), want (0, nil)", got, err)
	}
	dir := filepath.Join(root, "test", "pictures-changed")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"btn-default-390.png", "btn-default-1200.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("PNG"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := changedPictures(root); err != nil || got != 2 {
		t.Errorf("changedPictures(two pictures) = (%d, %v), want (2, nil)", got, err)
	}
}

func TestCopyBackSaysHowManyFilesPrecedeARefusedEntry(t *testing.T) {
	root := t.TempDir()
	archive := buildOuterWrittenTar(t, []tarEntrySpec{
		{name: "./components/site/btn/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "{\"a\": 1}\n", linkname: ""},
		{name: "./.git/config", typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""},
	})
	archivePath := filepath.Join(t.TempDir(), "written.tar")
	if err := os.WriteFile(archivePath, archive.Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile(written.tar): %v", err)
	}
	bin := t.TempDir()
	// the one docker call copyBack makes is `cp <container>:/tmp/written.tar -`, answered from a file
	fake := "#!/bin/sh\nPATH=/usr/bin:/bin\n[ \"$1\" = cp ] && [ \"$3\" = - ] && cat \"$FAKE_WRITTEN_TAR\"\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(fake), 0o755); err != nil {
		t.Fatalf("WriteFile(docker): %v", err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_WRITTEN_TAR", archivePath)
	err := copyBack("container", root)
	want := `copy back: 1 file(s) copied, then unsafe archive path "./.git/config"`
	if err == nil || err.Error() != want {
		t.Errorf("copyBack(refused entry) = %v, want %q", err, want)
	}
	if copied, readErr := os.ReadFile(filepath.Join(root, "components", "site", "btn", "golden.json")); readErr != nil || string(copied) != "{\"a\": 1}\n" {
		t.Errorf("golden.json copied before the refusal = (%q, %v), want the entry's bytes", copied, readErr)
	}
}

func TestReadsDist(t *testing.T) {
	cases := []struct {
		name    string
		command []string
		want    bool
	}{
		{
			name:    "browserHalf",
			command: browserHalf,
			want:    true,
		},
		{
			name:    "aPartCompilesItsSheet",
			command: []string{"go", "test", "-tags", "browser", "./components/site/field"},
			want:    false,
		},
		{
			name:    "aPartBesideAReader",
			command: []string{"go", "test", "-tags", "browser", "./components/site/field", "./test/pictures"},
			want:    true,
		},
		{
			name:    "aReaderUnderTest",
			command: []string{"go", "test", "-tags", "browser", "./test/surfaces"},
			want:    true,
		},
		{
			name:    "theTheme",
			command: []string{"go", "test", "-tags", "browser", "./zola/"},
			want:    true,
		},
		{
			name:    "aProbingPackageReadsNoDist",
			command: []string{"go", "test", "-count=1", "-tags", "browser", "./test/probes"},
			want:    false,
		},
		{
			name:    "aPatternOverTheReaders",
			command: []string{"go", "test", "-tags", "browser", "./test/"},
			want:    true,
		},
		{
			name:    "aPatternOverEverything",
			command: []string{"go", "test", "-tags", "integration", "./"},
			want:    true,
		},
		{
			name:    "noPackageNamed",
			command: []string{"go", "test", "-tags"},
			want:    true,
		},
		{
			name:    "noTagsFlag",
			command: []string{"go", "test"},
			want:    true,
		},
		{
			name:    "theModuleEmbedsDist",
			command: []string{"go", "test", "."},
			want:    true,
		},
		{
			name:    "empty",
			command: nil,
			want:    true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := readsDist(tc.command); got != tc.want {
				t.Errorf("readsDist(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
}

// the packages whose tests read dist/ as the tree holds them: every file under test/ and zola/ that names
// kit.Shipped or "dist/, in process (git grep would be an outside program run for its answer alone)
func distReadersInTree(t *testing.T) []string {
	t.Helper()
	reads := regexp.MustCompile(`kit\.Shipped|"dist/`)
	var want []string
	root := filepath.Join("..", "..")
	for _, dir := range []string{"test", "zola"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.Type().IsRegular() {
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if reads.Match(data) {
				rel, relErr := filepath.Rel(root, path)
				if relErr != nil {
					return relErr
				}
				want = append(want, "./"+filepath.ToSlash(filepath.Dir(rel)))
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s for the readers of dist/: %v", dir, err)
		}
	}
	// the module embeds dist/ (assets.go), and its acceptance tests serve it through that
	want = append(want, "./acceptance")
	return slices.Compact(slices.Sorted(slices.Values(want)))
}

func TestDistReadersAreThePackagesReadingDist(t *testing.T) {
	want := distReadersInTree(t)
	if got := slices.Clone(distReaders); !slices.Equal(got, want) {
		t.Errorf("distReaders = %q, want %q: the packages whose tests read dist/", got, want)
	}
}

func TestBrowserHalfNamesEachBrowserPackageOnce(t *testing.T) {
	want := []string{"go", "test", "-count=1", "-tags", "browser", "./components/...", "./internal/browser", "./test/assets", "./test/page", "./test/pictures", "./test/rules", "./test/settings", "./test/surfaces", "./test/tokens", "./test/touch", "./test/type", "./zola"}
	if !slices.Equal(browserHalf, want) {
		t.Errorf("browserHalf = %q, want %q", browserHalf, want)
	}
	if slices.Contains(browserHalf, "./test/...") || slices.Contains(browserHalf, "./test/probes") {
		t.Errorf("browserHalf %q names test/probes, which re-measures apple.com apart from the gate", browserHalf)
	}
}

// an entry of no permission bits is written readable by its owner, as a record is
func TestExtractWrittenTarWritesAnEntryOfNoModeAs0644(t *testing.T) {
	dstRoot := t.TempDir()
	stream := buildOuterWrittenTar(t, []tarEntrySpec{{name: "./components/site/btn/golden.json", typeflag: tar.TypeReg, mode: 0, body: "{\"a\": 1}\n", linkname: ""}})
	if count, err := extractWrittenTar(stream, dstRoot); err != nil || count != 1 {
		t.Fatalf("extractWrittenTar(an entry of mode 0) = (%d, %v), want (1, nil)", count, err)
	}
	info, err := os.Stat(filepath.Join(dstRoot, "components", "site", "btn", "golden.json"))
	if err != nil {
		t.Fatalf("Stat(golden.json): %v", err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("the entry's mode on disk = %#o, want 0644", got)
	}
}

// a file nobody tracks yet is taken, one tracked and gone from disk is left out, as is test/pictures-changed:
// git's own listing, in a repository of the test's own
func TestRepositoryFilesTakesWhatGitListsAndIsOnDisk(t *testing.T) {
	root := t.TempDir()
	tracked := []string{"go.mod", "components/site/btn/btn.css", "deleted.go", "test/pictures-changed/btn-390.png"}
	for _, file := range append(slices.Clone(tracked), "untracked.go") {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", file, err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte("x"), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", file, err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, append([]string{"add"}, tracked...)} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	if err := os.Remove(filepath.Join(root, "deleted.go")); err != nil {
		t.Fatalf("Remove(deleted.go): %v", err)
	}
	got, err := repositoryFiles(root)
	if err != nil {
		t.Fatalf("repositoryFiles() error = %v, want nil", err)
	}
	// git lists what nobody tracks yet before what it tracks
	if want := []string{"untracked.go", "components/site/btn/btn.css", "go.mod"}; !slices.Equal(got, want) {
		t.Errorf("repositoryFiles() = %q, want %q", got, want)
	}
}

func TestListedPathsLeavesOutTheEmptyNameAndChangedPictures(t *testing.T) {
	listing := "go.mod\x00test/pictures-changed/btn-390.png\x00components/site/btn/btn.css\x00"
	if got, want := listedPaths(listing), []string{"go.mod", "components/site/btn/btn.css"}; !slices.Equal(got, want) {
		t.Errorf("listedPaths(%q) = %q, want %q", listing, got, want)
	}
	if got := listedPaths(""); len(got) != 0 {
		t.Errorf("listedPaths(empty) = %q, want none", got)
	}
}

func TestEnsureTestImageRefusesAnIgnoreFileAdmittingMoreThanTheHashReads(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "test"), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s/test): %v", root, err)
	}
	ignore := "*\n!go.mod\n"
	if err := os.WriteFile(filepath.Join(root, dockerfile+".dockerignore"), []byte(ignore), 0o755); err != nil {
		t.Fatalf("WriteFile(%s.dockerignore): %v", dockerfile, err)
	}
	_, err := ensureTestImage(root)
	want := "test/Dockerfile.dockerignore admits [go.mod], the hash reads [go.mod go.sum internal/pinned/pinned.go scripts/fetch/main.go]"
	if err == nil || err.Error() != want {
		t.Errorf("ensureTestImage(another ignore list) error = %v, want %q", err, want)
	}
}

// a line dropped in silence would build the image from the whole tree or leave a path out of the hash
func TestAdmittedByDockerignoreAdmitsThePathsAfterTheStarAndRefusesAnyOtherLine(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []string
		wantErr string
	}{
		{name: "comments, * then !path", content: "*\n!go.mod\n!go.sum\n# comment\n!internal/pinned/pinned.go\n", want: []string{"go.mod", "go.sum", "internal/pinned/pinned.go"}, wantErr: ""},
		{name: "* alone admits nothing", content: "*\n", want: nil, wantErr: ""},
		{name: "a lost *", content: "!go.mod\n", want: nil, wantErr: `line "!go.mod": want a comment, the one * or a !path after it`},
		{name: "a second *", content: "*\n!go.mod\n*\n", want: nil, wantErr: `line "*": want a comment, the one * or a !path after it`},
		{name: "a pattern that is not !path", content: "*\n*.tmp\n", want: nil, wantErr: `line "*.tmp": want a comment, the one * or a !path after it`},
		{name: "empty", content: "", want: nil, wantErr: `line "": want a comment, the one * or a !path after it`},
		{name: "comments alone", content: "# nothing\n", want: nil, wantErr: "no * line: nothing is left out of the image's context"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := admittedByDockerignore(tc.content)
			if gotErr := errorText(err); !slices.Equal(got, tc.want) || gotErr != tc.wantErr {
				t.Errorf("admittedByDockerignore(%q) = (%q, %q), want (%q, %q)", tc.content, got, gotErr, tc.want, tc.wantErr)
			}
		})
	}
}

func TestLabelledImageRefusesMoreThanOneCarryingTheLabel(t *testing.T) {
	cases := []struct {
		name    string
		listed  string
		want    string
		wantErr string
	}{
		{name: "none", listed: "", want: "", wantErr: ""},
		{name: "one", listed: "sha256:aaaa\n", want: "sha256:aaaa", wantErr: ""},
		{name: "two", listed: "sha256:aaaa\nsha256:bbbb\n", want: "", wantErr: "2 images carry the label ciderui.inputs=1 (sha256:aaaa sha256:bbbb): keep one, docker rmi the others"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := labelledImage(tc.listed, "ciderui.inputs=1")
			if gotErr := errorText(err); got != tc.want || gotErr != tc.wantErr {
				t.Errorf("labelledImage(%q) = (%q, %q), want (%q, %q)", tc.listed, got, gotErr, tc.want, tc.wantErr)
			}
		})
	}
}

// the same bytes under another path, or other bytes under the same, name another image
func TestInputsLabelNamesEachPathAndItsBytes(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"go.mod", "go.sum"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("one"), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", file, err)
		}
	}
	named, err := inputsLabel(root, []string{"go.mod"})
	if err != nil {
		t.Fatalf("inputsLabel(go.mod) error = %v, want nil", err)
	}
	other, err := inputsLabel(root, []string{"go.sum"})
	if err != nil {
		t.Fatalf("inputsLabel(go.sum) error = %v, want nil", err)
	}
	if !strings.HasPrefix(named, "ciderui.inputs=") || other == named {
		t.Errorf("inputsLabel of go.mod and of go.sum, the same bytes = (%q, %q), want each under ciderui.inputs= and not the same", named, other)
	}
	if writeErr := os.WriteFile(filepath.Join(root, "go.mod"), []byte("two"), 0o644); writeErr != nil {
		t.Fatalf("WriteFile(go.mod, other bytes): %v", writeErr)
	}
	rewritten, err := inputsLabel(root, []string{"go.mod"})
	if err != nil {
		t.Fatalf("inputsLabel(go.mod rewritten) error = %v, want nil", err)
	}
	if rewritten == named {
		t.Errorf("inputsLabel(go.mod) after its bytes changed = %q, want another than %q", rewritten, named)
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestChromeBaseTag(t *testing.T) {
	id := "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	want := "ciderui-test:0123456789ab"
	if got := chromeBaseTag(id); got != want {
		t.Errorf("chromeBaseTag(%q) = %q, want %q", id, got, want)
	}
}

// go.dev names each Go tarball with its platform, so the tarball a Dockerfile adds
// names its image's architecture
var goTarballArch = regexp.MustCompile(`https://go\.dev/dl/go[0-9.]+\.linux-([a-z0-9]+)\.tar\.gz`)

func imageArch(content string) string {
	if match := goTarballArch.FindStringSubmatch(content); len(match) > 0 {
		return match[1]
	}
	return ""
}

func TestImageArch(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "arm64",
			content: "ADD --checksum=sha256:339258 https://go.dev/dl/go1.27.4.linux-arm64.tar.gz /tmp/go.tar.gz\n",
			want:    "arm64",
		},
		{
			name:    "amd64",
			content: "ADD --checksum=sha256:722673 https://go.dev/dl/go1.27.4.linux-amd64.tar.gz /tmp/go.tar.gz\n",
			want:    "amd64",
		},
		{
			name:    "noTarball",
			content: "FROM golang:1.27.4\n",
			want:    "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := imageArch(tc.content); got != tc.want {
				t.Errorf("imageArch(%q) = %q, want %q", tc.content, got, tc.want)
			}
		})
	}
}

// the records in this tree are of the linux/arm64 image, so there is one set of
// them: the gate runs on the mini
func TestDockerfileIsArm64(t *testing.T) {
	path := filepath.Join("..", "..", dockerfile)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	if got := imageArch(string(content)); got != "arm64" {
		t.Errorf("%s builds its image with Go for linux/%s, want linux/arm64: the pictures and golden values in this tree were recorded in the arm64 image; on another architecture the gate reports pictures that changed, and re-recording them makes a second set of records", dockerfile, got)
	}
}

type tarEntrySpec struct {
	name     string
	typeflag byte
	mode     int64
	body     string
	linkname string
}

func buildTarBytes(t *testing.T, entries []tarEntrySpec) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := tar.NewWriter(&buf)
	for _, spec := range entries {
		header := &tar.Header{
			Typeflag: spec.typeflag,
			Name:     spec.name,
			Linkname: spec.linkname,
			Size:     int64(len(spec.body)),
			Mode:     spec.mode,
		}
		if spec.typeflag != tar.TypeReg {
			header.Size = 0
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatalf("WriteHeader(%s): %v", spec.name, err)
		}
		if spec.typeflag == tar.TypeReg {
			if _, err := writer.Write([]byte(spec.body)); err != nil {
				t.Fatalf("Write(%s): %v", spec.name, err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close tar: %v", err)
	}
	return buf.Bytes()
}

func buildOuterWrittenTar(t *testing.T, innerEntries []tarEntrySpec) *bytes.Buffer {
	t.Helper()
	inner := buildTarBytes(t, innerEntries)
	outer := buildTarBytes(t, []tarEntrySpec{
		{
			name:     "written.tar",
			typeflag: tar.TypeReg,
			mode:     0o644,
			body:     string(inner),
			linkname: "",
		},
	})
	return bytes.NewBuffer(outer)
}

func TestWriteRepositoryTar(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(go.mod): %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll(bin): %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin/run.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("WriteFile(bin/run.sh): %v", err)
	}
	if err := os.Symlink("go.mod", filepath.Join(root, "go.mod.link")); err != nil {
		t.Fatalf("Symlink(go.mod.link): %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "emptydir"), 0o755); err != nil {
		t.Fatalf("MkdirAll(emptydir): %v", err)
	}

	var archive bytes.Buffer
	err := writeRepositoryTar(&archive, root, []string{"go.mod", "bin/run.sh", "go.mod.link", "emptydir"})
	if err != nil {
		t.Fatalf("writeRepositoryTar() unexpected error: %v", err)
	}

	type gotEntry struct {
		name       string
		typeflag   byte
		executable bool
		linkname   string
		body       string
	}
	var got []gotEntry
	reader := tar.NewReader(&archive)
	for {
		header, nextErr := reader.Next()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			t.Fatalf("tar Next(): %v", nextErr)
		}
		if len(header.PAXRecords) != 0 {
			t.Errorf("header %q PAXRecords = %v, want empty (no xattrs)", header.Name, header.PAXRecords)
		}
		if header.Uid != 0 || header.Gid != 0 {
			t.Errorf("header %q uid:gid = %d:%d, want 0:0", header.Name, header.Uid, header.Gid)
		}
		body, readErr := io.ReadAll(reader)
		if readErr != nil {
			t.Fatalf("ReadAll(%s): %v", header.Name, readErr)
		}
		got = append(got, gotEntry{
			name:       header.Name,
			typeflag:   header.Typeflag,
			executable: header.Typeflag == tar.TypeReg && header.Mode&0o111 != 0,
			linkname:   header.Linkname,
			body:       string(body),
		})
	}

	want := []gotEntry{
		{name: "go.mod", typeflag: tar.TypeReg, executable: false, linkname: "", body: "module example\n"},
		{name: "bin/run.sh", typeflag: tar.TypeReg, executable: true, linkname: "", body: "#!/bin/sh\n"},
		{name: "go.mod.link", typeflag: tar.TypeSymlink, executable: false, linkname: "go.mod", body: ""},
		{name: "emptydir/", typeflag: tar.TypeDir, executable: false, linkname: "", body: ""},
	}
	if !slices.Equal(got, want) {
		t.Errorf("writeRepositoryTar() entries = %+v, want %+v", got, want)
	}
}

func TestWriteRepositoryTarRefusesAPathOutOfTheRoot(t *testing.T) {
	var archive bytes.Buffer
	if err := writeRepositoryTar(&archive, t.TempDir(), []string{"../escape"}); err == nil || err.Error() != `unsafe archive path "../escape"` {
		t.Errorf("writeRepositoryTar(../escape) error = %v, want the path refused", err)
	}
}

func TestExtractWrittenTarWritesEachEntryUnderTheRoot(t *testing.T) {
	dstRoot := t.TempDir()
	stream := buildOuterWrittenTar(t, []tarEntrySpec{
		{name: "./components/site/btn/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "{\"a\": 1}\n", linkname: ""},
		{name: "./test/pictures.json", typeflag: tar.TypeReg, mode: 0o644, body: "{\"btn/default.html at 390\": \"abc\"}\n", linkname: ""},
		{name: "test/pictures-changed/btn-default-390.png", typeflag: tar.TypeReg, mode: 0o644, body: "PNGDATA", linkname: ""},
	})
	count, err := extractWrittenTar(stream, dstRoot)
	if err != nil {
		t.Fatalf("extractWrittenTar() unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("extractWrittenTar() count = %d, want 3", count)
	}
	wantFiles := map[string]string{
		"components/site/btn/golden.json":           "{\"a\": 1}\n",
		"test/pictures.json":                        "{\"btn/default.html at 390\": \"abc\"}\n",
		"test/pictures-changed/btn-default-390.png": "PNGDATA",
	}
	for relPath, wantBody := range wantFiles {
		if got := string(readFile(t, filepath.Join(dstRoot, relPath))); got != wantBody {
			t.Errorf("%s = %q, want %q", relPath, got, wantBody)
		}
	}
}

func TestExtractWrittenTarOfAnEmptyInnerArchiveCopiesNothing(t *testing.T) {
	count, err := extractWrittenTar(buildOuterWrittenTar(t, nil), t.TempDir())
	if err != nil || count != 0 {
		t.Errorf("extractWrittenTar(empty) = (%d, %v), want (0, nil)", count, err)
	}
}

// a docker cp stream without written.tar is an error: the container's wrapper always writes it
func TestExtractWrittenTarRefusesAStreamWithoutWrittenTar(t *testing.T) {
	outer := buildTarBytes(t, []tarEntrySpec{{name: "other.tar", typeflag: tar.TypeReg, mode: 0o644, body: "", linkname: ""}})
	if gotCount, err := extractWrittenTar(bytes.NewBuffer(outer), t.TempDir()); err == nil || err.Error() != "written.tar missing from docker cp archive" || gotCount != 0 {
		t.Errorf("extractWrittenTar(other.tar) = (%d, %v), want (0, written.tar missing from docker cp archive)", gotCount, err)
	}
}

func TestExtractWrittenTarRefusesAnUnsafePath(t *testing.T) {
	for _, badPath := range []string{"../escape.json", "./../escape.json", "nested/../../escape.json", "/etc/passwd", ".", "", ".git/config", "./.git/HEAD"} {
		t.Run(badPath, func(t *testing.T) {
			parentDir := t.TempDir()
			dstRoot := filepath.Join(parentDir, "repo")
			if err := os.MkdirAll(dstRoot, 0o755); err != nil {
				t.Fatalf("MkdirAll(repo): %v", err)
			}
			stream := buildOuterWrittenTar(t, []tarEntrySpec{{name: badPath, typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""}})
			if gotCount, err := extractWrittenTar(stream, dstRoot); err == nil {
				t.Errorf("extractWrittenTar(%q) = (%d, nil), want an error", badPath, gotCount)
			}
			if _, statErr := os.Stat(filepath.Join(parentDir, "escape.json")); !errors.Is(statErr, os.ErrNotExist) {
				t.Errorf("escape.json stat = %v, want os.ErrNotExist", statErr)
			}
		})
	}
}

func TestCleanArchivePathRefusesTheRootItself(t *testing.T) {
	if got, err := cleanArchivePath("./"); err == nil || err.Error() != `unsafe archive path "./"` {
		t.Errorf("cleanArchivePath(\"./\") = (%q, %v), want the path refused", got, err)
	}
}

func TestExtractWrittenTarRefusesASymlinkEntry(t *testing.T) {
	stream := buildOuterWrittenTar(t, []tarEntrySpec{{name: "nested/link.json", typeflag: tar.TypeSymlink, mode: 0o777, body: "", linkname: "/etc/passwd"}})
	if gotCount, err := extractWrittenTar(stream, t.TempDir()); err == nil || err.Error() != `written.tar entry "nested/link.json": non-regular type 50` || gotCount != 0 {
		t.Errorf("extractWrittenTar(a symlink entry) = (%d, %v), want (0, the entry named non-regular)", gotCount, err)
	}
}

// a file is not written through a symlinked directory: it would land outside the root
func TestExtractWrittenTarRefusesAPathThroughASymlinkedDirectory(t *testing.T) {
	dstRoot := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dstRoot, "linked")); err != nil {
		t.Fatalf("Symlink(linked): %v", err)
	}
	stream := buildOuterWrittenTar(t, []tarEntrySpec{{name: "linked/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""}})
	if gotCount, err := extractWrittenTar(stream, dstRoot); err == nil || err.Error() != "refusing symlink path linked/golden.json" {
		t.Errorf("extractWrittenTar(through a symlinked directory) = (%d, %v), want the path refused", gotCount, err)
	}
	if _, statErr := os.Stat(filepath.Join(outside, "golden.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("outside/golden.json stat = %v, want os.ErrNotExist", statErr)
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
