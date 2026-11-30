package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestFrameShowsWavesAndTheSelectedTodo(t *testing.T) {
	graph := sampleGraph(t)

	frame := ansi.Strip(render(t, graph))

	for _, want := range []string{"⎇ MILAB-7260/create-resource-tree", "1/3 done", "wave 1", "wave 2", "TODO-23.1", "TODO-23.2", "Keep the work blob list", "1 TODO"} {
		if !strings.Contains(frame, want) {
			t.Errorf("the frame is missing %q\n%s", want, frame)
		}
	}
}

func TestCursorStepsOverWaveHeadings(t *testing.T) {
	graph := sampleGraph(t)
	m := loaded(t, graph)

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	selected, ok := next.(model).selected()
	if !ok || selected.ID != "23.2" {
		t.Fatalf("after j the cursor is on %q, want TODO-23.2", selected.ID)
	}
}

func TestCommitsTabShowsTheGraphAndTheBranch(t *testing.T) {
	graph := sampleGraph(t)
	m := loaded(t, graph)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("4")})

	frame := ansi.Strip(next.View())
	for _, want := range []string{"commits of the TODO branches (1)", "◆ TODO-23.2 feat: back up", "⎇ MILAB-7260/storagectl-work-backup", "← 23.1, 18.2↗"} {
		if !strings.Contains(frame, want) {
			t.Errorf("the frame is missing %q\n%s", want, frame)
		}
	}
}

func sampleGraph(t *testing.T) todoGraph {
	t.Helper()
	notesDir := t.TempDir()
	todosDir := filepath.Join(notesDir, "todos")
	if err := os.Mkdir(todosDir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nstatus: done\n---\n\n# TODO-23.1: Keep the work blob list\n\n## Outcome\n\nKeep the work blob list of the read point.\n"
	if err := os.WriteFile(filepath.Join(todosDir, "TODO-23.1.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return todoGraph{
		NotesDir: notesDir,
		Spec:     spec{Branch: "MILAB-7260/create-resource-tree", Status: "review"},
		Waves: [][]todo{
			{{ID: "23.1", Title: "Keep the work blob list", Status: "done", Increment: "7/7"}},
			{
				{ID: "23.2", Title: "Back up a snapshot", Status: "impl", Increment: "5/16", Branch: "MILAB-7260/storagectl-work-backup", DependsOn: []todoID{"23.1", "18.2"}, OtherSpecDeps: []todoID{"18.2"}},
				{ID: "23.3", Title: "Leave no local file", Status: "todo", Increment: "0/4"},
			},
		},
		GraphScope: "the TODO branches (1), not in origin/main, down to the oldest TODO commit",
		Graph:      []string{"* 70665e1c1 ◆ TODO-23.2 feat: back up the work blobs"},
	}
}

func loaded(t *testing.T, graph todoGraph) tea.Model {
	t.Helper()
	var m tea.Model = newModel(nil, "dark")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 160, Height: 30})
	m, _ = m.Update(loadedMsg{graph: graph})
	return m
}

func render(t *testing.T, graph todoGraph) string {
	t.Helper()
	return loaded(t, graph).View()
}
