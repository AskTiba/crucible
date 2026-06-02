package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yourusername/cisco-quiz/internal/db"
	"github.com/yourusername/cisco-quiz/internal/quiz"
)

type state int

const (
	stateQuestion state = iota
	stateFeedback
	stateResults
)

type Model struct {
	engine   *quiz.Engine
	session  *quiz.Session
	state    state
	question *db.Question

	selected    []int
	confirmed   bool
	correct     bool
	answerStart time.Time

	correctCount int
	totalCount   int

	width  int
	height int
}

func New(engine *quiz.Engine, session *quiz.Session) (Model, error) {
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
	}, nil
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

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter", " ":
			if m.state == stateQuestion && len(m.selected) > 0 {
				m.confirmed = true
				m.state = stateFeedback
				m.evaluate()
				return m, nil
			}
			if m.state == stateFeedback {
				m.advance()
				return m, nil
			}
			if m.state == stateResults {
				return m, tea.Quit
			}

		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			if m.state != stateQuestion || m.confirmed {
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
}

func (m *Model) advance() {
	m.session.CurrentIdx++
	m.state = stateQuestion
	m.selected = []int{}
	m.confirmed = false
	m.answerStart = time.Now()

	if m.session.CurrentIdx >= m.session.TotalCount {
		m.state = stateResults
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
	case stateQuestion:
		return m.questionView()
	case stateFeedback:
		return m.feedbackView()
	case stateResults:
		return m.resultsView()
	}
	return ""
}

func (m Model) questionView() string {
	var b strings.Builder

	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("CISCO QUIZ") + "\n")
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

func (m Model) feedbackView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("CISCO QUIZ") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	if m.correct {
		b.WriteString(resultStyle().Foreground(success).Render("✓ CORRECT") + "\n\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render("✗ INCORRECT") + "\n\n")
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
	b.WriteString(fmt.Sprintf("  Duration:  %s\n", formatDuration(m.session.StartedAt)))

	domainBreakdown := m.domainBreakdown()
	if len(domainBreakdown) > 0 {
		b.WriteString("\n  By domain:\n")
		for _, entry := range domainBreakdown {
			b.WriteString(fmt.Sprintf("    %-35s %d/%d (%d%%)\n", entry.name, entry.correct, entry.total, entry.pct))
		}
	}

	b.WriteString(keyHelpStyle().Render("\nEnter/q: exit"))

	return appStyle().Render(b.String())
}

type domainEntry struct {
	name    string
	correct int
	total   int
	pct     int
}

func (m Model) domainBreakdown() []domainEntry {
	// TODO: track per-domain results during the quiz
	// For now, return empty
	return nil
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

// cleanQuestionText strips embedded options from question text
// (e.g. "...?\nA. Ethernet\nB. HTTP\nC. IP\nD. UDP")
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

func formatDuration(startedAt string) string {
	t, err := time.Parse(time.RFC3339, startedAt)
	if err != nil {
		return "N/A"
	}
	d := time.Since(t).Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
}
