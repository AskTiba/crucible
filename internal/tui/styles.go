package tui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	subtle    = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"}
	highlight = lipgloss.AdaptiveColor{Light: "#7C3AED", Dark: "#A78BFA"}
	success   = lipgloss.AdaptiveColor{Light: "#059669", Dark: "#34D399"}
	error_    = lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"}
	white     = lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#F3F4F6"}
	filled    = lipgloss.AdaptiveColor{Light: "#D97706", Dark: "#FBBF24"}
	empty     = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#4B5563"}
)

func titleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(highlight).
		Bold(true).
		MarginBottom(1)
}

func titleBarStyle(w int) lipgloss.Style {
	if w < 10 {
		w = 80
	}
	return lipgloss.NewStyle().
		Foreground(subtle).
		Width(w - 4)
}

func appStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Margin(1, 2)
}

func questionTextStyle(w int) lipgloss.Style {
	if w < 10 {
		w = 80
	}
	return lipgloss.NewStyle().
		Foreground(white).
		Bold(true).
		Width(w - 6)
}

func optionStyle(w int) lipgloss.Style {
	if w < 10 {
		w = 80
	}
	return lipgloss.NewStyle().
		Foreground(white).
		Width(w - 6)
}

func optionSelectedStyle(w int) lipgloss.Style {
	if w < 10 {
		w = 80
	}
	return lipgloss.NewStyle().
		Foreground(highlight).
		Bold(true).
		Width(w - 6)
}

func optionCorrectStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(success).
		Bold(true)
}

func optionIncorrectStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(error_).
		Bold(true)
}

func explanationStyle(w int) lipgloss.Style {
	if w < 10 {
		w = 80
	}
	return lipgloss.NewStyle().
		Foreground(subtle).
		Italic(true).
		Width(w - 6)
}

func progressBarFilled() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(filled)
}

func progressBarEmpty() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(empty)
}

func progressCountStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(white)
}

func keyHelpStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(subtle)
}

func resultStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true)
}

func subtleStyle(text string) string {
	return lipgloss.NewStyle().Foreground(subtle).Render(text)
}

func selectInfoStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(subtle)
}
