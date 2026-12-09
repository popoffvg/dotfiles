package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

// statusStyle is one section of the board, in board order.
type statusStyle struct {
	status string
	glyph  string
	color  lipgloss.Color
}

var statusStyles = []statusStyle{
	{status: "todo", glyph: "○", color: "8"},
	{status: "blocked", glyph: "✗", color: "1"},
	{status: "impl", glyph: "◐", color: "3"},
	{status: "verify", glyph: "◑", color: "6"},
	{status: "done", glyph: "●", color: "2"},
}

var unknownStatusStyle = statusStyle{glyph: "?", color: "5"}

// markdownStyle is the glamour style; run sets it before the TUI starts, because a query inside the TUI breaks the screen.
var markdownStyle = "dark"

type checkStyle struct {
	mark  string
	color lipgloss.Color
}

var checkStyles = map[string]checkStyle{
	"pass":    {mark: "✓ CI", color: "2"},
	"fail":    {mark: "✗ CI", color: "1"},
	"pending": {mark: "● CI", color: "3"},
	"none":    {mark: "", color: "8"},
}

var prStateColors = map[string]lipgloss.Color{"OPEN": "2", "DRAFT": "8", "MERGED": "5", "CLOSED": "1"}

var (
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	boldStyle    = lipgloss.NewStyle().Bold(true)
	sectionStyle = lipgloss.NewStyle().Bold(true)
	cardStyle    = lipgloss.NewStyle().PaddingLeft(1).Border(lipgloss.NormalBorder(), false, false, false, true)
)

func renderBoard(b board) string {
	header := boldStyle.Render("wm board") + dimStyle.Render(fmt.Sprintf("  %s · spec %s · read %s", b.NotesDir, b.Spec.Status, b.ReadAt))
	sections := []string{header}
	for _, style := range sectionOrder(b.Todos) {
		var cards []string
		for _, t := range b.Todos {
			if t.Status == style.status {
				cards = append(cards, renderTodo(t, style))
			}
		}
		if len(cards) == 0 {
			continue
		}
		title := sectionStyle.Foreground(style.color).Render(fmt.Sprintf("%s · %d", style.status, len(cards)))
		sections = append(sections, "\n"+title, strings.Join(cards, "\n"))
	}
	return strings.Join(sections, "\n")
}

func sectionOrder(todos []todo) []statusStyle {
	order := slices.Clone(statusStyles)
	for _, t := range todos {
		known := slices.ContainsFunc(order, func(s statusStyle) bool { return s.status == t.Status })
		if !known {
			extra := unknownStatusStyle
			extra.status = t.Status
			order = append(order, extra)
		}
	}
	return order
}

func renderTodo(t todo, style statusStyle) string {
	glyph := lipgloss.NewStyle().Foreground(style.color).Render(style.glyph)
	lines := []string{fmt.Sprintf("%s %s  %s", glyph, boldStyle.Render("TODO-"+t.ID), t.Title)}
	lines = append(lines, dimStyle.Render(todoMeta(t)))
	for _, pr := range t.PRStates {
		lines = append(lines, renderPR(pr))
	}
	return cardStyle.BorderForeground(streamColor(t.Stream)).Render(strings.Join(lines, "\n"))
}

func todoMeta(t todo) string {
	branch := t.Branch
	if branch == "" {
		branch = "no branch"
	}
	meta := fmt.Sprintf("S%d %s · %s", t.Stream, t.StreamSlug, branch)
	if len(t.DependsOn) == 0 {
		return meta
	}
	needs := make([]string, len(t.DependsOn))
	for i, id := range t.DependsOn {
		needs[i] = "TODO-" + id
	}
	return meta + " · needs " + strings.Join(needs, ", ")
}

func renderPR(pr prState) string {
	check := checkStyles[pr.Checks]
	parts := []string{
		fmt.Sprintf("#%d", pr.Number),
		lipgloss.NewStyle().Foreground(prStateColors[pr.State]).Render(strings.ToLower(pr.State)),
	}
	if check.mark != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(check.color).Render(check.mark))
	}
	if pr.Review != "" {
		parts = append(parts, strings.ToLower(strings.ReplaceAll(pr.Review, "_", " ")))
	}
	if pr.Conflicts {
		parts = append(parts, lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("⚠ conflicts"))
	}
	return strings.Join(parts, " ") + dimStyle.Render("  "+pr.URL)
}

func streamColor(id int) lipgloss.Color {
	palette := []lipgloss.Color{"4", "5", "6", "3", "2", "1"}
	return palette[id%len(palette)]
}

func renderMarkdown(text string) string {
	frontMatter, body := splitFrontMatter(text)
	renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle(markdownStyle), glamour.WithWordWrap(100))
	if err != nil {
		return text
	}
	out, err := renderer.Render(body)
	if err != nil {
		return text
	}
	if frontMatter == "" {
		return out
	}
	return dimStyle.Render(frontMatter) + "\n" + out
}

func splitFrontMatter(text string) (frontMatter, body string) {
	rest, isFrontMatter := strings.CutPrefix(text, "---\n")
	if !isFrontMatter {
		return "", text
	}
	head, tail, closed := strings.Cut(rest, "\n---\n")
	if !closed {
		return "", text
	}
	return strings.TrimSpace(head), tail
}
