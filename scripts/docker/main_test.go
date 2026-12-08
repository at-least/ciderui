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
	"syscall"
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

// a docker that writes each call's arguments as a line of FAKE_DOCKER_LOG, and what a build read from
// its standard input after them. It lists FAKE_DOCKER_IMAGES, answers a build with FAKE_DOCKER_BUILT, a
// cp with the file FAKE_WRITTEN_TAR names, and exits as FAKE_DOCKER_EXIT says
const fakeDockerScript = `#!/bin/sh
PATH=/usr/bin:/bin
echo "$*" >> "$FAKE_DOCKER_LOG"
for last; do :; done
case "$1" in
images) printf '%s' "$FAKE_DOCKER_IMAGES" ;;
build)
	if [ "$last" = - ]; then echo "stdin: $(cat)" >> "$FAKE_DOCKER_LOG"; fi
	echo "$FAKE_DOCKER_BUILT" ;;
cp) cat "$FAKE_WRITTEN_TAR" ;;
esac
exit "${FAKE_DOCKER_EXIT:-0}"
`

// the fake docker alone on PATH, answering as answers says; the path is of the log of its calls
func fakeDocker(t *testing.T, answers map[string]string) string {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(fakeDockerScript), 0o755); err != nil {
		t.Fatalf("WriteFile(docker): %v", err)
	}
	log := filepath.Join(t.TempDir(), "docker.log")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatalf("WriteFile(docker.log): %v", err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_DOCKER_LOG", log)
	for name, value := range answers {
		t.Setenv(name, value)
	}
	return log
}

func writtenTarFile(t *testing.T, entries []tarEntrySpec) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "written.tar")
	if err := os.WriteFile(path, buildOuterWrittenTar(t, entries).Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile(written.tar): %v", err)
	}
	return path
}

func TestCopyBackWritesWhatTheContainersWrittenTarHolds(t *testing.T) {
	root := t.TempDir()
	log := fakeDocker(t, map[string]string{"FAKE_WRITTEN_TAR": writtenTarFile(t, []tarEntrySpec{
		{name: "./components/site/btn/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "{\"a\": 1}\n", linkname: ""},
	})})
	if err := copyBack("container", root); err != nil {
		t.Errorf("copyBack(one entry) = %v, want nil", err)
	}
	if copied, readErr := os.ReadFile(filepath.Join(root, "components", "site", "btn", "golden.json")); readErr != nil || string(copied) != "{\"a\": 1}\n" {
		t.Errorf("golden.json copied back = (%q, %v), want the entry's bytes", copied, readErr)
	}
	if got, want := string(readFile(t, log)), "cp container:/tmp/written.tar -\n"; got != want {
		t.Errorf("copyBack(container) called docker with %q, want %q", got, want)
	}
}

// what was extracted may be short of what the container wrote
func TestCopyBackFailsWhenDockerCpDid(t *testing.T) {
	fakeDocker(t, map[string]string{
		"FAKE_WRITTEN_TAR": writtenTarFile(t, []tarEntrySpec{{name: "./test/pictures.json", typeflag: tar.TypeReg, mode: 0o644, body: "{}\n", linkname: ""}}),
		"FAKE_DOCKER_EXIT": "3",
	})
	err := copyBack("container", t.TempDir())
	var exit *exec.ExitError
	if want := "docker cp written.tar: "; err == nil || !strings.HasPrefix(err.Error(), want) || !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("copyBack(docker cp exits 3) = %v, want an error that starts with %q and wraps an exit of 3", err, want)
	}
}

func TestCopyBackSaysHowManyFilesPrecedeARefusedEntry(t *testing.T) {
	root := t.TempDir()
	fakeDocker(t, map[string]string{"FAKE_WRITTEN_TAR": writtenTarFile(t, []tarEntrySpec{
		{name: "./components/site/btn/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "{\"a\": 1}\n", linkname: ""},
		{name: "./.git/config", typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""},
	})})
	err := copyBack("container", root)
	want := `copy back: 1 file(s) copied, then unsafe archive path "./.git/config"`
	if err == nil || err.Error() != want {
		t.Errorf("copyBack(refused entry) = %v, want %q", err, want)
	}
	if copied, readErr := os.ReadFile(filepath.Join(root, "components", "site", "btn", "golden.json")); readErr != nil || string(copied) != "{\"a\": 1}\n" {
		t.Errorf("golden.json copied before the refusal = (%q, %v), want the entry's bytes", copied, readErr)
	}
}

func TestReadsDistIsTrueOfACommandThatNamesAReaderOfDistOrNoPackage(t *testing.T) {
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
			name:    "everyPackageUnderTest",
			command: []string{"go", "test", "-tags", "browser", "./test/..."},
			want:    true,
		},
		{
			name:    "everyPackage",
			command: []string{"go", "test", "./..."},
			want:    true,
		},
		{
			name:    "everyPart",
			command: []string{"go", "test", "-tags", "browser", "./components/..."},
			want:    false,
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

func TestExtractWrittenTarKeepsAnEntrysPermissionBits(t *testing.T) {
	dstRoot := t.TempDir()
	stream := buildOuterWrittenTar(t, []tarEntrySpec{{name: "./scripts/run.sh", typeflag: tar.TypeReg, mode: 0o755, body: "#!/bin/sh\n", linkname: ""}})
	if count, err := extractWrittenTar(stream, dstRoot); err != nil || count != 1 {
		t.Fatalf("extractWrittenTar(an entry of mode 0755) = (%d, %v), want (1, nil)", count, err)
	}
	info, err := os.Stat(filepath.Join(dstRoot, "scripts", "run.sh"))
	if err != nil {
		t.Fatalf("Stat(run.sh): %v", err)
	}
	if got := info.Mode().Perm(); got != 0o755 {
		t.Errorf("the entry's mode on disk = %#o, want 0755", got)
	}
}

func TestExtractWrittenTarFindsWrittenTarNamedUnderDotSlash(t *testing.T) {
	dstRoot := t.TempDir()
	inner := buildTarBytes(t, []tarEntrySpec{{name: "./test/pictures.json", typeflag: tar.TypeReg, mode: 0o644, body: "{}\n", linkname: ""}})
	outer := buildTarBytes(t, []tarEntrySpec{{name: "./written.tar", typeflag: tar.TypeReg, mode: 0o644, body: string(inner), linkname: ""}})
	if count, err := extractWrittenTar(bytes.NewBuffer(outer), dstRoot); err != nil || count != 1 {
		t.Errorf("extractWrittenTar(./written.tar) = (%d, %v), want (1, nil)", count, err)
	}
}

func TestExtractWrittenTarRefusesAWrittenTarThatIsNoFile(t *testing.T) {
	outer := buildTarBytes(t, []tarEntrySpec{{name: "written.tar", typeflag: tar.TypeDir, mode: 0o755, body: "", linkname: ""}})
	if count, err := extractWrittenTar(bytes.NewBuffer(outer), t.TempDir()); err == nil || err.Error() != "outer written.tar has unexpected type 53" || count != 0 {
		t.Errorf("extractWrittenTar(written.tar a directory) = (%d, %v), want (0, outer written.tar has unexpected type 53)", count, err)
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

// node_modules beside the repository's files would be 101MB of the copy
func TestRepositoryFilesLeavesOutWhatGitIgnores(t *testing.T) {
	root := t.TempDir()
	for file, content := range map[string]string{".gitignore": "node_modules/\n", "node_modules/tailwindcss/index.js": "x", "kept.go": "x"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", file, err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", file, err)
		}
	}
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	got, err := repositoryFiles(root)
	if want := []string{".gitignore", "kept.go"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("repositoryFiles() = (%q, %v), want (%q, nil)", got, err, want)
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

func TestEnsureTestImageRefusesAnIgnoreFileItCannotReadNamingTheFile(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "test"), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s/test): %v", root, err)
	}
	if err := os.WriteFile(filepath.Join(root, dockerfile+".dockerignore"), []byte("*\n*.tmp\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(%s.dockerignore): %v", dockerfile, err)
	}
	_, err := ensureTestImage(root)
	want := `test/Dockerfile.dockerignore: line "*.tmp": want a comment, the one * or a !path after it`
	if err == nil || err.Error() != want {
		t.Errorf("ensureTestImage(an ignore file with *.tmp) error = %v, want %q", err, want)
	}
}

// a root holding what the two images are built from, each file of bytes the tests' labels are the hash of
func imageRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for file, content := range map[string]string{
		"test/Dockerfile":              "FROM scratch\n",
		"test/Dockerfile.dockerignore": "# what the build reads\n*\n!go.mod\n!go.sum\n!internal/pinned/pinned.go\n!scripts/fetch/main.go\n",
		"go.mod":                       "module example\n",
		"go.sum":                       "sum\n",
		"internal/pinned/pinned.go":    "package pinned\n",
		"scripts/fetch/main.go":        "package main\n",
		"reference/chrome.Dockerfile":  "ARG BASE\nFROM $BASE\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", file, err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", file, err)
		}
	}
	return root
}

// the SHA-256 of imageRoot's Dockerfile and the four files its ignore file admits, each path then its
// bytes, and the same with Chrome's Dockerfile after them
const (
	imageRootLabel       = "ciderui.inputs=3c556ac75d40a882a1e003b833e32709964021f9d4313ab45d73cc290385f8a0"
	imageRootChromeLabel = "ciderui.inputs=b0cce368cf9f93c30bc7db8086e19e70c2e12ee58edf78fb4c5e846126b95f69"
	listedID             = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	builtID              = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func TestEnsureTestImageTakesTheImageThatCarriesTheLabelOfItsInputsAndBuildsNone(t *testing.T) {
	root := imageRoot(t)
	log := fakeDocker(t, map[string]string{"FAKE_DOCKER_IMAGES": listedID + "\n", "FAKE_DOCKER_BUILT": builtID})
	if got, err := ensureTestImage(root); err != nil || got != listedID {
		t.Errorf("ensureTestImage(one image listed) = (%q, %v), want (%q, nil)", got, err, listedID)
	}
	if got, want := string(readFile(t, log)), "images -q --no-trunc --filter label="+imageRootLabel+"\n"; got != want {
		t.Errorf("ensureTestImage(one image listed) called docker with %q, want %q", got, want)
	}
}

func TestEnsureTestImageBuildsTheImageUnderItsLabelWhenNoneCarriesIt(t *testing.T) {
	root := imageRoot(t)
	log := fakeDocker(t, map[string]string{"FAKE_DOCKER_IMAGES": "", "FAKE_DOCKER_BUILT": builtID})
	if got, err := ensureTestImage(root); err != nil || got != builtID {
		t.Errorf("ensureTestImage(no image listed) = (%q, %v), want (%q, nil)", got, err, builtID)
	}
	want := "images -q --no-trunc --filter label=" + imageRootLabel + "\n" +
		"build -q -t ciderui-test --label " + imageRootLabel + " -f " + root + "/test/Dockerfile " + root + "\n"
	if got := string(readFile(t, log)); got != want {
		t.Errorf("ensureTestImage(no image listed) called docker with %q, want %q", got, want)
	}
}

// a container is made from what docker answered: an answer that is not one whole ID is no image
func TestEnsureTestImageRefusesAnAnswerThatIsNotOneWholeImageID(t *testing.T) {
	for _, answer := range []string{"sha256:bbbbbbbbbbbb", "Step 1/9 : FROM scratch\n" + builtID, "ciderui-test:latest"} {
		root := imageRoot(t)
		fakeDocker(t, map[string]string{"FAKE_DOCKER_IMAGES": "", "FAKE_DOCKER_BUILT": answer})
		got, err := ensureTestImage(root)
		if want := "docker gave no image ID: " + answer; got != "" || err == nil || err.Error() != want {
			t.Errorf("ensureTestImage(docker build answers %q) = (%q, %v), want (%q, %q)", answer, got, err, "", want)
		}
	}
}

func TestEnsureTestImageFailsNamingTheDockerCommandThatDid(t *testing.T) {
	root := imageRoot(t)
	fakeDocker(t, map[string]string{"FAKE_DOCKER_EXIT": "7"})
	_, err := ensureTestImage(root)
	var exit *exec.ExitError
	if want := "docker images: "; err == nil || !strings.HasPrefix(err.Error(), want) || !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Errorf("ensureTestImage(docker images exits 7) error = %v, want one that starts with %q and wraps an exit of 7", err, want)
	}
}

// Chrome's image is built from its Dockerfile on standard input, on the test image under a tag of
// its own, and carries a label the test image's lookup does not list
func TestBuildChromeImageTagsTheTestImageAndBuildsOnItUnderALabelOfItsOwn(t *testing.T) {
	root := imageRoot(t)
	log := fakeDocker(t, map[string]string{"FAKE_DOCKER_BUILT": builtID})
	if got, err := buildChromeImage(root, listedID); err != nil || got != builtID {
		t.Errorf("buildChromeImage() = (%q, %v), want (%q, nil)", got, err, builtID)
	}
	want := "tag " + listedID + " ciderui-test:aaaaaaaaaaaa\n" +
		"build -q --label " + imageRootChromeLabel + " --build-arg BASE=ciderui-test:aaaaaaaaaaaa -\n" +
		"stdin: ARG BASE\nFROM $BASE\n"
	if got := string(readFile(t, log)); got != want {
		t.Errorf("buildChromeImage() called docker with %q, want %q", got, want)
	}
}

func TestBuildChromeImageRefusesAnAnswerThatIsNoImageID(t *testing.T) {
	root := imageRoot(t)
	fakeDocker(t, map[string]string{"FAKE_DOCKER_BUILT": "ciderui-chrome:latest"})
	got, err := buildChromeImage(root, listedID)
	if want := "docker gave no image ID for Chrome's: ciderui-chrome:latest"; got != "" || err == nil || err.Error() != want {
		t.Errorf("buildChromeImage(docker build answers a tag) = (%q, %v), want (%q, %q)", got, err, "", want)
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
func TestInputsLabelIsTheSHA256OfEachPathThenItsBytesInOrder(t *testing.T) {
	root := t.TempDir()
	for file, content := range map[string]string{"go.mod": "one", "go.sum": "two"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", file, err)
		}
	}
	// the SHA-256 of "go.modonego.sumtwo"
	want := "ciderui.inputs=cbf0e5a91451b2d3374ce9ee78164f5f5c61efa615a2b12cacebb5e46880e695"
	if got, err := inputsLabel(root, []string{"go.mod", "go.sum"}); err != nil || got != want {
		t.Errorf("inputsLabel(go.mod of one, go.sum of two) = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestChromeBaseTagIsTheTestImagesNameAndTwelveDigitsOfItsID(t *testing.T) {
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

func TestWriteRepositoryTarWritesFilesLinksAndDirectoriesOwnedByRootUnderNoHostName(t *testing.T) {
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
		t.Fatalf("writeRepositoryTar() error = %v, want nil", err)
	}
	// an archive ends with two blocks of zeros
	if raw := archive.Bytes(); !bytes.HasSuffix(raw, make([]byte, 1024)) {
		t.Errorf("writeRepositoryTar() wrote %d bytes that do not end with the archive's two closing blocks of zeros", len(raw))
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
		if header.Uname != "" || header.Gname != "" {
			t.Errorf("header %q user and group names = %q, %q, want none", header.Name, header.Uname, header.Gname)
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

// git lists a directory that is a repository of its own, nobody tracking it, with a closing slash
func TestWriteRepositoryTarTakesADirectoryListedWithAClosingSlash(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "vendored"), 0o755); err != nil {
		t.Fatalf("MkdirAll(vendored): %v", err)
	}
	var archive bytes.Buffer
	if err := writeRepositoryTar(&archive, root, []string{"vendored/"}); err != nil {
		t.Fatalf("writeRepositoryTar(vendored/) error = %v, want nil", err)
	}
	header, err := tar.NewReader(&archive).Next()
	if err != nil {
		t.Fatalf("tar Next(): %v", err)
	}
	if header.Name != "vendored/" || header.Typeflag != tar.TypeDir {
		t.Errorf("writeRepositoryTar(vendored/) wrote %q of type %d, want vendored/ of type %d", header.Name, header.Typeflag, tar.TypeDir)
	}
}

func TestWriteRepositoryTarRefusesWhatIsNoFileLinkOrDirectory(t *testing.T) {
	root := t.TempDir()
	pipe := filepath.Join(root, "pipe")
	if err := syscall.Mkfifo(pipe, 0o644); err != nil {
		t.Fatalf("Mkfifo(pipe): %v", err)
	}
	if err := os.Chmod(pipe, 0o644); err != nil {
		t.Fatalf("Chmod(pipe): %v", err)
	}
	var archive bytes.Buffer
	if err := writeRepositoryTar(&archive, root, []string{"pipe"}); err == nil || err.Error() != "unsupported file mode prw-r--r-- for pipe" {
		t.Errorf("writeRepositoryTar(a named pipe) error = %v, want unsupported file mode prw-r--r-- for pipe", err)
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

// an entry lands under the root and never in .git, whose hooks git runs; a name that only starts
// like .git is a file of the repository
func TestCleanArchivePathGivesThePathUnderTheRootAndRefusesTheRootGitsAndWhatLeavesIt(t *testing.T) {
	cases := []struct {
		entry   string
		want    string
		wantErr string
	}{
		{entry: "./components/site/btn/golden.json", want: "components/site/btn/golden.json", wantErr: ""},
		{entry: "test/pictures.json", want: "test/pictures.json", wantErr: ""},
		{entry: ".gitignore", want: ".gitignore", wantErr: ""},
		{entry: "./.github/workflows/gate.yml", want: ".github/workflows/gate.yml", wantErr: ""},
		{entry: ".", want: "", wantErr: `unsafe archive path "."`},
		{entry: "./", want: "", wantErr: `unsafe archive path "./"`},
		{entry: "", want: "", wantErr: `unsafe archive path ""`},
		{entry: ".git", want: "", wantErr: `unsafe archive path ".git"`},
		{entry: "./.git", want: "", wantErr: `unsafe archive path "./.git"`},
		{entry: ".git/hooks/pre-commit", want: "", wantErr: `unsafe archive path ".git/hooks/pre-commit"`},
		{entry: "../escape.json", want: "", wantErr: `unsafe archive path "../escape.json"`},
		{entry: "nested/../escape.json", want: "", wantErr: `unsafe archive path "nested/../escape.json"`},
		{entry: "/etc/passwd", want: "", wantErr: `unsafe archive path "/etc/passwd"`},
	}
	for _, tc := range cases {
		got, err := cleanArchivePath(tc.entry)
		if gotErr := errorText(err); got != tc.want || gotErr != tc.wantErr {
			t.Errorf("cleanArchivePath(%q) = (%q, %q), want (%q, %q)", tc.entry, got, gotErr, tc.want, tc.wantErr)
		}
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
