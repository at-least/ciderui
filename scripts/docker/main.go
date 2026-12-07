// Command docker runs a command in the test image (test/Dockerfile) on a copy of the
// repository, and copies back what the command wrote:
//
//	go run ./scripts/docker go test -count=1 -tags browser ./components/site/field
//
// With no command it runs the browser half of the gate. A command that names a package
// reading dist/ rebuilds it on the host first (kit.WriteAll), so its test reads no stale
// one; a part's cases compile their sheet from the sources.
//
// Nothing is bind-mounted: the container works on a copy, and what it wrote
// comes back as the files newer than its start.
package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/records"
)

const (
	image      = "ciderui-test"
	dockerfile = "test/Dockerfile"
	// Chrome's is built on the test image for a probe (CIDERUI_CHROME=1); the tests never run in it
	chromeDockerfile = "reference/chrome.Dockerfile"
)

// the browser half of the gate. -count=1: go test would serve a passed
// package's result from its cache, which knows nothing of the browser.
// the test directories are named, `./test/...` apart: test/probes
// re-measures apple.com's pages, not this tree, and runs apart
// (`go run ./scripts/docker go test -count=1 -tags browser ./test/probes`) —
// an upstream change or a slow machine must not fail a commit's gate.
var browserHalf = []string{"go", "test", "-count=1", "-tags", "browser", "./components/...", "./internal/browser", "./test/assets", "./test/page", "./test/pictures", "./test/rules", "./test/settings", "./test/surfaces", "./test/tokens", "./test/touch", "./test/type", "./zola"}

// the files the image's build reads: test/Dockerfile.dockerignore admits these
// alone, and their bytes name the image
var context = []string{"go.mod", "go.sum", "internal/pinned/pinned.go", "scripts/fetch/main.go"}

var imageID = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// Chrome's image is built FROM the test image, which takes a name, not an ID: a tag of the test image's own
func chromeBaseTag(id string) string {
	return image + ":" + id[len("sha256:"):len("sha256:")+12]
}

// the two switches scripts/docker reads, each refused at any value but "1" before an image is built
// or a container made: the recording it forwards into the container, and the image with Chrome
func switches(updateGolden, chrome string) (recording, withChrome bool, err error) {
	if recording, err = records.Recording(updateGolden, records.ChromiumRecord+" <package>"); err != nil {
		return false, false, err
	}
	withChrome, err = records.Switch(records.ChromeEnv, chrome, "the image with Google Chrome too, for a probe of a page Playwright's Chromium cannot play, is built by "+records.ChromeEnv+"=1 go run ./scripts/docker go run ./reference/<site>")
	return recording, withChrome, err
}

func main() {
	recording, chrome, err := switches(os.Getenv(records.UpdateEnv), os.Getenv(records.ChromeEnv))
	if err != nil {
		fmt.Fprintln(os.Stderr, "docker:", err)
		os.Exit(2)
	}
	command := os.Args[1:]
	if len(command) == 0 {
		command = browserHalf
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "docker:", err)
		os.Exit(1)
	}
	pinned.Tools = pinned.New(cacheDir, os.Environ(), http.DefaultClient)
	status, err := run(command, recording, chrome)
	if err != nil {
		fmt.Fprintln(os.Stderr, "docker:", err)
		os.Exit(1)
	}
	os.Exit(status)
}

func docker(args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func run(command []string, recording, chrome bool) (int, error) {
	root := kit.Root
	if readsDist(command) {
		if err := kit.WriteAll(); err != nil {
			return 0, fmt.Errorf("dist: %w", err)
		}
	}
	id, err := ensureTestImage(root)
	if err != nil {
		return 0, err
	}
	if chrome {
		if id, err = buildChromeImage(root, id); err != nil {
			return 0, err
		}
	}
	args := []string{
		"create", "--init", "--ipc=host",
		// Go's build cache a volume: a run compiles what changed since the last,
		// not the whole module
		"-v", "ciderui-gocache:/root/.cache/go-build",
	}
	if recording {
		args = append(args, "-e", records.UpdateEnv+"=1")
	}
	// run as image root (tar restores caller ownership) and timestamp before the command so only newly written files are copied back.
	const wrap = `touch /tmp/stamp && "$@"; status=$?; find . -type f -newer /tmp/stamp > /tmp/written && tar -cf /tmp/written.tar -T /tmp/written; exit $status`
	args = append(append(args, id, "sh", "-c", wrap, "run"), command...)
	container, err := docker(args...)
	if err != nil {
		return 0, err
	}
	defer func() {
		if rmErr := exec.Command("docker", "rm", "-f", container).Run(); rmErr != nil {
			fmt.Fprintf(os.Stderr, "docker: rm %s: %v\n", container, rmErr)
		}
	}()

	// emptied here, not in the test: that runs in the container, which never
	// holds this directory (left out by repositoryFiles), and the copy back only adds files
	if err = os.RemoveAll(filepath.Join(root, records.ChangedPicturesDir)); err != nil {
		return 0, err
	}
	files, err := repositoryFiles(root)
	if err != nil {
		return 0, err
	}
	var archive bytes.Buffer
	if err = writeRepositoryTar(&archive, root, files); err != nil {
		return 0, fmt.Errorf("archive repository: %w", err)
	}
	cpTo := exec.Command("docker", "cp", "-", container+":/src/ciderui")
	cpTo.Stdin = &archive
	cpTo.Stderr = os.Stderr
	if err = cpTo.Run(); err != nil {
		return 0, fmt.Errorf("docker cp to %s: %w", container, err)
	}
	start := exec.Command("docker", "start", "-a", container)
	start.Stdout, start.Stderr = os.Stdout, os.Stderr
	status := 0
	if err := start.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return 0, fmt.Errorf("docker start: %w", err)
		}
		status = exit.ExitCode()
	}
	if err := copyBack(container, root); err != nil {
		return 0, err
	}
	pictures, picturesErr := changedPictures(root)
	if picturesErr != nil {
		return 0, picturesErr
	}
	if pictures > 0 {
		fmt.Printf("docker: %d changed picture(s) to look at in %s\n", pictures, records.ChangedPicturesDir)
	}
	return status, nil
}

func changedPictures(root string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(root, records.ChangedPicturesDir))
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	return len(entries), err
}

func ensureTestImage(root string) (string, error) {
	ignore, err := os.ReadFile(filepath.Join(root, dockerfile+".dockerignore"))
	if err != nil {
		return "", err
	}
	admitted, err := admittedByDockerignore(string(ignore))
	if err != nil {
		return "", fmt.Errorf("%s.dockerignore: %w", dockerfile, err)
	}
	// a file the image reads and the hash leaves out reuses a stale image
	if !slices.Equal(admitted, context) {
		return "", fmt.Errorf("%s.dockerignore admits %v, the hash reads %v", dockerfile, admitted, context)
	}
	label, err := inputsLabel(root, append([]string{dockerfile}, context...))
	if err != nil {
		return "", err
	}
	// look up and run by image ID via hash label rather than tag so concurrent worktrees cannot move the tag mid-run.
	listed, err := docker("images", "-q", "--no-trunc", "--filter", "label="+label)
	if err != nil {
		return "", err
	}
	id, err := labelledImage(listed, label)
	if err != nil {
		return "", err
	}
	if id == "" {
		if id, err = docker("build", "-q", "-t", image, "--label", label, "-f", filepath.Join(root, dockerfile), root); err != nil {
			return "", err
		}
	}
	if !imageID.MatchString(id) {
		return "", fmt.Errorf("docker gave no image ID: %s", id)
	}
	return id, nil
}

// the label that names an image by what it was built from: each path under root and its bytes
func inputsLabel(root string, paths []string) (string, error) {
	inputs := sha256.New()
	for _, path := range paths {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return "", err
		}
		inputs.Write([]byte(path))
		inputs.Write(data)
	}
	return "ciderui.inputs=" + hex.EncodeToString(inputs.Sum(nil)), nil
}

// none listed is an image to build; more than one is refused: which of them a run would get is not known
func labelledImage(listed, label string) (string, error) {
	ids := strings.Fields(listed)
	switch len(ids) {
	case 0:
		return "", nil
	case 1:
		return ids[0], nil
	}
	return "", fmt.Errorf("%d images carry the label %s (%s): keep one, docker rmi the others", len(ids), label, strings.Join(ids, " "))
}

// built on each run: Chrome is the stable Google serves that day, not pinned (reference/chrome.Dockerfile)
func buildChromeImage(root, testID string) (string, error) {
	base := chromeBaseTag(testID)
	if _, err := docker("tag", testID, base); err != nil {
		return "", err
	}
	// FROM the test image, it inherits that image's labels: its own value keeps the test image's lookup from
	// listing it
	label, err := inputsLabel(root, append(append([]string{dockerfile}, context...), chromeDockerfile))
	if err != nil {
		return "", err
	}
	source, err := os.ReadFile(filepath.Join(root, chromeDockerfile))
	if err != nil {
		return "", err
	}
	cmd := exec.Command("docker", "build", "-q", "--label", label, "--build-arg", "BASE="+base, "-")
	cmd.Stdin = bytes.NewReader(source)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker build chrome: %w", err)
	}
	id := strings.TrimSpace(string(out))
	if !imageID.MatchString(id) {
		return "", fmt.Errorf("docker gave no image ID for Chrome's: %s", id)
	}
	return id, nil
}

func copyBack(container, root string) error {
	cmd := exec.Command("docker", "cp", container+":/tmp/written.tar", "-")
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("docker cp written.tar: %w", err)
	}
	written, extractErr := extractWrittenTar(stdout, root)
	// drain stdout before Wait if extraction stopped early so docker cp does not block on a full pipe
	_, drainErr := io.Copy(io.Discard, stdout)
	waitErr := cmd.Wait()
	if extractErr != nil {
		return fmt.Errorf("copy back: %d file(s) copied, then %w", written, extractErr)
	}
	if drainErr != nil {
		return fmt.Errorf("copy back: %w", drainErr)
	}
	if waitErr != nil {
		return fmt.Errorf("docker cp written.tar: %w", waitErr)
	}
	if written > 0 {
		fmt.Printf("docker: %d written file(s) copied back\n", written)
	}
	return nil
}

// archive/tar writes USTAR/PAX headers without host extended attributes or
// AppleDouble ._ entries, which docker cp refuses on macOS ("operation not supported")
func writeRepositoryTar(out io.Writer, root string, files []string) error {
	tarWriter := tar.NewWriter(out)
	for _, relPath := range files {
		trimmed := strings.TrimSuffix(relPath, "/")
		localPath, err := cleanArchivePath(trimmed)
		if err != nil {
			return err
		}
		fsPath := filepath.Join(root, localPath)
		info, err := os.Lstat(fsPath)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 && !info.IsDir() {
			return fmt.Errorf("unsupported file mode %s for %s", info.Mode(), relPath)
		}
		linkTarget := ""
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err = os.Readlink(fsPath)
			if err != nil {
				return err
			}
			linkTarget = filepath.ToSlash(linkTarget)
		}
		header, err := tar.FileInfoHeader(info, linkTarget)
		if err != nil {
			return err
		}
		slashName := filepath.ToSlash(localPath)
		if info.IsDir() {
			slashName += "/"
		}
		header.Name = slashName
		header.Uid = 0
		header.Gid = 0
		header.Uname = ""
		header.Gname = ""
		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			if err := copyFileToTar(tarWriter, fsPath); err != nil {
				return err
			}
		}
	}
	return tarWriter.Close()
}

func copyFileToTar(tarWriter *tar.Writer, fsPath string) error {
	file, err := os.Open(fsPath)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(tarWriter, file)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// docker cp <container>:/tmp/written.tar - wraps /tmp/written.tar in an
// outer tar stream under its base name written.tar
func extractWrittenTar(outerStream io.Reader, root string) (int, error) {
	outerReader := tar.NewReader(outerStream)
	for {
		outerHeader, err := outerReader.Next()
		if errors.Is(err, io.EOF) {
			return 0, errors.New("written.tar missing from docker cp archive")
		}
		if err != nil {
			return 0, err
		}
		if strings.TrimPrefix(outerHeader.Name, "./") != "written.tar" {
			continue
		}
		if outerHeader.Typeflag != tar.TypeReg {
			return 0, fmt.Errorf("outer written.tar has unexpected type %d", outerHeader.Typeflag)
		}
		return extractInnerTar(outerReader, root)
	}
}

func extractInnerTar(innerStream io.Reader, root string) (int, error) {
	innerReader := tar.NewReader(innerStream)
	written := 0
	for {
		header, err := innerReader.Next()
		if errors.Is(err, io.EOF) {
			return written, nil
		}
		if err != nil {
			return written, err
		}
		if header.Typeflag != tar.TypeReg {
			return written, fmt.Errorf("written.tar entry %q: non-regular type %d", header.Name, header.Typeflag)
		}
		localPath, err := cleanArchivePath(header.Name)
		if err != nil {
			return written, err
		}
		if symlinkErr := ensureNoSymlinkParents(root, localPath); symlinkErr != nil {
			return written, symlinkErr
		}
		data, err := io.ReadAll(innerReader)
		if err != nil {
			return written, err
		}
		dstPath := filepath.Join(root, localPath)
		if mkErr := os.MkdirAll(filepath.Dir(dstPath), 0o755); mkErr != nil {
			return written, mkErr
		}
		perm := header.FileInfo().Mode().Perm()
		if perm == 0 {
			perm = 0o644
		}
		if writeErr := os.WriteFile(dstPath, data, perm); writeErr != nil {
			return written, writeErr
		}
		written++
	}
}

func cleanArchivePath(entryName string) (string, error) {
	trimmed := strings.TrimPrefix(entryName, "./")
	localPath, err := filepath.Localize(trimmed)
	if err != nil || localPath == "." || localPath == ".git" || strings.HasPrefix(localPath, ".git"+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive path %q", entryName)
	}
	return localPath, nil
}

func ensureNoSymlinkParents(root, localPath string) error {
	current := root
	for segment := range strings.SplitSeq(localPath, string(filepath.Separator)) {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink path %s", localPath)
		}
	}
	return nil
}

// the files git tracks or would track, as they are on disk: a copy of the
// whole checkout carried an untracked node_modules (101MB) and .claude/worktrees (124MB)
// beside the repository's 11MB. test/pictures-changed stays out: the copy back fills it.
func repositoryFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-z", "-co", "--exclude-standard")
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, path := range listedPaths(string(out)) {
		// ls-files lists a tracked file deleted on disk, which tar fails on
		if _, err := os.Lstat(filepath.Join(root, path)); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		files = append(files, path)
	}
	return files, nil
}

func listedPaths(listing string) []string {
	var paths []string
	for path := range strings.SplitSeq(listing, "\x00") {
		if path != "" && !strings.HasPrefix(path, records.ChangedPicturesDir+"/") {
			paths = append(paths, path)
		}
	}
	return paths
}

// the packages that read dist/ as written: the tests under test/ that serve it (kit.Shipped), the
// theme's test site, and the acceptance tests embedding it (the root package is `.` or plain, and reaches the list
// through a command that names no package of ./)
var distReaders = []string{"./acceptance", "./test/assets", "./test/page", "./test/pictures", "./test/rules", "./test/settings", "./test/surfaces", "./test/touch", "./zola"}

// with no package of ./ named, dist/ is rebuilt as well: a stale one fails a test silently, and a
// rebuild costs two seconds (measured on the mini)
func readsDist(command []string) bool {
	named := false
	for _, arg := range command {
		if !strings.HasPrefix(arg, "./") {
			continue
		}
		named = true
		base, _, _ := strings.Cut(arg, "...")
		if slices.ContainsFunc(distReaders, func(reader string) bool {
			return strings.HasPrefix(base, reader) || strings.HasPrefix(reader, base)
		}) {
			return true
		}
	}
	return !named
}

// each line a comment, the one `*`, or a `!path` after it: a line dropped in silence could leave the
// whole tree in the image's context, or a path out of the hash
func admittedByDockerignore(content string) ([]string, error) {
	var admitted []string
	excluded := false
	for line := range strings.SplitSeq(strings.TrimSuffix(content, "\n"), "\n") {
		switch {
		case strings.HasPrefix(line, "#"):
		case line == "*" && !excluded:
			excluded = true
		case strings.HasPrefix(line, "!") && excluded:
			admitted = append(admitted, line[1:])
		default:
			return nil, fmt.Errorf("line %q: want a comment, the one * or a !path after it", line)
		}
	}
	if !excluded {
		return nil, fmt.Errorf("no * line: nothing is left out of the image's context")
	}
	return admitted, nil
}
