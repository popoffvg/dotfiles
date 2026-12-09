package main

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"testing"
)

func TestChecksStateReportsFailBeforePending(t *testing.T) {
	results := []string{"SUCCESS", "PENDING", "FAILURE"}

	got := checksState(results)

	if got != "fail" {
		t.Fatalf("checksState(%v) = %q, want fail", results, got)
	}
}

func TestChecksStateTable(t *testing.T) {
	cases := []struct {
		results []string
		want    string
	}{
		{nil, "none"},
		{[]string{"SUCCESS", "NEUTRAL"}, "pass"},
		{[]string{"SUCCESS", ""}, "pending"},
		{[]string{"TIMED_OUT"}, "fail"},
	}
	for _, c := range cases {
		if got := checksState(c.results); got != c.want {
			t.Errorf("checksState(%v) = %q, want %q", c.results, got, c.want)
		}
	}
}

func TestSummarizePRMarksOpenDraftAsDraft(t *testing.T) {
	pr := ghPR{Number: 7, State: "OPEN", IsDraft: true, Mergeable: "CONFLICTING"}

	got := summarizePR(pr)

	if got.State != "DRAFT" || !got.Conflicts || got.Checks != "none" {
		t.Fatalf("summarizePR = %+v, want DRAFT with conflicts and no checks", got)
	}
}

func TestFilterTodosKeepsStreamAndText(t *testing.T) {
	todos := []todo{
		{ID: "S1-1", Title: "Add login", Stream: 1},
		{ID: "S1-2", Title: "Add logout", Stream: 1},
		{ID: "S2-1", Title: "Add login page", Stream: 2},
	}

	got := filterTodos(todos, 1, "login")

	ids := make([]string, len(got))
	for i, td := range got {
		ids[i] = td.ID
	}
	if !slices.Equal(ids, []string{"S1-1"}) {
		t.Fatalf("filterTodos ids = %v, want [S1-1]", ids)
	}
}

func TestSectionOrderAppendsUnknownStatus(t *testing.T) {
	todos := []todo{{Status: "impl"}, {Status: "parked"}}

	got := sectionOrder(todos)

	last := got[len(got)-1]
	if last.status != "parked" || last.glyph != unknownStatusStyle.glyph {
		t.Fatalf("last section = %+v, want parked with the unknown glyph", last)
	}
}

func TestBoardViewDrawsOneHeaderAndSelectsClickedCard(t *testing.T) {
	b := board{NotesDir: "/notes", Todos: []todo{
		{ID: "S1-1", Title: "Add login", Status: "impl", Stream: 1},
		{ID: "S1-2", Title: "Add logout", Status: "impl", Stream: 1},
	}}
	var m tea.Model = model{loading: true, filter: textinput.New()}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m, _ = m.Update(boardMsg{board: b})

	m, _ = m.Update(tea.MouseMsg{X: 50, Y: tuiHeaderRows + columnTitleRows + cardRows + cardGapRows, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	view := m.View()
	if n := strings.Count(view, "wm board"); n != 1 {
		t.Fatalf("view has %d headers, want 1:\n%s", n, view)
	}
	if rows := strings.Count(view, "\n") + 1; rows != 30 {
		t.Fatalf("view has %d rows, want the 30 rows of the window", rows)
	}
	if got, _ := m.(model).selected(); got.ID != "S1-2" {
		t.Fatalf("selected %q after click on the second card, want S1-2", got.ID)
	}
}
