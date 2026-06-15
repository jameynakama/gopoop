package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jameynakama/gopoop/internal/game"
	"github.com/jameynakama/gopoop/internal/stats"
	"github.com/jameynakama/gopoop/internal/words"
)

type resultMenuItem int

const (
	resultPlayAgain resultMenuItem = iota
	resultTitle
	resultStats
)

type resultModel struct {
	record stats.GameRecord
	cursor resultMenuItem
	width  int
	height int
}

func newResultModel(r stats.GameRecord, width, height int) resultModel {
	return resultModel{record: r, width: width, height: height}
}

func (m resultModel) Init() tea.Cmd { return nil }

func (m resultModel) Update(msg tea.Msg) (resultModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > resultPlayAgain {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < resultStats {
				m.cursor++
			}
		case "enter", " ":
			return m, m.activate()
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m resultModel) activate() tea.Cmd {
	switch m.cursor {
	case resultPlayAgain:
		cfg := game.Config{
			TargetWord: m.record.Target,
			WordLen:    m.record.WordLen,
			Difficulty: words.Difficulty(m.record.Difficulty),
		}
		return func() tea.Msg { return startGameMsg{cfg} }
	case resultTitle:
		return func() tea.Msg { return switchToTitleMsg{} }
	case resultStats:
		return func() tea.Msg { return switchToStatsMsg{} }
	}
	return nil
}

func (m resultModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursor := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	green := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	yellow := lipgloss.NewStyle().Foreground(lipgloss.Color("226"))
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	diff := m.record.Turns - m.record.MinTurns
	diffStr := fmt.Sprintf("+%d", diff)
	var diffStyled string
	switch {
	case diff == 0:
		diffStyled = green.Render(diffStr + " 🎉 perfect!")
	case diff <= 3:
		diffStyled = yellow.Render(diffStr)
	default:
		diffStyled = red.Render(diffStr)
	}

	var out strings.Builder
	out.WriteString(accent.Render("You made it!") + "\n\n")
	fmt.Fprintf(&out, "  Turns taken:  %d\n", m.record.Turns)
	fmt.Fprintf(&out, "  Min possible: %d\n", m.record.MinTurns)
	fmt.Fprintf(&out, "  Extra turns:  %s\n", diffStyled)
	fmt.Fprintf(&out, "  Start → %s → %s\n\n", m.record.Start, m.record.Target)

	menuItems := []string{"Play Again", "Title", "Stats"}
	for i, label := range menuItems {
		if resultMenuItem(i) == m.cursor {
			out.WriteString(cursor.Render("❯") + " " + label + "\n")
		} else {
			out.WriteString(dim.Render("  "+label) + "\n")
		}
	}

	out.WriteString("\n" + dim.Render("↑↓ navigate  enter select  q quit"))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, out.String())
}
