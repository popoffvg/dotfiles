package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	prFields  = "number,url,title,state,isDraft,reviewDecision,mergeable,statusCheckRollup"
	ghWorkers = 8
)

// ghErrors receives gh failures; the TUI discards them so they do not break the screen.
var ghErrors io.Writer = os.Stderr

// board is what wm-board prints: every TODO of the spec with the state of its PRs.
type board struct {
	NotesDir string `json:"notes_dir"`
	Repo     string `json:"repo"`
	Spec     spec   `json:"spec"`
	Todos    []todo `json:"todos"`
	ReadAt   string `json:"read_at"`
}

type spec struct {
	Branch string `json:"branch"`
	Status string `json:"status"`
}

type todo struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	DependsOn  []string  `json:"depends_on"`
	PRs        []string  `json:"prs"`
	Branch     string    `json:"branch"`
	Stream     int       `json:"stream"`
	StreamSlug string    `json:"stream_slug"`
	PRStates   []prState `json:"pr_states"`
}

type prState struct {
	Number    int    `json:"number"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Review    string `json:"review"`
	Conflicts bool   `json:"conflicts"`
	Checks    string `json:"checks"`
}

// todoGraph is the part of the `wm-graph.py` JSON that wm-board reads.
type todoGraph struct {
	NotesDir string   `json:"notes_dir"`
	Repo     string   `json:"repo"`
	Spec     spec     `json:"spec"`
	Streams  []stream `json:"streams"`
}

type stream struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Todos []todo `json:"todos"`
}

type ghPR struct {
	Number         int    `json:"number"`
	URL            string `json:"url"`
	Title          string `json:"title"`
	State          string `json:"state"`
	IsDraft        bool   `json:"isDraft"`
	ReviewDecision string `json:"reviewDecision"`
	Mergeable      string `json:"mergeable"`
	Checks         []struct {
		Conclusion string `json:"conclusion"`
		State      string `json:"state"`
		Status     string `json:"status"`
	} `json:"statusCheckRollup"`
}

func readBoard(notesDir, repo string, withPRs bool) (board, error) {
	graph, err := loadTodoGraph(notesDir, repo)
	if err != nil {
		return board{}, err
	}
	var todos []todo
	for _, s := range graph.Streams {
		for _, t := range s.Todos {
			t.Stream, t.StreamSlug = s.ID, s.Slug
			todos = append(todos, t)
		}
	}
	if withPRs {
		todos = withPRStates(todos, graph.Repo)
	}
	return board{NotesDir: graph.NotesDir, Repo: graph.Repo, Spec: graph.Spec, Todos: todos, ReadAt: time.Now().Format("15:04:05")}, nil
}

func filterTodos(todos []todo, streamID int, text string) []todo {
	var kept []todo
	for _, t := range todos {
		inStream := streamID == 0 || t.Stream == streamID
		hasText := text == "" || strings.Contains(strings.ToLower(t.ID+" "+t.Title), text)
		if inStream && hasText {
			kept = append(kept, t)
		}
	}
	return kept
}

func readTodoFile(notesDir, repo, id string) (string, error) {
	graph, err := loadTodoGraph(notesDir, repo)
	if err != nil {
		return "", err
	}
	return todoFileText(graph.NotesDir, id)
}

func todoFileText(notesDir, id string) (string, error) {
	bareID := strings.TrimPrefix(id, "TODO-")
	matches, _ := filepath.Glob(filepath.Join(notesDir, "stream-*", "todos", "TODO-"+bareID+".md"))
	if len(matches) == 0 {
		return "", fmt.Errorf("show TODO-%s: no file in %s", bareID, notesDir)
	}
	text, err := os.ReadFile(matches[0])
	if err != nil {
		return "", fmt.Errorf("show TODO-%s: %w", bareID, err)
	}
	return string(text), nil
}

func withPRStates(todos []todo, repo string) []todo {
	result := make([]todo, len(todos))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range ghWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				t := todos[i]
				t.PRStates = prStatesOf(t, repo)
				result[i] = t
			}
		}()
	}
	for i := range todos {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return result
}

func prStatesOf(t todo, repo string) []prState {
	var found []ghPR
	switch {
	case len(t.PRs) > 0:
		for _, url := range t.PRs {
			var pr ghPR
			if ghJSON(repo, &pr, "pr", "view", url, "--json", prFields) {
				found = append(found, pr)
			}
		}
	case t.Branch != "" && repo != "":
		ghJSON(repo, &found, "pr", "list", "--state", "all", "--head", t.Branch, "--json", prFields)
	}
	states := make([]prState, 0, len(found))
	for _, pr := range found {
		states = append(states, summarizePR(pr))
	}
	return states
}

func summarizePR(pr ghPR) prState {
	state := pr.State
	if pr.IsDraft && state == "OPEN" {
		state = "DRAFT"
	}
	results := make([]string, 0, len(pr.Checks))
	for _, c := range pr.Checks {
		results = append(results, firstNonEmpty(c.Conclusion, c.State, c.Status))
	}
	return prState{
		Number: pr.Number, URL: pr.URL, Title: pr.Title, State: state,
		Review:    pr.ReviewDecision,
		Conflicts: pr.Mergeable == "CONFLICTING",
		Checks:    checksState(results),
	}
}

func checksState(results []string) string {
	if len(results) == 0 {
		return "none"
	}
	pending := false
	for _, r := range results {
		switch r {
		case "FAILURE", "ERROR", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED":
			return "fail"
		case "PENDING", "IN_PROGRESS", "QUEUED", "EXPECTED", "":
			pending = true
		}
	}
	if pending {
		return "pending"
	}
	return "pass"
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func loadTodoGraph(notesDir, repo string) (todoGraph, error) {
	script := todoGraphScript()
	args := []string{script}
	if notesDir != "" {
		args = append(args, notesDir)
	}
	if repo != "" {
		args = append(args, "--repo", repo)
	}
	out, err := exec.Command("python3", args...).Output()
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

func ghJSON(dir string, into any, args ...string) bool {
	cmd := exec.Command("gh", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(ghErrors, "wm-board: gh %s: %v\n", strings.Join(args[:3], " "), err)
		return false
	}
	if err := json.Unmarshal(out, into); err != nil {
		fmt.Fprintf(ghErrors, "wm-board: read gh %s JSON: %v\n", strings.Join(args[:3], " "), err)
		return false
	}
	return true
}
