//go:build browser

// @invariant: Run in a copy of the repository: a probe writes results/<browser>.json, and
// the committed results stay the record of the runs each MEASURED.md names.
package probes

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/kit"
)

type run struct {
	env map[string]string
}

// @external: each in Chromium; the image has no system font of Apple's, so stack's
// stack draws Inter
var probes = map[string]run{
	"console": {env: map[string]string{"SITE": "{copy}/console-site"}},
	"details": {env: nil},
	"dialog":  {env: nil},
	"forced":  {env: nil},
	"popover": {env: nil},
	"scheme":  {env: nil},
	"select":  {env: nil},
	"stack":   {env: map[string]string{"EXPECT": "inter"}},
	"tap":     {env: nil},
}

var notRun = map[string]string{
	"anchor":             "reads apple.com live",
	"apple-account":      "reads Apple Account live, signed in",
	"apple.com":          "reads apple.com live (its report step prints what it read)",
	"asc":                "reads App Store Connect live, signed in",
	"developer-account":  "reads the developer account live, signed in",
	"feedback-assistant": "reads Feedback Assistant live, signed in",
	"icons":              "reads apple.com live",
	"tracking":           "reads apple.com live (derive and tables read what it wrote)",
	"air":                "Safari on air, over ssh",
}

func TestProbes(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(kit.Root, "reference"))
	if err != nil {
		t.Fatal(err)
	}
	var commands []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		gos, err := filepath.Glob(filepath.Join(kit.Root, "reference", e.Name(), "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(gos) > 0 {
			commands = append(commands, e.Name())
		}
	}
	for _, c := range commands {
		_, run := probes[c]
		_, skipped := notRun[c]
		if !run && !skipped {
			t.Errorf("reference/%s: not run here and not in notRun", c)
		}
	}
	for c := range notRun {
		if !slices.Contains(commands, c) {
			t.Errorf("notRun names reference/%s, no such command", c)
		}
	}

	tmpDir := t.TempDir()
	tree := filepath.Join(tmpDir, "ciderui")
	if err := copyRepoTree(kit.Root, tree); err != nil {
		t.Fatalf("copyRepoTree(%s, %s): %v", kit.Root, tree, err)
	}
	names := make([]string, 0, len(probes))
	for name := range probes {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		start := time.Now()
		cmd := exec.Command("go", "run", "./reference/"+name)
		cmd.Dir = tree
		cmd.Env = append(os.Environ(), "BROWSER=chromium")
		for envKey, envVal := range probes[name].env {
			cmd.Env = append(cmd.Env, envKey+"="+strings.ReplaceAll(envVal, "{copy}", tmpDir))
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s (%.1fs): %v\n%s", name, time.Since(start).Seconds(), err, out)
		}
	}
	t.Logf("probes: %d run, %d not run here", len(probes), len(notRun))
}

func copyRepoTree(srcRoot, dstRoot string) error {
	return filepath.WalkDir(srcRoot, func(srcPath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(srcRoot, srcPath)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(relPath)
		if slashRel == ".git" || slashRel == ".claude/worktrees" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			// @trap: in a git worktree .git is a regular file rather than a directory
			return nil
		}
		dstPath := filepath.Join(dstRoot, relPath)
		if entry.IsDir() {
			dirInfo, infoErr := entry.Info()
			if infoErr != nil {
				return infoErr
			}
			return os.MkdirAll(dstPath, dirInfo.Mode().Perm())
		}
		if entry.Type()&os.ModeSymlink != 0 {
			target, linkErr := os.Readlink(srcPath)
			if linkErr != nil {
				return linkErr
			}
			return os.Symlink(target, dstPath)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, info.Mode().Perm())
	})
}

func TestCopyRepoTree(t *testing.T) {
	srcRoot := t.TempDir()
	for _, dir := range []string{
		".git/objects",
		".claude/worktrees/branch-a",
		".claude/rules",
		"scripts",
	} {
		if err := os.MkdirAll(filepath.Join(srcRoot, dir), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(srcRoot, ".git/HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(.git/HEAD): %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcRoot, ".claude/worktrees/branch-a/file.go"), []byte("package ignored\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(worktree): %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcRoot, ".claude/rules/parts.md"), []byte("# rules\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(parts.md): %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcRoot, "go.mod"), []byte("module test\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(go.mod): %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcRoot, "scripts/run.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("WriteFile(scripts/run.sh): %v", err)
	}
	if err := os.Symlink("../go.mod", filepath.Join(srcRoot, "scripts/go.mod.link")); err != nil {
		t.Fatalf("Symlink(scripts/go.mod.link): %v", err)
	}

	dstRoot := filepath.Join(t.TempDir(), "copy")
	if err := copyRepoTree(srcRoot, dstRoot); err != nil {
		t.Fatalf("copyRepoTree() unexpected error: %v", err)
	}

	for _, excluded := range []string{".git", ".claude/worktrees"} {
		if _, err := os.Lstat(filepath.Join(dstRoot, excluded)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("copied %s: Lstat err = %v, want os.ErrNotExist", excluded, err)
		}
	}

	modInfo, err := os.Stat(filepath.Join(dstRoot, "go.mod"))
	if err != nil {
		t.Fatalf("Stat(go.mod): %v", err)
	}
	if modInfo.Mode()&0o111 != 0 {
		t.Errorf("go.mod mode = %v, want non-executable", modInfo.Mode())
	}

	scriptInfo, err := os.Stat(filepath.Join(dstRoot, "scripts/run.sh"))
	if err != nil {
		t.Fatalf("Stat(scripts/run.sh): %v", err)
	}
	if scriptInfo.Mode()&0o111 == 0 {
		t.Errorf("scripts/run.sh mode = %v, want executable bit preserved", scriptInfo.Mode())
	}

	linkTarget, err := os.Readlink(filepath.Join(dstRoot, "scripts/go.mod.link"))
	if err != nil {
		t.Fatalf("Readlink(scripts/go.mod.link): %v", err)
	}
	if linkTarget != "../go.mod" {
		t.Errorf("Readlink(scripts/go.mod.link) = %q, want %q", linkTarget, "../go.mod")
	}

	rulesBytes, err := os.ReadFile(filepath.Join(dstRoot, ".claude/rules/parts.md"))
	if err != nil {
		t.Fatalf("ReadFile(.claude/rules/parts.md): %v", err)
	}
	if got := string(rulesBytes); got != "# rules\n" {
		t.Errorf(".claude/rules/parts.md = %q, want %q", got, "# rules\n")
	}

	worktreeSrc := t.TempDir()
	if err := os.WriteFile(filepath.Join(worktreeSrc, ".git"), []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(.git file): %v", err)
	}
	worktreeDst := filepath.Join(t.TempDir(), "wt-copy")
	if err := copyRepoTree(worktreeSrc, worktreeDst); err != nil {
		t.Fatalf("copyRepoTree(worktree) unexpected error: %v", err)
	}
	if _, statErr := os.Lstat(filepath.Join(worktreeDst, ".git")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("worktree .git file Lstat = %v, want os.ErrNotExist", statErr)
	}
}
