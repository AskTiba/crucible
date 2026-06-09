package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/quiz"
)

type examState int

const (
	examStateQuestion examState = iota
	examStateFeedback
	examStateResults
)

type tickMsg time.Time

// ExamModel implements a timed exam mode with countdown timer.
type ExamModel struct {
	engine   *quiz.Engine
	session  *quiz.Session
	question *db.Question

	state examState

	totalTime time.Duration
	remaining time.Duration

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
}

// NewExamModel creates a new exam session. If domains is empty, all available domains are used.
func NewExamModel(engine *quiz.Engine, domains []string, count int, version string, minutes int, difficulty string) (ExamModel, error) {
	if len(domains) == 0 {
		var err error
		domains, err = engine.AvailableDomains(version)
		if err != nil {
			return ExamModel{}, fmt.Errorf("fetch domains: %w", err)
		}
	}

	session, err := engine.StartSession("exam", version, "default", domains, count, difficulty)
	if err != nil {
		return ExamModel{}, fmt.Errorf("start session: %w", err)
	}
	if err := engine.InitSessionRecord(session); err != nil {
		return ExamModel{}, fmt.Errorf("init session record: %w", err)
	}
	q, err := session.GetCurrentQuestion(engine)
	if err != nil {
		return ExamModel{}, fmt.Errorf("load first question: %w", err)
	}

	totalDuration := time.Duration(minutes) * time.Minute

	return ExamModel{
		engine:      engine,
		session:     session,
		question:    q,
		state:       examStateQuestion,
		totalTime:   totalDuration,
		remaining:   totalDuration,
		selected:    []int{},
		totalCount:  session.TotalCount,
		answerStart: time.Now(),
		domainStats: make(map[string]*domainStat),
	}, nil
}

func (m ExamModel) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m ExamModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		return m.handleTick()

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m ExamModel) handleTick() (tea.Model, tea.Cmd) {
	if m.remaining <= 0 || m.state == examStateResults {
		return m, nil
	}

	m.remaining -= time.Second

	if m.remaining <= 0 {
		m.remaining = 0
		m.finish()
		return m, nil
	}

	return m, tickCmd()
}

func (m ExamModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case examStateQuestion:
		return m.handleQuestionKey(msg)
	case examStateFeedback:
		return m.handleFeedbackKey(msg)
	case examStateResults:
		return m, tea.Quit
	}
	return m, nil
}

func (m ExamModel) saveAndQuit() tea.Cmd {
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

func (m ExamModel) handleQuestionKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, m.saveAndQuit()

	case "enter", " ":
		if len(m.selected) > 0 {
			m.confirmed = true
			m.state = examStateFeedback
			m.evaluateAnswer()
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

func (m ExamModel) handleFeedbackKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, m.saveAndQuit()
	case "enter", " ":
		m.advanceQuestion()
	}
	return m, nil
}

func (m *ExamModel) evaluateAnswer() {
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

func (m *ExamModel) advanceQuestion() {
	m.session.CurrentIdx++
	m.state = examStateQuestion
	m.selected = []int{}
	m.confirmed = false
	m.answerStart = time.Now()

	if m.session.CurrentIdx >= m.session.TotalCount {
		m.finish()
		return
	}

	q, err := m.session.GetCurrentQuestion(m.engine)
	if err != nil {
		m.finish()
		return
	}
	m.question = q
}

func (m *ExamModel) finish() {
	m.state = examStateResults
	if err := m.engine.CompleteSession(m.session.ID, m.correctCount, m.totalCount, m.timeSpent); err != nil {
	}
	m.engine.ClearResumeState(m.session.ID)
}

func (m ExamModel) View() string {
	switch m.state {
	case examStateQuestion:
		return m.examQuestionView()
	case examStateFeedback:
		return m.examFeedbackView()
	case examStateResults:
		return m.examResultsView()
	}
	return ""
}

// ── Timer ──────────────────────────────────────────────────────

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// ── Question view ──────────────────────────────────────────────

func (m ExamModel) examQuestionView() string {
	var b strings.Builder

	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("EXAM MODE") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	timerStr := formatDuration(m.remaining)
	ts := lipgloss.NewStyle().Bold(true)
	if m.remaining < 5*time.Minute {
		ts = ts.Foreground(error_)
	} else {
		ts = ts.Foreground(white)
	}
	b.WriteString(ts.Render(fmt.Sprintf(" ⏱  %s remaining", timerStr)) + "\n\n")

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

func (m ExamModel) examFeedbackView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("EXAM MODE") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	timerStr := formatDuration(m.remaining)
	b.WriteString(lipgloss.NewStyle().Foreground(subtle).Render(fmt.Sprintf(" ⏱  %s remaining", timerStr)) + "\n\n")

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

		if isCorrect {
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

func (m ExamModel) examResultsView() string {
	var b strings.Builder

	b.WriteString(titleStyle().Render("EXAM COMPLETE") + "\n")
	b.WriteString(titleBarStyle(m.width).Render(strings.Repeat("─", max(m.width-4, 40))) + "\n\n")

	timeUp := m.remaining <= 0
	if timeUp {
		b.WriteString(resultStyle().Foreground(error_).Render("⚠ TIME'S UP") + "\n\n")
	} else {
		b.WriteString(resultStyle().Foreground(success).Render("✓ EXAM COMPLETE") + "\n\n")
	}

	pct := percent(m.correctCount, m.totalCount)
	passed := pct >= 83

	if passed {
		b.WriteString(resultStyle().Foreground(success).Render(fmt.Sprintf("✓ PASSED — %d%%", pct)) + "\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render(fmt.Sprintf("✗ FAILED — %d%%", pct)) + "\n")
	}

	b.WriteString(fmt.Sprintf("\n  Score:     %d/%d (%d%%)\n", m.correctCount, m.totalCount, pct))
	b.WriteString(fmt.Sprintf("  Passing:  82.5%%\n"))
	b.WriteString(fmt.Sprintf("  Duration:  %s / %s\n", formatSeconds(m.timeSpent), formatDuration(m.totalTime)))

	entries := m.examDomainBreakdown()
	if len(entries) > 0 {
		b.WriteString("\n  By domain:\n")
		for _, entry := range entries {
			b.WriteString(fmt.Sprintf("    %-35s %d/%d (%d%%)\n", entry.name, entry.correct, entry.total, entry.pct))
		}
	}

	b.WriteString(keyHelpStyle().Render("\nEnter/q: exit"))

	return appStyle().Render(b.String())
}

func (m ExamModel) examDomainBreakdown() []domainEntry {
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
