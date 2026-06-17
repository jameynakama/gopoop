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
	menuDaily
	menuStats
	menuHowToPlay
	menuQuit
)

var difficultyOrder = []words.Difficulty{words.Easy, words.Medium, words.Hard}

type titleModel struct {
	cursor          menuItem
	difficulty      words.Difficulty
	wordLenIdx      int // index into game.SupportedWordLengths
	dailyWordLenIdx int
	dailyStatus     map[int]bool
	targetInput     textinput.Model
	editTarget      bool   // whether target input is focused
	targetErr       string // validation or graph error shown below Play
	version         string
	width           int
	height          int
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
			} else if m.cursor == menuDaily {
				if m.dailyWordLenIdx > 0 {
					m.dailyWordLenIdx--
				}
			}
		case "right", "l":
			if m.cursor == menuPlay {
				m.difficulty = nextDifficulty(m.difficulty)
			} else if m.cursor == menuDaily {
				if m.dailyWordLenIdx < len(game.SupportedWordLengths)-1 {
					m.dailyWordLenIdx++
				}
			}
		case "[":
			if m.cursor == menuPlay && m.wordLenIdx > 0 {
				m.wordLenIdx--
				m.targetInput.SetValue("")
				m.targetErr = ""
			}
		case "]":
			if m.cursor == menuPlay && m.wordLenIdx < len(game.SupportedWordLengths)-1 {
				m.wordLenIdx++
				m.targetInput.SetValue("")
				m.targetErr = ""
			}
		case "t":
			if m.cursor == menuPlay {
				m.editTarget = true
				m.targetErr = ""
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
			value := strings.ToLower(strings.TrimSpace(m.targetInput.Value()))
			if value == "" {
				m.editTarget = false
				m.targetErr = ""
				m.targetInput.Blur()
				return m, nil
			}
			if len(value) != m.wordLen() {
				m.targetErr = fmt.Sprintf("must be %d letters", m.wordLen())
				return m, nil
			}
			wordSet, err := words.Load(m.wordLen())
			if err != nil {
				m.targetErr = "word list unavailable"
				return m, nil
			}
			if _, ok := wordSet[value]; !ok {
				m.targetErr = fmt.Sprintf("%q is not a known word", value)
				return m, nil
			}
			m.targetInput.SetValue(value)
			m.editTarget = false
			m.targetErr = ""
			m.targetInput.Blur()
			return m, nil
		case "esc":
			m.editTarget = false
			m.targetErr = ""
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
	case menuHowToPlay:
		return func() tea.Msg { return switchToHowToPlayMsg{} }
	case menuDaily:
		wl := game.SupportedWordLengths[m.dailyWordLenIdx]
		if m.dailyStatus[wl] {
			return func() tea.Msg { return viewDailyReplayMsg{wordLen: wl} }
		}
		return func() tea.Msg { return startDailyMsg{wordLen: wl} }
	case menuQuit:
		return tea.Quit
	}
	return nil
}

func (m titleModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	blue := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	type entry struct {
		label  string
		suffix string
	}
	entries := []entry{
		{"Play", "  " + m.renderPlayOptions(accent, dim)},
		{"Daily Challenge", "  " + m.renderDailyOptions(accent, dim)},
		{"Stats", ""},
		{"How to Play", ""},
		{"Quit", ""},
	}

	var sb strings.Builder
	sb.WriteString(accent.Render(logo))
	if m.version != "" {
		sb.WriteString("\n" + dim.Render(m.version))
	}
	sb.WriteString("\n\n")

	for i, e := range entries {
		if menuItem(i) == m.cursor {
			sb.WriteString(blue.Render("❯ "+e.label) + e.suffix + "\n")
		} else {
			sb.WriteString(dim.Render("  "+e.label) + e.suffix + "\n")
		}
		if menuItem(i) == menuPlay && m.targetErr != "" {
			sb.WriteString(errStyle.Render("  ✗ "+m.targetErr) + "\n")
		}
	}

	k := blue.Render
	sb.WriteString("\n" + renderHint(dim,
		k("↑↓"), "navigate",
		k("←→"), "difficulty",
		k("[")+dim.Render("/")+k("]"), "word length",
		k("t"), "set target",
		k("enter"), "play",
		k("q"), "quit",
	))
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

// renderPlayOptions returns the options suffix for the Play row (everything after "Play").
func (m titleModel) renderPlayOptions(accent, dim lipgloss.Style) string {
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
		return accent.Render(diffStr) + "  " + accent.Render(lenStr) + "  " + targetStr
	}
	return dim.Render(diffStr) + "  " + dim.Render(lenStr) + "  " + targetStr
}

func (m titleModel) renderDailyOptions(accent, dim lipgloss.Style) string {
	wl := game.SupportedWordLengths[m.dailyWordLenIdx]
	lenStr := fmt.Sprintf("← [%d] →", wl)
	var status string
	if m.dailyStatus[wl] {
		status = " ✓"
	}
	if m.cursor == menuDaily {
		return accent.Render(lenStr) + status
	}
	return dim.Render(lenStr) + status
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// renderHint renders alternating key/description pairs. Keys are passed pre-styled.
func renderHint(descStyle lipgloss.Style, pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, pairs[i]+descStyle.Render(" "+pairs[i+1]))
	}
	return strings.Join(parts, descStyle.Render("  "))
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
