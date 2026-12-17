package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type importPath string

// module is a Go module on disk: the path from its go.mod and the dir that holds the go.mod.
type module struct {
	path importPath
	dir  string
}

func (m module) importPathOf(dir string) importPath {
	rel, err := filepath.Rel(m.dir, dir)
	if err != nil || rel == "." {
		return m.path
	}
	return importPath(string(m.path) + "/" + filepath.ToSlash(rel))
}

func findModule(dir string) (module, error) {
	for d := dir; ; d = filepath.Dir(d) {
		data, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err == nil {
			path, err := modulePathOf(data)
			if err != nil {
				return module{}, fmt.Errorf("read module path of %s: %w", d, err)
			}
			return module{path: path, dir: d}, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return module{}, fmt.Errorf("read go.mod in %s: %w", d, err)
		}
		if filepath.Dir(d) == d {
			return module{}, fmt.Errorf("find go.mod above %s: no go.mod found", dir)
		}
	}
}

func modulePathOf(gomod []byte) (importPath, error) {
	for line := range strings.Lines(string(gomod)) {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "module" {
			continue
		}
		path, err := strconv.Unquote(fields[1])
		if err != nil {
			path = fields[1]
		}
		return importPath(path), nil
	}
	return "", errors.New("go.mod has no module line")
}

func findRepo(dir string) (string, error) {
	out, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("find git repo of %s: %w", dir, err)
	}
	return out, nil
}

func latestTagOrHead(repo string) gitRef {
	tag, err := git(repo, "describe", "--tags", "--abbrev=0")
	if err != nil || tag == "" {
		return "HEAD"
	}
	return gitRef(tag)
}

func resolveCommit(repo string, ref gitRef) (string, error) {
	commit, err := git(repo, "rev-parse", "--verify", "--quiet", string(ref)+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve git ref %q: no such tag or commit", ref)
	}
	return commit, nil
}

// exportModule writes the module files of one commit into dest and returns that copy of the module.
// A module that the commit does not have gives an empty dir, so every package of it counts as new.
func exportModule(repo, commit string, mod module, dest string) (module, error) {
	rel, err := filepath.Rel(repo, mod.dir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return module{}, fmt.Errorf("find module %s inside repo %s: the module is outside the repo", mod.dir, repo)
	}
	baseMod := module{path: mod.path, dir: filepath.Join(dest, rel)}
	if rel != "." && !commitHasPath(repo, commit, rel) {
		return baseMod, nil
	}

	archive := exec.Command("git", "-C", repo, "archive", "--format=tar", commit, "--", rel)
	untar := exec.Command("tar", "-x", "-C", dest)
	var archiveErr, untarErr bytes.Buffer
	archive.Stderr = &archiveErr
	untar.Stderr = &untarErr
	untar.Stdin, err = archive.StdoutPipe()
	if err != nil {
		return module{}, fmt.Errorf("pipe git archive of %s: %w", commit, err)
	}
	if err := untar.Start(); err != nil {
		return module{}, fmt.Errorf("start tar for %s: %w", commit, err)
	}
	if err := archive.Run(); err != nil {
		return module{}, fmt.Errorf("git archive %s -- %s: %w: %s", commit, rel, err, archiveErr.String())
	}
	if err := untar.Wait(); err != nil {
		return module{}, fmt.Errorf("extract git archive of %s: %w: %s", commit, err, untarErr.String())
	}
	return baseMod, nil
}

func commitHasPath(repo, commit, rel string) bool {
	_, err := git(repo, "cat-file", "-e", commit+":"+filepath.ToSlash(rel))
	return err == nil
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
