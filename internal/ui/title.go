package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jameynakama/gopoop/internal/game"
	"github.com/jameynakama/gopoop/internal/words"
)

const logo = `
 ██████╗  ██████╗     ██████╗  ██████╗  ██████╗ ██████╗
██╔════╝ ██╔═══██╗   ██╔══██╗██╔═══██╗██╔═══██╗██╔══██╗
██║  ███╗██║   ██║   ██████╔╝██║   ██║██║   ██║██████╔╝
██║   ██║██║   ██║   ██╔═══╝ ██║   ██║██║   ██║██╔═══╝
╚██████╔╝╚██████╔╝   ██║     ╚██████╔╝╚██████╔╝██║
 ╚═════╝  ╚═════╝    ╚═╝      ╚═════╝  ╚═════╝ ╚═╝`

type menuItem int

const (
	menuPlay menuItem = iota
	menuStats
	menuQuit
)

var difficultyOrder = []words.Difficulty{words.Easy, words.Medium, words.Hard}

type titleModel struct {
	cursor     menuItem
	difficulty words.Difficulty
	width      int
	height     int
}

func newTitleModel() titleModel {
	return titleModel{
		cursor:     menuPlay,
		difficulty: words.Medium,
	}
}

func (m titleModel) Init() tea.Cmd { return nil }

func (m titleModel) Update(msg tea.Msg) (titleModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > menuPlay {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < menuQuit {
				m.cursor++
			}
		case "left", "h":
			if m.cursor == menuPlay {
				m.difficulty = prevDifficulty(m.difficulty)
			}
		case "right", "l":
			if m.cursor == menuPlay {
				m.difficulty = nextDifficulty(m.difficulty)
			}
		case "enter", " ":
			return m, m.activate()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m titleModel) activate() tea.Cmd {
	switch m.cursor {
	case menuPlay:
		cfg := game.Config{
			TargetWord: game.DefaultConfig().TargetWord,
			WordLen:    game.DefaultConfig().WordLen,
			Difficulty: m.difficulty,
		}
		return func() tea.Msg { return startGameMsg{cfg} }
	case menuStats:
		return func() tea.Msg { return switchToStatsMsg{} }
	case menuQuit:
		return tea.Quit
	}
	return nil
}

func (m titleModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursor := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)

	var sb strings.Builder
	sb.WriteString(accent.Render(logo))
	sb.WriteString("\n\n")

	items := []string{
		m.renderPlay(accent, dim),
		"Stats",
		"Quit",
	}

	for i, label := range items {
		if menuItem(i) == m.cursor {
			sb.WriteString(cursor.Render("❯") + " " + label + "\n")
		} else {
			sb.WriteString(dim.Render("  "+label) + "\n")
		}
	}

	sb.WriteString("\n" + dim.Render("↑↓ navigate  ←→ difficulty  enter select  q quit"))
	return sb.String()
}

func (m titleModel) renderPlay(accent, dim lipgloss.Style) string {
	label := "Play"
	diffStr := fmt.Sprintf("← [%s] →", capitalise(string(m.difficulty)))
	if m.cursor == menuPlay {
		return label + "  " + accent.Render(diffStr)
	}
	return label + "  " + dim.Render(diffStr)
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func nextDifficulty(d words.Difficulty) words.Difficulty {
	for i, v := range difficultyOrder {
		if v == d && i < len(difficultyOrder)-1 {
			return difficultyOrder[i+1]
		}
	}
	return d
}

func prevDifficulty(d words.Difficulty) words.Difficulty {
	for i, v := range difficultyOrder {
		if v == d && i > 0 {
			return difficultyOrder[i-1]
		}
	}
	return d
}
