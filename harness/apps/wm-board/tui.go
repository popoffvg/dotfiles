package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	refreshEvery    = 30 * time.Second
	tuiHeaderRows   = 2
	columnTitleRows = 2
	cardRows        = 4
	cardGapRows     = 1
	footerRows      = 1
)

// column is one status of the board with the TODOs that have it.
type column struct {
	style statusStyle
	todos []todo
}

type boardMsg struct {
	board board
	err   error
}

type tickMsg struct{}

type model struct {
	opts      options
	board     board
	err       error
	loading   bool
	columns   []column
	col, row  int
	offsets   []int
	width     int
	height    int
	streamIdx int
	filter    textinput.Model
	filtering bool
	detail    *viewport.Model
	note      string
}

func runTUI(opts options) error {
	filter := textinput.New()
	filter.Prompt = "/"
	filter.SetValue(opts.filter)
	m := model{opts: opts, loading: true, filter: filter}
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.load(), tick())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.detail != nil {
			m.detail.Width, m.detail.Height = m.width, m.bodyHeight()
		}
		return m, nil
	case boardMsg:
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.board = msg.board
			m.regroup()
		}
		return m, nil
	case tickMsg:
		if m.loading {
			return m, tick()
		}
		m.loading = true
		return m, tea.Batch(m.load(), tick())
	case tea.KeyMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}
		if m.detail != nil {
			return m.updateDetail(msg)
		}
		return m.updateBoardKey(msg)
	case tea.MouseMsg:
		if m.detail != nil {
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonRight {
				m.detail = nil
				return m, nil
			}
			vp, cmd := m.detail.Update(msg)
			m.detail = &vp
			return m, cmd
		}
		return m.updateBoardMouse(msg)
	}
	return m, nil
}

func (m model) updateBoardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.note = ""
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h":
		m.moveColumn(-1)
	case "right", "l":
		m.moveColumn(1)
	case "up", "k":
		m.moveRow(-1)
	case "down", "j":
		m.moveRow(1)
	case "enter":
		m.openDetail()
	case "o":
		m.openPR()
	case "r":
		if !m.loading {
			m.loading = true
			return m, m.load()
		}
	case "s":
		m.streamIdx = (m.streamIdx + 1) % (len(m.streams()) + 1)
		m.regroup()
	case "/":
		m.filtering = true
		m.filter.Focus()
		return m, textinput.Blink
	case "esc":
		m.filter.SetValue("")
		m.streamIdx = 0
		m.regroup()
	}
	return m, nil
}

func (m model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc":
		if msg.String() == "esc" {
			m.filter.SetValue("")
		}
		m.filtering = false
		m.filter.Blur()
		m.regroup()
		return m, nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.regroup()
	return m, cmd
}

func (m model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		m.detail = nil
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "o":
		m.openPR()
		return m, nil
	}
	vp, cmd := m.detail.Update(msg)
	m.detail = &vp
	return m, cmd
}

func (m model) updateBoardMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	col, row, onCard := m.cardAt(msg.X, msg.Y)
	switch {
	case msg.Button == tea.MouseButtonWheelUp && col >= 0:
		m.col = col
		m.moveRow(-1)
	case msg.Button == tea.MouseButtonWheelDown && col >= 0:
		m.col = col
		m.moveRow(1)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && onCard:
		isSelected := col == m.col && row == m.row
		m.col, m.row = col, row
		if isSelected {
			m.openDetail()
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.detail != nil {
		return lipgloss.JoinVertical(lipgloss.Left, m.headerView(), m.detail.View(), m.footerView())
	}
	return lipgloss.JoinVertical(lipgloss.Left, m.headerView(), m.columnsView(), m.footerView())
}

func (m model) headerView() string {
	state := "read " + m.board.ReadAt
	if m.loading {
		state = "loading…"
	}
	scope := "all streams"
	if s, ok := m.selectedStream(); ok {
		scope = fmt.Sprintf("S%d %s", s.ID, s.Slug)
	}
	if text := m.filter.Value(); text != "" {
		scope += " · /" + text
	}
	line := boldStyle.Render("wm board") + dimStyle.Render(fmt.Sprintf("  %s · spec %s · %s · %s", m.board.NotesDir, m.board.Spec.Status, scope, state))
	if m.err != nil {
		line = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("wm-board: " + m.err.Error())
	}
	return ansi.Truncate(line, m.width, "…") + "\n"
}

func (m model) footerView() string {
	help := "←→↑↓/hjkl move · click select · click again/enter open · o open PR · s stream · / filter · r reload · q quit"
	if m.detail != nil {
		help = "↑↓/wheel scroll · o open PR · esc/right click back · q back"
	}
	if m.filtering {
		help = m.filter.View()
	}
	if m.note != "" {
		help = m.note
	}
	return dimStyle.Render(ansi.Truncate(help, m.width, "…"))
}

func (m model) columnsView() string {
	if len(m.columns) == 0 {
		return lipgloss.NewStyle().Height(m.bodyHeight()).Render(dimStyle.Render("no TODOs"))
	}
	width := m.columnWidth()
	visible := m.visibleCards()
	views := make([]string, len(m.columns))
	for c, column := range m.columns {
		title := sectionStyle.Foreground(column.style.color).Render(fmt.Sprintf("%s · %d", column.style.status, len(column.todos)))
		parts := []string{ansi.Truncate(title, width, "…"), ""}
		end := min(m.offsets[c]+visible, len(column.todos))
		for r := m.offsets[c]; r < end; r++ {
			parts = append(parts, m.cardView(column.todos[r], column.style, width, c == m.col && r == m.row), "")
		}
		views[c] = lipgloss.NewStyle().Width(width).Height(m.bodyHeight()).MaxHeight(m.bodyHeight()).Render(strings.Join(parts, "\n"))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, views...)
}

func (m model) cardView(t todo, style statusStyle, width int, isSelected bool) string {
	inner := max(width-3, 1)
	glyph := lipgloss.NewStyle().Foreground(style.color).Render(style.glyph)
	lines := []string{
		glyph + " " + boldStyle.Render("TODO-"+t.ID),
		t.Title,
		dimStyle.Render(todoMeta(t)),
		prSummary(t),
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, inner, "…")
	}
	card := lipgloss.NewStyle().Width(inner+1).PaddingLeft(1).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(streamColor(t.Stream))
	if isSelected {
		card = card.Border(lipgloss.ThickBorder(), false, false, false, true).Background(lipgloss.Color("236"))
	}
	return card.Render(strings.Join(lines, "\n"))
}

func prSummary(t todo) string {
	if len(t.PRStates) == 0 {
		return dimStyle.Render("no PR")
	}
	line := renderPR(t.PRStates[0])
	if len(t.PRStates) > 1 {
		line = fmt.Sprintf("%s +%d", line, len(t.PRStates)-1)
	}
	return line
}

func (m *model) regroup() {
	selectedID := ""
	if t, ok := m.selected(); ok {
		selectedID = t.ID
	}
	todos := filterTodos(m.board.Todos, m.streamFilter(), strings.ToLower(m.filter.Value()))
	m.columns = m.columns[:0]
	for _, style := range sectionOrder(m.board.Todos) {
		var in []todo
		for _, t := range todos {
			if t.Status == style.status {
				in = append(in, t)
			}
		}
		m.columns = append(m.columns, column{style: style, todos: in})
	}
	m.offsets = make([]int, len(m.columns))
	m.col, m.row = 0, 0
	for c, column := range m.columns {
		if r := slices.IndexFunc(column.todos, func(t todo) bool { return t.ID == selectedID }); r >= 0 {
			m.col, m.row = c, r
		}
	}
	m.clampRow()
}

func (m *model) moveColumn(delta int) {
	if len(m.columns) == 0 {
		return
	}
	m.col = (m.col + delta + len(m.columns)) % len(m.columns)
	m.clampRow()
}

func (m *model) moveRow(delta int) {
	m.row += delta
	m.clampRow()
}

func (m *model) clampRow() {
	if len(m.columns) == 0 {
		return
	}
	count := len(m.columns[m.col].todos)
	m.row = max(min(m.row, count-1), 0)
	visible := m.visibleCards()
	offset := m.offsets[m.col]
	if m.row < offset {
		offset = m.row
	}
	if m.row >= offset+visible {
		offset = m.row - visible + 1
	}
	m.offsets[m.col] = max(offset, 0)
}

func (m model) cardAt(x, y int) (col, row int, onCard bool) {
	if len(m.columns) == 0 || m.columnWidth() == 0 {
		return -1, -1, false
	}
	col = x / m.columnWidth()
	if col >= len(m.columns) {
		return -1, -1, false
	}
	top := y - tuiHeaderRows - columnTitleRows
	if top < 0 || top%(cardRows+cardGapRows) >= cardRows {
		return col, -1, false
	}
	row = m.offsets[col] + top/(cardRows+cardGapRows)
	return col, row, row < len(m.columns[col].todos)
}

func (m *model) openDetail() {
	t, ok := m.selected()
	if !ok {
		return
	}
	text, err := todoFileText(m.board.NotesDir, t.ID)
	if err != nil {
		m.note = err.Error()
		return
	}
	var prs []string
	for _, pr := range t.PRStates {
		prs = append(prs, renderPR(pr))
	}
	content := renderMarkdown(text)
	if len(prs) > 0 {
		content = strings.Join(prs, "\n") + "\n" + content
	}
	vp := viewport.New(m.width, m.bodyHeight())
	vp.SetContent(content)
	m.detail = &vp
}

func (m *model) openPR() {
	t, ok := m.selected()
	if !ok || len(t.PRStates) == 0 {
		m.note = "no PR for this TODO"
		return
	}
	if err := exec.Command("open", t.PRStates[0].URL).Start(); err != nil {
		m.note = fmt.Sprintf("open %s: %v", t.PRStates[0].URL, err)
	}
}

func (m model) selected() (todo, bool) {
	if m.col >= len(m.columns) || m.row >= len(m.columns[m.col].todos) {
		return todo{}, false
	}
	return m.columns[m.col].todos[m.row], true
}

func (m model) streams() []stream {
	var found []stream
	for _, t := range m.board.Todos {
		if !slices.ContainsFunc(found, func(s stream) bool { return s.ID == t.Stream }) {
			found = append(found, stream{ID: t.Stream, Slug: t.StreamSlug})
		}
	}
	return found
}

func (m model) selectedStream() (stream, bool) {
	all := m.streams()
	if m.streamIdx == 0 || m.streamIdx > len(all) {
		return stream{}, false
	}
	return all[m.streamIdx-1], true
}

func (m model) streamFilter() int {
	if s, ok := m.selectedStream(); ok {
		return s.ID
	}
	return m.opts.stream
}

func (m model) columnWidth() int {
	if len(m.columns) == 0 {
		return 0
	}
	return m.width / len(m.columns)
}

func (m model) bodyHeight() int {
	return max(m.height-tuiHeaderRows-footerRows, 1)
}

func (m model) visibleCards() int {
	return max((m.bodyHeight()-columnTitleRows)/(cardRows+cardGapRows), 1)
}

func (m model) load() tea.Cmd {
	opts := m.opts
	return func() tea.Msg {
		b, err := readBoard(opts.notesDir, opts.repo, !opts.skipPRs)
		return boardMsg{board: b, err: err}
	}
}

func tick() tea.Cmd {
	return tea.Tick(refreshEvery, func(time.Time) tea.Msg { return tickMsg{} })
}
