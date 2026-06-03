package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/yourusername/crucible/internal/db"
	"github.com/yourusername/crucible/internal/quiz"
)

type ProgressModel struct {
	engine         *quiz.Engine
	domainStats    []db.ProfileStats
	sessionSummary *quiz.SessionSummary
	err            error
	loaded         bool

	width  int
	height int
}

func NewProgressModel(engine *quiz.Engine, profile string) (ProgressModel, error) {
	stats, err := engine.DomainStats(profile)
	if err != nil {
		return ProgressModel{}, fmt.Errorf("fetch domain stats: %w", err)
	}

	summary, err := engine.SessionSummary(profile)
	if err != nil {
		return ProgressModel{}, fmt.Errorf("fetch session summary: %w", err)
	}

	return ProgressModel{
		engine:         engine,
		domainStats:    stats,
		sessionSummary: summary,
		loaded:         true,
	}, nil
}

func (m ProgressModel) Init() tea.Cmd {
	return nil
}

func (m ProgressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m ProgressModel) View() string {
	var b strings.Builder

	w := m.width
	if w < 10 {
		w = 80
	}

	b.WriteString(titleStyle().Render("PROGRESS DASHBOARD") + "\n")
	b.WriteString(titleBarStyle(w).Render(strings.Repeat("─", w-4)) + "\n\n")

	if !m.loaded || m.err != nil {
		b.WriteString(subtleStyle("No data yet. Complete a quiz or exam to see progress.") + "\n\n")
		b.WriteString(keyHelpStyle().Render("Press any key to exit"))
		return appStyle().Render(b.String())
	}

	s := m.sessionSummary

	// Overall section
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(highlight).Render("OVERALL") + "\n")
	b.WriteString(fmt.Sprintf("  Sessions:      %d\n", s.TotalSessions))
	b.WriteString(fmt.Sprintf("  Questions:     %d\n", s.TotalQuestions))
	b.WriteString(fmt.Sprintf("  Avg Score:     %.1f%%\n", s.AvgScore))
	b.WriteString(fmt.Sprintf("  Total Time:    %s\n\n", formatSeconds(s.TotalDuration)))

	// By domain section
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(highlight).Render("BY DOMAIN") + "\n")

	if len(m.domainStats) == 0 {
		b.WriteString(subtleStyle("  No domain stats yet.") + "\n")
	} else {
		// Find lowest accuracy domain for highlighting
		lowestPct := 101
		for _, st := range m.domainStats {
			if st.TotalAttempted > 0 {
				pct := int(float64(st.TotalCorrect) / float64(st.TotalAttempted) * 100)
				if pct < lowestPct {
					lowestPct = pct
				}
			}
		}

		for _, st := range m.domainStats {
			var pct int
			if st.TotalAttempted > 0 {
				pct = int(float64(st.TotalCorrect) / float64(st.TotalAttempted) * 100)
			}

			marker := " "
			style := lipgloss.NewStyle()
			if pct == lowestPct && st.TotalAttempted > 0 {
				marker = "←"
				style = lipgloss.NewStyle().Foreground(error_)
			}

			line := fmt.Sprintf("  %-35s %3d/%d (%3d%%) %s",
				st.Domain, st.TotalCorrect, st.TotalAttempted, pct, marker)
			b.WriteString(style.Render(line) + "\n")
		}
	}

	b.WriteString("\n")

	// Streaks section
	hasStreaks := false
	for _, st := range m.domainStats {
		if st.BestStreak > 0 {
			if !hasStreaks {
				b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(highlight).Render("STREAKS") + "\n")
				hasStreaks = true
			}
			b.WriteString(fmt.Sprintf("  %-35s Current: %d  Best: %d\n", st.Domain, st.CurrentStreak, st.BestStreak))
		}
	}
	if !hasStreaks {
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(highlight).Render("STREAKS") + "\n")
		b.WriteString(subtleStyle("  No streaks yet — keep practicing!") + "\n")
	}

	b.WriteString("\n" + keyHelpStyle().Render("Press any key to exit"))

	return appStyle().Render(b.String())
}
