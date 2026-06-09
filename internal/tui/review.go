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

type reviewState int

const (
	reviewStateQuestion reviewState = iota
	reviewStateFeedback
	reviewStateResults
)

// ReviewModel implements a review mode for previously missed questions.
type ReviewModel struct {
	engine   *quiz.Engine
	session  *quiz.Session
	question *db.Question

	state reviewState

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

	noQuestions bool
	srsMode     bool
}

// NewReviewModel creates a review session. When srsMode is true, it shows due
// questions using spaced-repetition scheduling instead of all past failures.
func NewReviewModel(engine *quiz.Engine, domains []string, profile string, difficulty string, srsMode bool, count int) (ReviewModel, error) {
	var questionIDs []string
	var err error

	mode := "review"
	if srsMode {
		mode = "srs"
		questionIDs, err = engine.FetchDueQuestions(profile, count, domains, difficulty)
		if err != nil {
			return ReviewModel{}, fmt.Errorf("fetch due questions: %w", err)
		}
	} else {
		questionIDs, err = engine.FetchFailedQuestions(profile, domains, difficulty)
		if err != nil {
			return ReviewModel{}, fmt.Errorf("fetch failed questions: %w", err)
		}
	}

	if len(questionIDs) == 0 {
		return ReviewModel{
			engine:      engine,
			noQuestions: true,
			srsMode:     srsMode,
			domainStats: make(map[string]*domainStat),
		}, nil
	}

	session, err := engine.StartSession(mode, "v1.1", profile, domains, len(questionIDs), difficulty)
	if err != nil {
		return ReviewModel{}, fmt.Errorf("start session: %w", err)
	}
	session.Questions = questionIDs
	session.TotalCount = len(questionIDs)

	if err := engine.InitSessionRecord(session); err != nil {
		return ReviewModel{}, fmt.Errorf("init session record: %w", err)
	}

	q, err := session.GetCurrentQuestion(engine)
	if err != nil {
		return ReviewModel{}, fmt.Errorf("load first question: %w", err)
	}

	return ReviewModel{
		engine:      engine,
		session:     session,
		question:    q,
		state:       reviewStateQuestion,
		selected:    []int{},
		totalCount:  session.TotalCount,
		answerStart: time.Now(),
		domainStats: make(map[string]*domainStat),
		srsMode:     srsMode,
	}, nil
}

func (m ReviewModel) Init() tea.Cmd {
	return nil
}

func (m ReviewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.noQuestions {
		return m.handleNoQuestions(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m ReviewModel) handleNoQuestions(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m ReviewModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case reviewStateQuestion:
		return m.handleQuestionKey(msg)
	case reviewStateFeedback:
		return m.handleFeedbackKey(msg)
	case reviewStateResults:
		return m, tea.Quit
	}
	return m, nil
}

func (m ReviewModel) handleQuestionKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "enter", " ":
		if len(m.selected) > 0 {
			m.confirmed = true
			m.state = reviewStateFeedback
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

func (m ReviewModel) handleFeedbackKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "enter", " ":
		m.advanceQuestion()
	}
	return m, nil
}

func (m *ReviewModel) evaluateAnswer() {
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
	if m.srsMode {
		if err := m.engine.UpdateSRS(m.question.ID, m.correct); err != nil {
		}
	}
	if _, err := m.engine.CheckAndLogAchievements(m.session.ProfileID); err != nil {
	}
}

func (m *ReviewModel) advanceQuestion() {
	m.session.CurrentIdx++
	m.state = reviewStateQuestion
	m.selected = []int{}
	m.confirmed = false
	m.answerStart = time.Now()

	if m.session.CurrentIdx >= m.session.TotalCount {
		m.state = reviewStateResults
		if err := m.engine.CompleteSession(m.session.ID, m.correctCount, m.totalCount, m.timeSpent); err != nil {
		}
		return
	}

	q, err := m.session.GetCurrentQuestion(m.engine)
	if err != nil {
		m.state = reviewStateResults
		return
	}
	m.question = q
}

func (m ReviewModel) View() string {
	if m.noQuestions {
		return m.noQuestionsView()
	}

	switch m.state {
	case reviewStateQuestion:
		return m.reviewQuestionView()
	case reviewStateFeedback:
		return m.reviewFeedbackView()
	case reviewStateResults:
		return m.reviewResultsView()
	}
	return ""
}

func (m ReviewModel) noQuestionsView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	title := "REVIEW MODE"
	if m.srsMode {
		title = "SCHEDULED REVIEW"
	}

	msg := "No failed questions found. Keep up the great work!"
	if m.srsMode {
		msg = "No questions due for review. Come back later!"
	}

	b.WriteString(titleStyle().Render(title) + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")
	b.WriteString(resultStyle().Foreground(success).Render("✓ ALL CLEAR") + "\n\n")
	b.WriteString(subtleStyle(msg) + "\n\n")
	b.WriteString(keyHelpStyle().Render("Press any key to exit"))

	return appStyle().Render(b.String())
}

func (m ReviewModel) reviewQuestionView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	title := "REVIEW MODE"
	if m.srsMode {
		title = "SCHEDULED REVIEW"
	}
	b.WriteString(titleStyle().Render(title) + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	b.WriteString(progressCountStyle().Render(fmt.Sprintf(" Review %d of %d  •  Retry score: %d/%d (%d%%)",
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
		label := "Previously failed"
		if m.srsMode {
			label = "Due for review"
		}
		b.WriteString(subtleStyle(fmt.Sprintf("❖ %s  •  %s", m.question.RefID, label)) + "\n")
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

func (m ReviewModel) reviewFeedbackView() string {
	var b strings.Builder
	w := m.width
	if w < 10 {
		w = 80
	}

	title := "REVIEW MODE"
	if m.srsMode {
		title = "SCHEDULED REVIEW"
	}
	b.WriteString(titleStyle().Render(title) + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	if m.correct {
		b.WriteString(resultStyle().Foreground(success).Render("✓ RETRY CORRECT") + "\n\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render("✗ STILL INCORRECT") + "\n\n")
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

func (m ReviewModel) reviewResultsView() string {
	var b strings.Builder

	title := "REVIEW COMPLETE"
	if m.srsMode {
		title = "SRS REVIEW COMPLETE"
	}

	b.WriteString(titleStyle().Render(title) + "\n")
	b.WriteString(titleBarStyle(m.width).Render(strings.Repeat("─", max(m.width-4, 40))) + "\n\n")

	pct := percent(m.correctCount, m.totalCount)
	allCorrect := m.correctCount == m.totalCount

	if allCorrect {
		b.WriteString(resultStyle().Foreground(success).Render("✓ ALL CAUGHT UP") + "\n\n")
	} else {
		b.WriteString(resultStyle().Foreground(error_).Render(fmt.Sprintf("✗ %d STILL INCORRECT", m.totalCount-m.correctCount)) + "\n\n")
	}

	b.WriteString(fmt.Sprintf("  Cards reviewed:  %d/%d (%d%%)\n", m.correctCount, m.totalCount, pct))
	b.WriteString(fmt.Sprintf("  Duration:        %s\n", formatSeconds(m.timeSpent)))

	if m.srsMode {
		b.WriteString(fmt.Sprintf("  Next review:     scheduled by SM-2 algorithm\n"))
	}

	entries := m.reviewDomainBreakdown()
	if len(entries) > 0 {
		b.WriteString("\n  By domain:\n")
		for _, entry := range entries {
			b.WriteString(fmt.Sprintf("    %-35s %d/%d (%d%%)\n", entry.name, entry.correct, entry.total, entry.pct))
		}
	}

	b.WriteString(keyHelpStyle().Render("\nEnter/q: exit"))

	return appStyle().Render(b.String())
}

func (m ReviewModel) reviewDomainBreakdown() []domainEntry {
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
