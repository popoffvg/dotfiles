package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// todoGraph is what `wm-graph.py` prints: the one parser of the spec, the TODO files, the ledger, and the branches.
// A TODO commit in Graph carries the plain label `◆ TODO-<id>` before its subject.
type todoGraph struct {
	NotesDir   string   `json:"notes_dir"`
	Repo       string   `json:"repo"`
	Spec       spec     `json:"spec"`
	Waves      [][]todo `json:"waves"`
	GraphScope string   `json:"graph_scope"`
	Graph      []string `json:"graph"`
}

type spec struct {
	Branch string `json:"branch"`
	Status string `json:"status"`
	Drives string `json:"drives"`
}

// todoID is the number of a TODO without its prefix: `23.1` for TODO-23.1.
type todoID string

type todoStatus string

type todo struct {
	ID            todoID     `json:"id"`
	Title         string     `json:"title"`
	Status        todoStatus `json:"status"`
	DependsOn     []todoID   `json:"depends_on"`
	OtherSpecDeps []todoID   `json:"other_spec_deps"`
	Increment     string     `json:"increment"`
	PRs           []string   `json:"prs"`
	Branch        string     `json:"branch"`
}

func (t todo) name() string {
	return "TODO-" + string(t.ID)
}

func (t todo) isOtherSpecDep(id todoID) bool {
	return slices.Contains(t.OtherSpecDeps, id)
}

func loadTodoGraph(args []string) (todoGraph, error) {
	script := todoGraphScript()
	out, err := exec.Command("python3", append([]string{script}, args...)...).Output()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return todoGraph{}, fmt.Errorf("run %s: %s", script, strings.TrimSpace(string(exitErr.Stderr)))
	}
	if err != nil {
		return todoGraph{}, fmt.Errorf("run %s: %w", script, err)
	}
	var graph todoGraph
	if err := json.Unmarshal(out, &graph); err != nil {
		return todoGraph{}, fmt.Errorf("read the JSON of %s: %w", script, err)
	}
	return graph, nil
}

func todoGraphScript() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "scripts", "wm-graph.py")
}

func (g todoGraph) todoFile(id todoID, suffix string) string {
	return filepath.Join(g.NotesDir, "todos", "TODO-"+string(id)+suffix)
}

func (g todoGraph) status(id todoID) todoStatus {
	for _, wave := range g.Waves {
		for _, t := range wave {
			if t.ID == id {
				return t.Status
			}
		}
	}
	return ""
}

func (g todoGraph) doneCount() (done, total int) {
	for _, wave := range g.Waves {
		for _, t := range wave {
			total++
			if t.Status == "done" {
				done++
			}
		}
	}
	return done, total
}
