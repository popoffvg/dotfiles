package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// detailTab is one view of the selected TODO in the right pane. A tab with no file suffix shows the commit graph.
type detailTab struct {
	key        string
	label      string
	fileSuffix string
}

var detailTabs = []detailTab{
	{key: "1", label: "TODO", fileSuffix: ".md"},
	{key: "2", label: "agent", fileSuffix: ".agent.md"},
	{key: "3", label: "test", fileSuffix: ".test.md"},
	{key: "4", label: "commits"},
}

type statusStyle struct {
	glyph string
	color lipgloss.Color
}

var statusStyles = map[todoStatus]statusStyle{
	"done":    {glyph: "●", color: "2"},
	"verify":  {glyph: "◑", color: "6"},
	"impl":    {glyph: "◐", color: "3"},
	"todo":    {glyph: "○", color: "8"},
	"blocked": {glyph: "✗", color: "1"},
}

var unknownStatusStyle = statusStyle{glyph: "?", color: "5"}

const (
	headerHeight   = 3
	footerHeight   = 1
	listMaxWidth   = 72
	incrementWidth = 6
)

var (
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	boldStyle     = lipgloss.NewStyle().Bold(true)
	branchStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	specStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	activeTab     = lipgloss.NewStyle().Bold(true).Underline(true)
	paneBorder    = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("8")).PaddingLeft(1)
	frontmatter   = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)
	incrementForm = regexp.MustCompile(`^(\d+)/(\d+)$`)
	todoLabel     = regexp.MustCompile(`◆ TODO-(\d+(?:\.\d+)*)`)
)

type loadedMsg struct {
	graph todoGraph
	err   error
}

type actionDoneMsg struct {
	note string
}

// listRow is one line of the left pane: a wave heading when todo is nil, else a TODO.
type listRow struct {
	wave int
	todo *todo
}

type model struct {
	args          []string
	markdownStyle string
	graph         todoGraph
	rows          []listRow
	cursor        int
	listOffset    int
	tab           int
	detail        viewport.Model
	width         int
	height        int
	loading       bool
	err           error
	note          string
	rendered      map[string]string
}

func newModel(args []string, markdownStyle string) model {
	return model{args: args, markdownStyle: markdownStyle, loading: true, rendered: map[string]string{}}
}

func (m model) Init() tea.Cmd {
	return loadCmd(m.args)
}

func loadCmd(args []string) tea.Cmd {
	return func() tea.Msg {
		graph, err := loadTodoGraph(args)
		return loadedMsg{graph: graph, err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.rendered = map[string]string{}
		m.refreshDetail()
		return m, nil
	case loadedMsg:
		m.loading = false
		m.err = msg.err
		m.graph = msg.graph
		m.rows = listRows(msg.graph)
		m.cursor = clamp(m.cursor, 0, len(m.rows)-1)
		m.moveCursor(0)
		m.rendered = map[string]string{}
		m.refreshDetail()
		return m, nil
	case actionDoneMsg:
		m.note = msg.note
		return m, nil
	case tea.MouseMsg:
		var cmd tea.Cmd
		m.detail, cmd = m.detail.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)
	case "tab":
		m.tab = (m.tab + 1) % len(detailTabs)
	case "shift+tab":
		m.tab = (m.tab + len(detailTabs) - 1) % len(detailTabs)
	case "enter", "o":
		return m, m.openSelectedFile()
	case "p":
		return m, m.openSelectedPR()
	case "r":
		m.loading = true
		m.note = ""
		return m, loadCmd(m.args)
	default:
		tab := slices.IndexFunc(detailTabs, func(t detailTab) bool { return t.key == key.String() })
		if tab < 0 {
			var cmd tea.Cmd
			m.detail, cmd = m.detail.Update(key)
			return m, cmd
		}
		m.tab = tab
	}
	m.refreshDetail()
	return m, nil
}

// moveCursor steps over wave headings, so the cursor always sits on a TODO.
func (m *model) moveCursor(step int) {
	direction := step
	if direction == 0 {
		direction = 1
	}
	next := m.cursor + step
	for next >= 0 && next < len(m.rows) && m.rows[next].todo == nil {
		next += direction
	}
	if next >= 0 && next < len(m.rows) {
		m.cursor = next
	}
}

func (m model) selected() (todo, bool) {
	if m.cursor < 0 || m.cursor >= len(m.rows) || m.rows[m.cursor].todo == nil {
		return todo{}, false
	}
	return *m.rows[m.cursor].todo, true
}

func (m model) openSelectedFile() tea.Cmd {
	selected, ok := m.selected()
	tab := detailTabs[m.tab]
	if !ok || tab.fileSuffix == "" {
		return nil
	}
	path := m.graph.todoFile(selected.ID, tab.fileSuffix)
	home, _ := os.UserHomeDir()
	return runCmd("opened "+filepath.Base(path), filepath.Join(home, ".claude", "scripts", "open-file.sh"), path)
}

func (m model) openSelectedPR() tea.Cmd {
	selected, ok := m.selected()
	if !ok || len(selected.PRs) == 0 {
		return func() tea.Msg { return actionDoneMsg{note: "no PR for this TODO"} }
	}
	return runCmd("opened "+selected.PRs[0], "open", selected.PRs[0])
}

func runCmd(doneNote string, name string, args ...string) tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			return actionDoneMsg{note: fmt.Sprintf("%s %s: %v %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))}
		}
		return actionDoneMsg{note: doneNote}
	}
}

func listRows(graph todoGraph) []listRow {
	var rows []listRow
	for waveIndex, wave := range graph.Waves {
		rows = append(rows, listRow{wave: waveIndex + 1})
		for i := range wave {
			rows = append(rows, listRow{wave: waveIndex + 1, todo: &wave[i]})
		}
	}
	return rows
}

func (m *model) refreshDetail() {
	bodyHeight := m.height - headerHeight - footerHeight
	m.detail.Width = m.detailWidth()
	m.detail.Height = max(bodyHeight-detailMetaHeight, 1)
	m.detail.SetContent(m.detailContent())
	m.detail.GotoTop()
	m.listOffset = scrollOffset(m.cursor, m.listOffset, bodyHeight)
}

const detailMetaHeight = 4

func (m model) detailContent() string {
	selected, ok := m.selected()
	if !ok {
		return ""
	}
	tab := detailTabs[m.tab]
	if tab.fileSuffix == "" {
		return m.commitsContent()
	}
	return m.markdown(m.graph.todoFile(selected.ID, tab.fileSuffix))
}

func (m model) commitsContent() string {
	if len(m.graph.Graph) == 0 {
		return dimStyle.Render("no commit graph: no TODO branch or spec branch in " + m.graph.Repo)
	}
	lines := []string{boldStyle.Render("commits") + " " + dimStyle.Render("of "+m.graph.GraphScope)}
	for _, line := range m.graph.Graph {
		lines = append(lines, ansi.Truncate(m.colorTodoLabel(line), m.detail.Width, "…"))
	}
	return strings.Join(lines, "\n")
}

func (m model) colorTodoLabel(line string) string {
	return todoLabel.ReplaceAllStringFunc(line, func(label string) string {
		id := todoID(todoLabel.FindStringSubmatch(label)[1])
		return boldStyle.Foreground(styleOf(m.graph.status(id)).color).Render(label)
	})
}

func styleOf(status todoStatus) statusStyle {
	if style, ok := statusStyles[status]; ok {
		return style
	}
	return unknownStatusStyle
}

func (m model) markdown(path string) string {
	cacheKey := fmt.Sprintf("%s@%d", path, m.detail.Width)
	if text, ok := m.rendered[cacheKey]; ok {
		return text
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return dimStyle.Render("no file " + path)
	}
	renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle(m.markdownStyle), glamour.WithWordWrap(m.detail.Width-2))
	if err != nil {
		return string(source)
	}
	text, err := renderer.Render(frontmatter.ReplaceAllString(string(source), ""))
	if err != nil {
		return string(source)
	}
	m.rendered[cacheKey] = text
	return text
}

func (m model) View() string {
	switch {
	case m.width == 0:
		return ""
	case m.err != nil:
		return "wm-graph: " + m.err.Error() + "\n\n" + dimStyle.Render("r reload · q quit")
	case m.loading && len(m.rows) == 0:
		return dimStyle.Render("reading the TODOs …")
	}
	bodyHeight := m.height - headerHeight - footerHeight
	list := lipgloss.NewStyle().Width(m.listWidth()).Height(bodyHeight).Render(m.listView(bodyHeight))
	detail := paneBorder.Height(bodyHeight).Render(m.detailMeta() + "\n" + m.detail.View())
	return lipgloss.JoinVertical(lipgloss.Left, m.header(), lipgloss.JoinHorizontal(lipgloss.Top, list, detail), m.footer())
}

func (m model) header() string {
	done, total := m.graph.doneCount()
	branch := m.graph.Spec.Branch
	if branch == "" {
		branch = "(no branch in spec)"
	}
	title := fmt.Sprintf("%s  %s  %s %d/%d done", specStyle.Render("⎇ "+branch), dimStyle.Render("spec "+m.graph.Spec.Status), progressBar(done, total, 20), done, total)
	drives := dimStyle.Render(ansi.Truncate(m.graph.Spec.Drives, m.width, "…"))
	notesDir := dimStyle.Render(ansi.Truncate(m.graph.NotesDir, m.width, "…"))
	return lipgloss.JoinVertical(lipgloss.Left, title, drives, notesDir)
}

func (m model) listView(height int) string {
	end := min(m.listOffset+height, len(m.rows))
	lines := make([]string, 0, end-m.listOffset)
	for i := m.listOffset; i < end; i++ {
		lines = append(lines, m.listLine(i))
	}
	return strings.Join(lines, "\n")
}

func (m model) listLine(index int) string {
	row := m.rows[index]
	width := m.listWidth()
	if row.todo == nil {
		return boldStyle.Render(fmt.Sprintf("wave %d", row.wave))
	}
	style := styleOf(row.todo.Status)
	status := lipgloss.NewStyle().Foreground(style.color).Render(style.glyph)
	name := boldStyle.Render(fmt.Sprintf("%-10s", row.todo.name()))
	progress := incrementBar(row.todo.Increment)
	titleWidth := width - lipgloss.Width(status) - lipgloss.Width(name) - lipgloss.Width(progress) - 5
	title := ansi.Truncate(row.todo.Title, max(titleWidth, 1), "…")
	line := fmt.Sprintf(" %s %s %-*s %s", status, name, max(titleWidth, 1), title, progress)
	if index == m.cursor {
		return selectedStyle.Width(width).Render(line)
	}
	return line
}

func (m model) detailMeta() string {
	selected, ok := m.selected()
	if !ok {
		return strings.Repeat("\n", detailMetaHeight-2)
	}
	style := styleOf(selected.Status)
	title := boldStyle.Render(selected.name()+": ") + selected.Title
	facts := []string{lipgloss.NewStyle().Foreground(style.color).Render(style.glyph + " " + string(selected.Status))}
	if selected.Increment != "" {
		facts = append(facts, "increment "+selected.Increment)
	}
	if selected.Branch != "" {
		facts = append(facts, branchStyle.Render("⎇ "+selected.Branch))
	}
	for _, pr := range selected.PRs {
		facts = append(facts, "PR #"+pr[strings.LastIndex(pr, "/")+1:])
	}
	if len(selected.DependsOn) > 0 {
		facts = append(facts, dimStyle.Render("← "+depsText(selected)))
	}
	return strings.Join([]string{
		ansi.Truncate(title, m.detailWidth(), "…"),
		ansi.Truncate(strings.Join(facts, dimStyle.Render(" · ")), m.detailWidth(), "…"),
		m.tabBar(),
	}, "\n")
}

func depsText(t todo) string {
	deps := make([]string, len(t.DependsOn))
	for i, id := range t.DependsOn {
		deps[i] = string(id)
		if t.isOtherSpecDep(id) {
			deps[i] += "↗"
		}
	}
	return strings.Join(deps, ", ")
}

func (m model) tabBar() string {
	tabs := make([]string, len(detailTabs))
	for i, tab := range detailTabs {
		label := tab.key + " " + tab.label
		tabs[i] = dimStyle.Render(label)
		if i == m.tab {
			tabs[i] = activeTab.Render(label)
		}
	}
	return strings.Join(tabs, "   ")
}

func (m model) footer() string {
	help := fmt.Sprintf("j/k TODO · 1-%d tab · enter open file · p PR · pgup/pgdn scroll · r reload · q quit", len(detailTabs))
	if m.note != "" {
		help = m.note + "  ·  " + help
	}
	return dimStyle.Render(ansi.Truncate(help, m.width, "…"))
}

func (m model) listWidth() int {
	return min(listMaxWidth, m.width*45/100)
}

func (m model) detailWidth() int {
	return max(m.width-m.listWidth()-2, 10)
}

func incrementBar(increment string) string {
	match := incrementForm.FindStringSubmatch(increment)
	if match == nil {
		return strings.Repeat(" ", incrementWidth+6)
	}
	approved, _ := strconv.Atoi(match[1])
	total, _ := strconv.Atoi(match[2])
	return fmt.Sprintf("%s %2d/%-2d", progressBar(approved, total, incrementWidth), approved, total)
}

func progressBar(part, total, width int) string {
	filled := 0
	if total > 0 {
		filled = width * part / total
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", width-filled))
}

// scrollOffset keeps the cursor row inside a window of the given height.
func scrollOffset(cursor, offset, height int) int {
	switch {
	case height <= 0:
		return 0
	case cursor < offset:
		return cursor
	case cursor >= offset+height:
		return cursor - height + 1
	}
	return offset
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
