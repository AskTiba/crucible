package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

type sessionStartedMsg struct {
	session  *quiz.Session
	question *db.Question
	err      error
}

type state int

const (
	stateDomainSelect state = iota
	stateQuestion
	stateFeedback
	stateResults
	stateError
)

type Model struct {
	engine   *quiz.Engine
	session  *quiz.Session
	question *db.Question

	state state

	// Domain selection
	allDomains       []string
	selectedDomains  []int
	requestedCount   int
	blueprintVer     string
	difficulty       string
	profile          string

	// Quiz state
	selected    []int
	confirmed   bool
	correct     bool
	answerStart time.Time

	correctCount int
	totalCount   int
	timeSpent    int

	domainStats map[string]*domainStat

	width  int
	height int

	errMsg string
}

type domainStat struct {
	correct int
	total   int
}

// ResumeModel creates a model from a previously saved session for resuming.
func ResumeModel(engine *quiz.Engine, session *quiz.Session, question *db.Question, timeSpent, correctCount, totalCount int) Model {
	return Model{
		engine:      engine,
		session:     session,
		question:    question,
		state:       stateQuestion,
		selected:    []int{},
		totalCount:  totalCount,
		correctCount: correctCount,
		timeSpent:   timeSpent,
		answerStart: time.Now(),
		domainStats: make(map[string]*domainStat),
	}
}

// DomainPicker creates a model that starts with the domain selection screen.
// When domains are pre-specified via --domains flag, the picker is skipped.
func DomainPicker(engine *quiz.Engine, domains []string, count int, version string, difficulty string, profile string) (Model, error) {
	if len(domains) > 0 {
		// Domains already specified via flag — start session synchronously.
		session, err := engine.StartSession("practice", version, profile, domains, count, difficulty)
		if err != nil {
			return Model{}, fmt.Errorf("start session: %w", err)
		}
		if err := engine.InitSessionRecord(session); err != nil {
			return Model{}, fmt.Errorf("init session record: %w", err)
		}
		q, err := session.GetCurrentQuestion(engine)
		if err != nil {
			return Model{}, fmt.Errorf("load first question: %w", err)
		}
		return Model{
			engine:      engine,
			session:     session,
			state:       stateQuestion,
			question:    q,
			selected:    []int{},
			totalCount:  session.TotalCount,
			answerStart: time.Now(),
			domainStats: make(map[string]*domainStat),
			profile:     profile,
		}, nil
	}

	// Fetch available domains from DB
	avail, err := engine.AvailableDomains(version)
	if err != nil {
		return Model{}, fmt.Errorf("fetch domains: %w", err)
	}
	if len(avail) == 0 {
		return Model{}, fmt.Errorf("no domains found for version %s", version)
	}

	// All selected by default
	allSelected := make([]int, len(avail))
	for i := range allSelected {
		allSelected[i] = i
	}

	return Model{
		engine:           engine,
		state:            stateDomainSelect,
		allDomains:       avail,
		selectedDomains:  allSelected,
		requestedCount:   count,
		blueprintVer:     version,
		difficulty:       difficulty,
		profile:          profile,
		domainStats:      make(map[string]*domainStat),
	}, nil
}

func startSessionCmd(engine *quiz.Engine, domains []string, count int, version string, difficulty string, profile string) tea.Cmd {
	return func() tea.Msg {
		session, err := engine.StartSession("practice", version, profile, domains, count, difficulty)
		if err != nil {
			return sessionStartedMsg{err: fmt.Errorf("start session: %w", err)}
		}

		if err := engine.InitSessionRecord(session); err != nil {
			return sessionStartedMsg{err: fmt.Errorf("init session record: %w", err)}
		}

		q, err := session.GetCurrentQuestion(engine)
		if err != nil {
			return sessionStartedMsg{err: fmt.Errorf("load first question: %w", err)}
		}

		return sessionStartedMsg{session: session, question: q}
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case sessionStartedMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			m.state = stateError
			return m, nil
		}
		m.state = stateQuestion
		m.session = msg.session
		m.question = msg.question
		m.selected = []int{}
		m.confirmed = false
		m.totalCount = msg.session.TotalCount
		m.answerStart = time.Now()
		if m.domainStats == nil {
			m.domainStats = make(map[string]*domainStat)
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case stateDomainSelect:
			return m.updateDomainSelect(msg)
		case stateQuestion:
			return m.updateQuestion(msg)
		case stateFeedback:
			return m.updateFeedback(msg)
		case stateResults:
			return m.updateResults(msg)
		case stateError:
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m *Model) saveAndQuit() tea.Cmd {
	if m.session != nil {
		data := &quiz.ResumeData{
			SessionID:    m.session.ID,
			CurrentIdx:   m.session.CurrentIdx,
			CorrectCount: m.correctCount,
			TotalCount:   m.totalCount,
			TimeSpent:    m.timeSpent,
			Mode:         m.session.Mode,
		}
		m.engine.SaveResumeState(m.session.ID, data)
	}
	return tea.Quit
}

func (m Model) updateDomainSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, m.saveAndQuit()

	case "enter", " ":
		if len(m.selectedDomains) == 0 {
			break
		}
		domains := make([]string, len(m.selectedDomains))
		for i, idx := range m.selectedDomains {
			domains[i] = m.allDomains[idx]
		}
		return m, startSessionCmd(m.engine, domains, m.requestedCount, m.blueprintVer, m.difficulty, m.profile)

	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(msg.String()[0] - '1')
		if idx >= len(m.allDomains) {
			break
		}
		if slices.Contains(m.selectedDomains, idx) {
			m.selectedDomains = remove(m.selectedDomains, idx)
		} else {
			m.selectedDomains = append(m.selectedDomains, idx)
		}
	}

	return m, nil
}

func (m Model) updateQuestion(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, m.saveAndQuit()

	case "enter", " ":
		if len(m.selected) > 0 {
			m.confirmed = true
			m.state = stateFeedback
			m.evaluate()
		}

	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		if m.confirmed {
			break
		}
		idx := int(msg.String()[0] - '1')
		if idx >= len(m.question.Choices) {
			break
		}
		if slices.Contains(m.selected, idx) {
			m.selected = remove(m.selected, idx)
		} else {
			m.selected = append(m.selected, idx)
		}
	}

	return m, nil
}

func (m Model) updateFeedback(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, m.saveAndQuit()
	case "enter", " ":
		m.advance()
	}
	return m, nil
}

func (m Model) updateResults(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "enter", " ":
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) evaluate() {
	m.correct = true
	for _, expected := range m.question.CorrectIndices {
		if !slices.Contains(m.selected, expected) {
			m.correct = false
			break
		}
	}
	if len(m.selected) != len(m.question.CorrectIndices) {
		m.correct = false
	}

	if m.correct {
		m.correctCount++
	}

	timeSpent := int(time.Since(m.answerStart).Seconds())
	m.timeSpent += timeSpent

	domain := m.question.Domain
	if _, ok := m.domainStats[domain]; !ok {
		m.domainStats[domain] = &domainStat{}
	}
	m.domainStats[domain].total++
	if m.correct {
		m.domainStats[domain].correct++
	}

	if err := m.engine.UpdateQuestionStats(m.question.ID, m.correct); err != nil {
	}
	if err := m.engine.SaveAnswer(m.session.ID, m.question.ID, m.selected, m.correct, timeSpent); err != nil {
	}
	if err := m.engine.UpsertProfileStats(m.session.ProfileID, m.question.Domain, m.correct); err != nil {
	}
	if _, err := m.engine.CheckAndLogAchievements(m.session.ProfileID); err != nil {
	}
}

func (m *Model) advance() {
	m.session.CurrentIdx++
	m.state = stateQuestion
	m.selected = []int{}
	m.confirmed = false
	m.answerStart = time.Now()

	if m.session.CurrentIdx >= m.session.TotalCount {
		m.state = stateResults
		if err := m.engine.CompleteSession(m.session.ID, m.correctCount, m.totalCount, m.timeSpent); err != nil {
		}
		m.engine.ClearResumeState(m.session.ID)
		return
	}

	q, err := m.session.GetCurrentQuestion(m.engine)
	if err != nil {
		m.state = stateResults
		return
	}
	m.question = q
}

func (m Model) isMultiple() bool {
	return len(m.question.CorrectIndices) > 1
}

func (m Model) View() string {
	switch m.state {
	case stateDomainSelect:
		return m.domainSelectView()
	case stateQuestion:
		return m.questionView()
	case stateFeedback:
		return m.feedbackView()
	case stateResults:
		return m.resultsView()
	case stateError:
		return m.errorView()
	}
	return ""
}

// ── Domain selection view ──────────────────────────────────────

func (m Model) domainSelectView() string {
	var b strings.Builder

	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("SELECT DOMAINS") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	b.WriteString(subtleStyle("Choose which domains to practice (press 1-9 to toggle):") + "\n\n")

	for i, domain := range m.allDomains {
		sel := slices.Contains(m.selectedDomains, i)
		if sel {
			b.WriteString(optionSelectedStyle(w).Render(fmt.Sprintf("▸ %s", domain)) + "\n")
		} else {
			b.WriteString(optionStyle(w).Render(fmt.Sprintf("  %s", domain)) + "\n")
		}
	}

	b.WriteString("\n")
	if len(m.selectedDomains) > 0 {
		b.WriteString(subtleStyle(fmt.Sprintf("Selected: %d/%d domains", len(m.selectedDomains), len(m.allDomains))) + "\n\n")
	}
	b.WriteString(keyHelpStyle().Render("1-9: toggle  •  Enter: start  •  q: quit"))

	return appStyle().Render(b.String())
}

// ── Question view ──────────────────────────────────────────────

func (m Model) questionView() string {
	var b strings.Builder

	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("PRACTICE MODE") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	b.WriteString(progressCountStyle().Render(fmt.Sprintf(" Question %d of %d  •  Score: %d/%d (%d%%)",
		m.session.CurrentIdx+1, m.session.TotalCount,
		m.correctCount, m.session.CurrentIdx,
		percent(m.correctCount, m.session.CurrentIdx))) + "\n\n")

	barWidth := w - 6
	if barWidth < 10 {
		barWidth = 10
	}
	if barWidth > 60 {
		barWidth = 60
	}
	b.WriteString(renderProgressBar(m.session.CurrentIdx, m.session.TotalCount, barWidth) + "\n\n")

	if m.question.RefID != "" {
		b.WriteString(subtleStyle(fmt.Sprintf("❖ %s", m.question.RefID)) + "\n")
	}
	b.WriteString(questionTextStyle(w).Render(cleanQuestionText(m.question.QuestionText)) + "\n\n")

	b.WriteString(subtleStyle("Press 1-9 to select, Enter to confirm:") + "\n\n")

	for i, choice := range m.question.Choices {
		sel := slices.Contains(m.selected, i)
		var line string
		if sel {
			line = optionSelectedStyle(w).Render(fmt.Sprintf("▸ %s) %s", choice.ID, choice.Text))
		} else {
			line = optionStyle(w).Render(fmt.Sprintf("  %s) %s", choice.ID, choice.Text))
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")
	if len(m.selected) > 0 {
		b.WriteString(subtleStyle(fmt.Sprintf("Selected: %s", formatSelected(m.selected))) + "\n\n")
	}
	b.WriteString(keyHelpStyle().Render("1-9: toggle  •  Enter: confirm  •  q: quit"))

	return appStyle().Render(b.String())
}

// ── Feedback view ──────────────────────────────────────────────

func (m Model) feedbackView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("PRACTICE MODE") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	if m.correct {
		b.WriteString(resultStyle().Foreground(success).Render("✓ CORRECT") + "\n\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render("✗ INCORRECT") + "\n\n")
	}

	if m.question.RefID != "" {
		b.WriteString(subtleStyle(fmt.Sprintf("❖ %s", m.question.RefID)) + "\n")
	}
	b.WriteString(questionTextStyle(w).Render(cleanQuestionText(m.question.QuestionText)) + "\n\n")

	for i, choice := range m.question.Choices {
		var line string
		isCorrect := slices.Contains(m.question.CorrectIndices, i)
		wasSelected := slices.Contains(m.selected, i)

		if isCorrect && wasSelected {
			line = optionCorrectStyle().Render(fmt.Sprintf("✓ %s) %s", choice.ID, choice.Text))
		} else if isCorrect {
			line = optionCorrectStyle().Render(fmt.Sprintf("✓ %s) %s", choice.ID, choice.Text))
		} else if wasSelected {
			line = optionIncorrectStyle().Render(fmt.Sprintf("✗ %s) %s", choice.ID, choice.Text))
		} else {
			line = optionStyle(w).Render(fmt.Sprintf("  %s) %s", choice.ID, choice.Text))
		}
		b.WriteString(line + "\n")
	}

	if m.question.Explanation != "" {
		b.WriteString("\n" + explanationStyle(w).Render(m.question.Explanation) + "\n")
	}
	b.WriteString("\n" + keyHelpStyle().Render("Enter/Space: continue  •  q: quit"))

	return appStyle().Render(b.String())
}

// ── Results view ───────────────────────────────────────────────

func (m Model) resultsView() string {
	var b strings.Builder

	b.WriteString(titleStyle().Render("QUIZ COMPLETE") + "\n")
	b.WriteString(titleBarStyle(m.width).Render(strings.Repeat("─", max(m.width-4, 40))) + "\n\n")

	pct := percent(m.correctCount, m.totalCount)
	passed := pct >= 83

	if passed {
		b.WriteString(resultStyle().Foreground(success).Render(fmt.Sprintf("✓ PASSED — %d%%", pct)) + "\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render(fmt.Sprintf("✗ FAILED — %d%%", pct)) + "\n")
	}

	b.WriteString(fmt.Sprintf("\n  Score:     %d/%d (%d%%)\n", m.correctCount, m.totalCount, pct))
	b.WriteString(fmt.Sprintf("  Passing:  82.5%%\n"))
	b.WriteString(fmt.Sprintf("  Duration:  %s\n", formatSeconds(m.timeSpent)))

	entries := m.domainBreakdown()
	if len(entries) > 0 {
		b.WriteString("\n  By domain:\n")
		for _, entry := range entries {
			b.WriteString(fmt.Sprintf("    %-35s %d/%d (%d%%)\n", entry.name, entry.correct, entry.total, entry.pct))
		}
	}

	b.WriteString(keyHelpStyle().Render("\nEnter/q: exit"))

	return appStyle().Render(b.String())
}

// ── Error view ─────────────────────────────────────────────────

func (m Model) errorView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Foreground(error_).Render("ERROR") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")
	b.WriteString(resultStyle().Foreground(error_).Render("✗ " + m.errMsg) + "\n\n")
	b.WriteString(keyHelpStyle().Render("Press any key to exit"))

	return appStyle().Render(b.String())
}

// ── Helpers ────────────────────────────────────────────────────

type domainEntry struct {
	name    string
	correct int
	total   int
	pct     int
}

func (m Model) domainBreakdown() []domainEntry {
	var entries []domainEntry
	for name, stat := range m.domainStats {
		entries = append(entries, domainEntry{
			name:    name,
			correct: stat.correct,
			total:   stat.total,
			pct:     percent(stat.correct, stat.total),
		})
	}
	return entries
}

func percent(correct, total int) int {
	if total == 0 {
		return 0
	}
	return int(float64(correct) / float64(total) * 100)
}

func renderProgressBar(current, total, width int) string {
	if total == 0 {
		return ""
	}
	n := int(float64(current) / float64(total) * float64(width))
	if n > width {
		n = width
	}
	var b strings.Builder
	b.WriteString(progressBarFilled().Render(strings.Repeat("█", n)))
	b.WriteString(progressBarEmpty().Render(strings.Repeat("░", width-n)))
	return b.String()
}

func formatSelected(indices []int) string {
	labels := make([]string, len(indices))
	for i, idx := range indices {
		labels[i] = string(rune('A' + idx))
	}
	return strings.Join(labels, ", ")
}

func remove(s []int, v int) []int {
	for i, x := range s {
		if x == v {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

func cleanQuestionText(text string) string {
	idx := -1
	for i := 0; i < len(text)-2; i++ {
		c := text[i]
		if c == '\n' && i+3 < len(text) {
			next := text[i+1]
			if next >= 'A' && next <= 'Z' && text[i+2] == '.' && (i+3 >= len(text) || text[i+3] == ' ') {
				idx = i
				break
			}
			if next >= 'A' && next <= 'Z' && text[i+2] == ')' && (i+3 >= len(text) || text[i+3] == ' ') {
				idx = i
				break
			}
		}
	}
	if idx >= 0 {
		return text[:idx]
	}
	return text
}

func formatSeconds(secs int) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	return fmt.Sprintf("%dm %ds", secs/60, secs%60)
}
