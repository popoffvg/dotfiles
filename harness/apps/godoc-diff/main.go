// Command godoc-diff writes the Go doc of a package, or of a package tree, as one HTML page.
// The page marks each exported symbol that is new, changed, or removed since a git tag or commit.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const usage = `usage: godoc-diff [-base ref] [-out file.html] [dir | dir/...]

Writes the Go doc of the package in dir (default ".") as HTML and prints the file path.
With "dir/...", the page holds every package below dir in the same module.
The working tree, with uncommitted edits, is compared with the base ref.
`

func main() {
	base := flag.String("base", "", "git tag or commit to compare with (default: the latest tag, else HEAD)")
	out := flag.String("out", "", "HTML file to write (default: a file in the temp dir)")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	pattern := "."
	if flag.NArg() > 0 {
		pattern = flag.Arg(0)
	}
	path, err := run(parsePattern(pattern), gitRef(*base), *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "godoc-diff:", err)
		os.Exit(1)
	}
	fmt.Println(path)
}

func run(target pkgPattern, ref gitRef, outPath string) (string, error) {
	mod, err := findModule(target.dir)
	if err != nil {
		return "", err
	}
	repo, err := findRepo(mod.dir)
	if err != nil {
		return "", err
	}
	if ref == "" {
		ref = latestTagOrHead(repo)
	}
	commit, err := resolveCommit(repo, ref)
	if err != nil {
		return "", err
	}

	baseTree, err := os.MkdirTemp("", "godoc-diff-")
	if err != nil {
		return "", fmt.Errorf("create temp dir for %s: %w", ref, err)
	}
	defer os.RemoveAll(baseTree)
	baseMod, err := exportModule(repo, commit, mod, baseTree)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(mod.dir, target.dir)
	if err != nil {
		return "", fmt.Errorf("find %s inside module %s: %w", target.dir, mod.dir, err)
	}
	current, err := loadPackages(mod, rel, target.recursive)
	if err != nil {
		return "", err
	}
	before, err := loadPackages(baseMod, rel, target.recursive)
	if err != nil {
		return "", err
	}

	page := comparePackages(before, current)
	page.Module = mod.path
	page.NavTree = buildNavTree(mod.path, page.Packages)
	page.Ref = ref
	page.Commit = commit
	if outPath == "" {
		outPath = defaultOutPath(mod.path)
	}
	if err := writePage(outPath, page); err != nil {
		return "", err
	}
	return outPath, nil
}

type gitRef string

type pkgPattern struct {
	dir       string
	recursive bool
}

func parsePattern(pattern string) pkgPattern {
	dir, recursive := strings.CutSuffix(pattern, "...")
	dir = filepath.Clean(strings.TrimSuffix(dir, "/"))
	if dir == "" {
		dir = "."
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	return pkgPattern{dir: dir, recursive: recursive}
}

func defaultOutPath(module importPath) string {
	name := strings.NewReplacer("/", "_", ".", "_").Replace(string(module))
	return filepath.Join(os.TempDir(), "godoc-diff", name+".html")
}
