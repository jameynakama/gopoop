package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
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
	cursor      menuItem
	difficulty  words.Difficulty
	wordLenIdx  int // index into game.SupportedWordLengths
	targetInput textinput.Model
	editTarget  bool // whether target input is focused
	width       int
	height      int
}

func newTitleModel() titleModel {
	ti := textinput.New()
	ti.CharLimit = 10
	ti.Prompt = ""
	return titleModel{
		cursor:      menuPlay,
		difficulty:  words.Medium,
		wordLenIdx:  0,
		targetInput: ti,
	}
}

func (m titleModel) wordLen() int {
	return game.SupportedWordLengths[m.wordLenIdx]
}

func (m titleModel) targetWord() string {
	if v := strings.TrimSpace(m.targetInput.Value()); v != "" {
		return v
	}
	return game.DefaultTargets[m.wordLen()]
}

func (m titleModel) Init() tea.Cmd { return nil }

func (m titleModel) Update(msg tea.Msg) (titleModel, tea.Cmd) {
	if m.editTarget {
		return m.updateTargetInput(msg)
	}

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
		case "[":
			if m.cursor == menuPlay && m.wordLenIdx > 0 {
				m.wordLenIdx--
				m.targetInput.SetValue("") // reset custom target on length change
			}
		case "]":
			if m.cursor == menuPlay && m.wordLenIdx < len(game.SupportedWordLengths)-1 {
				m.wordLenIdx++
				m.targetInput.SetValue("")
			}
		case "t":
			if m.cursor == menuPlay {
				m.editTarget = true
				m.targetInput.SetValue("")
				m.targetInput.Placeholder = game.DefaultTargets[m.wordLen()]
				return m, m.targetInput.Focus()
			}
		case "enter", " ":
			return m, m.activate()
		case "esc", "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m titleModel) updateTargetInput(msg tea.Msg) (titleModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.editTarget = false
			m.targetInput.Blur()
			return m, nil
		case "esc":
			m.editTarget = false
			m.targetInput.SetValue("")
			m.targetInput.Blur()
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.targetInput, cmd = m.targetInput.Update(msg)
	return m, cmd
}

func (m titleModel) activate() tea.Cmd {
	switch m.cursor {
	case menuPlay:
		target := m.targetWord()
		cfg := game.Config{
			TargetWord: target,
			WordLen:    len(target),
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
	cur := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)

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
			sb.WriteString(cur.Render("❯") + " " + label + "\n")
		} else {
			sb.WriteString(dim.Render("  "+label) + "\n")
		}
	}

	hint := "↑↓ navigate  ←→ difficulty  [/] word length  t set target  enter play  q quit"
	sb.WriteString("\n" + dim.Render(hint))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, sb.String())
}

// ViewLoading renders the title screen with a spinner instead of the menu.
func (m titleModel) ViewLoading(spinnerView string) string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	var sb strings.Builder
	sb.WriteString(accent.Render(logo))
	sb.WriteString("\n\n")
	sb.WriteString(spinnerView + " " + dim.Render("Shuffling the deck..."))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, sb.String())
}

func (m titleModel) renderPlay(accent, dim lipgloss.Style) string {
	wl := game.SupportedWordLengths[m.wordLenIdx]
	diffStr := fmt.Sprintf("← [%s] →", capitalise(string(m.difficulty)))
	lenStr := fmt.Sprintf("[ [%d] ]", wl)

	target := m.targetWord()
	var targetStr string
	if m.editTarget {
		targetStr = "target: " + m.targetInput.View()
	} else if v := strings.TrimSpace(m.targetInput.Value()); v != "" {
		targetStr = accent.Render("target: " + v)
	} else {
		targetStr = dim.Render("target: " + target)
	}

	if m.cursor == menuPlay {
		return "Play  " + accent.Render(diffStr) + "  " + accent.Render(lenStr) + "  " + targetStr
	}
	return "Play  " + dim.Render(diffStr) + "  " + dim.Render(lenStr) + "  " + targetStr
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
