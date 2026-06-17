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
	resultShare
)

type resultModel struct {
	record   stats.GameRecord
	path     []string
	cursor   resultMenuItem
	sharing  bool
	readOnly bool
	width    int
	height   int
}

func newResultModel(r stats.GameRecord, path []string, width, height int) resultModel {
	return resultModel{record: r, path: path, width: width, height: height}
}

func newReadOnlyResultModel(r stats.GameRecord, path []string, width, height int) resultModel {
	return resultModel{record: r, path: path, cursor: resultTitle, readOnly: true, width: width, height: height}
}

func (m resultModel) Init() tea.Cmd { return nil }

func (m resultModel) Update(msg tea.Msg) (resultModel, tea.Cmd) {
	if m.sharing {
		if msg, ok := msg.(tea.KeyMsg); ok {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			m.sharing = false
			return m, tea.EnterAltScreen
		}
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.readOnly {
				if m.cursor == resultShare {
					m.cursor = resultTitle
				}
			} else {
				if m.cursor > resultPlayAgain {
					m.cursor--
				}
			}
		case "down", "j":
			if m.readOnly {
				if m.cursor == resultTitle {
					m.cursor = resultShare
				}
			} else {
				if m.cursor < resultShare {
					m.cursor++
				}
			}
		case "enter", " ":
			if m.cursor == resultShare {
				m.sharing = true
				return m, tea.ExitAltScreen
			}
			return m, m.activate()
		case "esc":
			return m, func() tea.Msg { return switchToTitleMsg{} }
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m resultModel) activate() tea.Cmd {
	switch m.cursor {
	case resultPlayAgain:
		diff := words.Difficulty(m.record.Difficulty)
		if diff == "daily" {
			diff = words.Medium
		}
		cfg := game.Config{
			TargetWord: m.record.Target,
			WordLen:    m.record.WordLen,
			Difficulty: diff,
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
	if m.sharing {
		dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
		return m.buildShareText() + "\n" + dim.Render("any key to go back")
	}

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

	if len(m.path) > 0 {
		const fixedLines = 14
		gridLines := strings.Split(renderShareableGrid(m.path, m.record.Target), "\n")
		available := m.height - fixedLines
		var gridOut string
		switch {
		case m.height == 0 || available >= len(gridLines):
			gridOut = strings.Join(gridLines, "\n")
		case available > 1:
			skip := len(gridLines) - (available - 1)
			gridOut = dim.Render(fmt.Sprintf("  ··· %d rows above", skip)) + "\n" +
				strings.Join(gridLines[skip:], "\n")
		}
		if gridOut != "" {
			out.WriteString(gridOut + "\n\n")
		}
	}

	if m.readOnly {
		type roEntry struct {
			item  resultMenuItem
			label string
		}
		roItems := []roEntry{
			{resultTitle, "Back to Menu"},
			{resultShare, "Share"},
		}
		for _, e := range roItems {
			if e.item == m.cursor {
				out.WriteString(cursor.Render("❯") + " " + e.label + "\n")
			} else {
				out.WriteString(dim.Render("  "+e.label) + "\n")
			}
		}
	} else {
		menuItems := []string{"Play Again", "Title", "Stats", "Share"}
		for i, label := range menuItems {
			if resultMenuItem(i) == m.cursor {
				out.WriteString(cursor.Render("❯") + " " + label + "\n")
			} else {
				out.WriteString(dim.Render("  "+label) + "\n")
			}
		}
	}

	blue := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)
	k := blue.Render
	out.WriteString("\n" + renderHint(dim,
		k("↑↓"), "navigate",
		k("enter"), "select",
		k("esc"), "title",
		k("q"), "quit",
	))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, out.String())
}

func (m resultModel) buildShareText() string {
	diff := m.record.Turns - m.record.MinTurns
	var sb strings.Builder
	difficulty := string(m.record.Difficulty)
	if difficulty == "daily" {
		difficulty = "daily " + m.record.Date.Format("1/2/06")
	}
	fmt.Fprintf(&sb, "gopoop  ·  %s  ·  %s → %s  ·  %d turns (+%d)\n",
		difficulty,
		m.record.Start, m.record.Target,
		m.record.Turns, diff,
	)
	if len(m.path) > 0 {
		sb.WriteString("\n")
		for _, w := range m.path {
			for j, ch := range w {
				if j < len(m.record.Target) && byte(ch) == m.record.Target[j] {
					sb.WriteString("🟣")
				} else {
					sb.WriteString("⬛")
				}
			}
			sb.WriteString("\n")
		}
	}
	sb.WriteString("\nhttps://github.com/jameynakama/gopoop\n")
	return sb.String()
}

func renderShareableGrid(path []string, target string) string {
	hi := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	lo := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	var lines []string
	for _, w := range path {
		var sb strings.Builder
		for j, ch := range w {
			if j < len(target) && byte(ch) == target[j] {
				sb.WriteString(hi.Render("[]"))
			} else {
				sb.WriteString(lo.Render("[]"))
			}
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}
