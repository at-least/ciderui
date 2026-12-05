package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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
		if !strings.HasPrefix(entry, "UPDATE_GOLDEN=") && !strings.HasPrefix(entry, runDockerMain+"=") {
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

// @invariant: UPDATE_GOLDEN reaches the container as 1 alone, the value its recorders test: any other is refused
// before an image is looked for, with the command that re-records
func TestMainRefusesUpdateGoldenButOneOnStderrAndExitsTwo(t *testing.T) {
	for _, value := range []string{"true", "0", ""} {
		code, stdout, stderr := runSubprocess(t, []string{runDockerMain + "=1", "UPDATE_GOLDEN=" + value}, "go", "test", "./components/site/btn")
		if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "docker: ") || !strings.Contains(stderr, "UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser <package>") {
			t.Errorf("UPDATE_GOLDEN=%q: got code=%d stdout=%q stderr=%q, want code=2 stdout=%q and the re-record command on stderr", value, code, stdout, stderr, "")
		}
	}
}

// @invariant: the image sets CIDERUI_CONTAINER to the value internal/browser launches under: two spellings in
// two files, tied here since nothing else reads both
func TestCheckContainerValue(t *testing.T) {
	dockerfileBytes, err := os.ReadFile(filepath.Join("..", "..", dockerfile))
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", dockerfile, err)
	}
	browserPath := filepath.Join("..", "..", "internal", "browser", "browser.go")
	browserBytes, err := os.ReadFile(browserPath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", browserPath, err)
	}
	cases := []struct {
		name       string
		dockerfile string
		browser    string
		want       string
	}{
		{name: "the repository's files", dockerfile: string(dockerfileBytes), browser: string(browserBytes), want: ""},
		{name: "another value", dockerfile: "ENV CIDERUI_CONTAINER=1 PATH=/bin", browser: `if os.Getenv("CIDERUI_CONTAINER") != "0" {`, want: `test/Dockerfile sets CIDERUI_CONTAINER="1", internal/browser/browser.go launches under "0", want one value`},
		{name: "a spelling moved on", dockerfile: "ENV CIDERUI_CONTAINER=1 PATH=/bin", browser: `if os.Getenv("CIDERUI_IMAGE") != "1" {`, want: `test/Dockerfile sets CIDERUI_CONTAINER="1", internal/browser/browser.go launches under "", want one value`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			if err := checkContainerValue([]byte(tc.dockerfile), []byte(tc.browser)); err != nil {
				got = err.Error()
			}
			if got != tc.want {
				t.Errorf("checkContainerValue(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// @invariant: a refused entry leaves the files copied before it on disk, and the error says how many that is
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
	// @external: the one docker call copyBack makes is `cp <container>:/tmp/written.tar -`, answered from a file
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

// @invariant: dist/ is rebuilt for a package that reads it, for a pattern that may name one, and for a command naming no package; a part's own cases compile their sheet from the sources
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

// @invariant: every test under test/ and zola/ that reads dist/ is in distReaders, so none reads a stale
// one: a package left out fails here, and its own cases in a narrow run read the last build's sheet
func TestDistReadersAreThePackagesReadingDist(t *testing.T) {
	grep := exec.Command("git", "grep", "-lE", `kit\.Shipped|"dist/`, "--", "test", "zola")
	grep.Dir = filepath.Join("..", "..")
	out, err := grep.Output()
	if err != nil {
		t.Fatalf("git grep the readers of dist/: %v", err)
	}
	var want []string
	for file := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		want = append(want, "./"+filepath.Dir(file))
	}
	// @external: the module embeds dist/ (assets.go), and its acceptance tests serve it through that
	want = append(want, "./acceptance")
	want = slices.Compact(slices.Sorted(slices.Values(want)))
	if got := slices.Clone(distReaders); !slices.Equal(got, want) {
		t.Errorf("distReaders = %q, want %q: the packages whose tests read dist/", got, want)
	}
}

func TestAdmittedByDockerignore(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "standardIgnore",
			content: "*\n!go.mod\n!go.sum\n# comment\n!internal/pinned/pinned.go\n",
			want:    []string{"go.mod", "go.sum", "internal/pinned/pinned.go"},
		},
		{
			name:    "noAdmittedEntries",
			content: "*\n*.tmp\n",
			want:    nil,
		},
		{
			name:    "empty",
			content: "",
			want:    nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := admittedByDockerignore(tc.content)
			if !slices.Equal(got, tc.want) {
				t.Errorf("admittedByDockerignore(%q) = %q, want %q", tc.content, got, tc.want)
			}
		})
	}
}

func TestChromeBaseTag(t *testing.T) {
	id := "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	want := "ciderui-test:0123456789ab"
	if got := chromeBaseTag(id); got != want {
		t.Errorf("chromeBaseTag(%q) = %q, want %q", id, got, want)
	}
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

// @invariant: the records in this tree are of the linux/arm64 image, so there is one set of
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

	var badBuf bytes.Buffer
	if escapeErr := writeRepositoryTar(&badBuf, root, []string{"../escape"}); escapeErr == nil {
		t.Error("writeRepositoryTar(../escape) = nil, want error")
	}
}

func TestExtractWrittenTar(t *testing.T) {
	t.Run("extractsGoldenAndPictureOutputs", func(t *testing.T) {
		dstRoot := t.TempDir()
		stream := buildOuterWrittenTar(t, []tarEntrySpec{
			{
				name:     "./components/site/btn/golden.json",
				typeflag: tar.TypeReg,
				mode:     0o644,
				body:     "{\"a\": 1}\n",
				linkname: "",
			},
			{
				name:     "./test/pictures.json",
				typeflag: tar.TypeReg,
				mode:     0o644,
				body:     "{\"btn/default.html at 390\": \"abc\"}\n",
				linkname: "",
			},
			{
				name:     "test/pictures-failed/btn-default-390.png",
				typeflag: tar.TypeReg,
				mode:     0o644,
				body:     "PNGDATA",
				linkname: "",
			},
		})
		count, err := extractWrittenTar(stream, dstRoot)
		if err != nil {
			t.Fatalf("extractWrittenTar() unexpected error: %v", err)
		}
		if count != 3 {
			t.Errorf("extractWrittenTar() count = %d, want 3", count)
		}
		wantFiles := map[string]string{
			"components/site/btn/golden.json":          "{\"a\": 1}\n",
			"test/pictures.json":                       "{\"btn/default.html at 390\": \"abc\"}\n",
			"test/pictures-failed/btn-default-390.png": "PNGDATA",
		}
		for relPath, wantBody := range wantFiles {
			gotBytes, readErr := os.ReadFile(filepath.Join(dstRoot, relPath))
			if readErr != nil {
				t.Fatalf("ReadFile(%s): %v", relPath, readErr)
			}
			if got := string(gotBytes); got != wantBody {
				t.Errorf("%s = %q, want %q", relPath, got, wantBody)
			}
		}
	})

	t.Run("emptyInnerArchive", func(t *testing.T) {
		dstRoot := t.TempDir()
		count, err := extractWrittenTar(buildOuterWrittenTar(t, nil), dstRoot)
		if err != nil {
			t.Fatalf("extractWrittenTar(empty) unexpected error: %v", err)
		}
		if count != 0 {
			t.Errorf("extractWrittenTar(empty) count = %d, want 0", count)
		}
	})

	t.Run("missingOuterEntry", func(t *testing.T) {
		outer := buildTarBytes(t, []tarEntrySpec{
			{name: "other.tar", typeflag: tar.TypeReg, mode: 0o644, body: "", linkname: ""},
		})
		if gotCount, err := extractWrittenTar(bytes.NewBuffer(outer), t.TempDir()); err == nil {
			t.Errorf("extractWrittenTar(other.tar) = (%d, nil), want error", gotCount)
		}
	})

	t.Run("rejectsUnsafePaths", func(t *testing.T) {
		badPaths := []string{
			"../escape.json",
			"./../escape.json",
			"nested/../../escape.json",
			"/etc/passwd",
			".",
			"",
			".git/config",
			"./.git/HEAD",
		}
		for _, badPath := range badPaths {
			t.Run(badPath, func(t *testing.T) {
				parentDir := t.TempDir()
				dstRoot := filepath.Join(parentDir, "repo")
				if err := os.MkdirAll(dstRoot, 0o755); err != nil {
					t.Fatalf("MkdirAll(repo): %v", err)
				}
				stream := buildOuterWrittenTar(t, []tarEntrySpec{
					{name: badPath, typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""},
				})
				if gotCount, err := extractWrittenTar(stream, dstRoot); err == nil {
					t.Errorf("extractWrittenTar(%q) = (%d, nil), want error", badPath, gotCount)
				}
				if _, statErr := os.Stat(filepath.Join(parentDir, "escape.json")); !errors.Is(statErr, os.ErrNotExist) {
					t.Errorf("escape.json stat = %v, want os.ErrNotExist", statErr)
				}
			})
		}
		if gotLocal, err := cleanArchivePath("./"); err == nil {
			t.Errorf("cleanArchivePath(\"./\") = (%q, nil), want error", gotLocal)
		}
	})

	t.Run("rejectsNonRegularAndSymlinkTargets", func(t *testing.T) {
		dstRoot := t.TempDir()
		symlinkArchive := buildOuterWrittenTar(t, []tarEntrySpec{
			{name: "nested/link.json", typeflag: tar.TypeSymlink, mode: 0o777, body: "", linkname: "/etc/passwd"},
		})
		if gotCount, err := extractWrittenTar(symlinkArchive, dstRoot); err == nil {
			t.Errorf("extractWrittenTar(symlink entry) = (%d, nil), want error", gotCount)
		}

		outside := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(dstRoot, "linked")); err != nil {
			t.Fatalf("Symlink(linked): %v", err)
		}
		throughLink := buildOuterWrittenTar(t, []tarEntrySpec{
			{name: "linked/golden.json", typeflag: tar.TypeReg, mode: 0o644, body: "bad", linkname: ""},
		})
		if gotCount, err := extractWrittenTar(throughLink, dstRoot); err == nil {
			t.Errorf("extractWrittenTar(through symlink parent) = (%d, nil), want error", gotCount)
		}
		if _, statErr := os.Stat(filepath.Join(outside, "golden.json")); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("outside/golden.json stat = %v, want os.ErrNotExist", statErr)
		}
	})
}
