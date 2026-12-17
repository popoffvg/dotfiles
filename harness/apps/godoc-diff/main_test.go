package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const taggedSource = `// Package shapes draws shapes.
package shapes

// Circle is a round shape.
type Circle struct{ R float64 }

// Area returns the area.
func (c Circle) Area() float64 { return 3 * c.R * c.R }

// Scale grows a circle.
func Scale(c Circle, k float64) Circle { return Circle{c.R * k} }

// Unit is the unit circle.
var Unit = Circle{1}

// Gone goes away.
func Gone() {}

const (
	Small = 1
)
`

const editedSource = `// Package shapes draws shapes.
package shapes

// Circle is a round shape with a radius.
type Circle struct{ R float64 }

// Area returns the area.
func (c Circle) Area() float64 { return 3 * c.R * c.R }

// Perimeter returns the perimeter.
func (c Circle) Perimeter() float64 { return 6 * c.R }

// Scale grows a circle.
func Scale(c Circle, k float64, round bool) Circle { return Circle{c.R * k} }

// Unit is the unit circle.
var Unit = Circle{1}

const (
	Small = 1
	Large = 9
)
`

func TestRunMarksEachSymbolByItsChangeSinceTheTag(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, "go.mod"), "module example.com/shapes\n\ngo 1.25\n")
	writeFile(t, filepath.Join(repo, "shapes.go"), taggedSource)
	gitRun(t, repo, "init", "-q")
	gitRun(t, repo, "add", ".")
	gitRun(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "first")
	gitRun(t, repo, "tag", "v1.0.0")
	writeFile(t, filepath.Join(repo, "shapes.go"), editedSource)
	writeFile(t, filepath.Join(repo, "lines", "lines.go"), "package lines\n\n// Line is straight.\ntype Line struct{}\n")
	outPath := filepath.Join(t.TempDir(), "page.html")

	_, err := run(parsePattern(repo+"/..."), "", outPath)

	if err != nil {
		t.Fatalf("run: %v", err)
	}
	page := readFile(t, outPath)
	wants := []string{
		`id="example.com/shapes.Circle.Perimeter"`,
		`Compared with <b>v1.0.0</b>`,
		`<a href="#example.com/shapes.Circle.Perimeter">Circle.Perimeter</a><span class="badge added">added</span>`,
		`<a href="#example.com/shapes.Scale">Scale</a><span class="badge changed">changed</span>`,
		`<a href="#example.com/shapes.Circle">Circle</a><span class="badge doc">doc</span>`,
		`<a href="#example.com/shapes.Small">Small</a><span class="badge changed">changed</span>`,
		`<a href="#example.com/shapes.Gone.removed">Gone</a><span class="badge removed">removed</span>`,
		`<section class="package added" id="example.com/shapes/lines">`,
		`<a href="#example.com/shapes/lines">lines</a><span class="badge added">added</span>`,
		`<span class="delete">- func Scale(c Circle, k float64) Circle</span>`,
		`<span class="add">+ func Scale(c Circle, k float64, round bool) Circle</span>`,
		`<span class="delete">- Circle is a round shape.</span><span class="add">+ Circle is a round shape with a radius.</span>`,
	}
	for _, want := range wants {
		if !strings.Contains(page, want) {
			t.Errorf("page has no %s", want)
		}
	}
	if strings.Contains(page, `<a href="#example.com/shapes.Unit">`) {
		t.Errorf("page lists the unchanged var Unit as a change")
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}
