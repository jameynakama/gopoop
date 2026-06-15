package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jameynakama/gopoop/internal/game"
	"github.com/jameynakama/gopoop/internal/stats"
)

type gameModel struct {
	state    *game.State
	input    textinput.Model
	viewport viewport.Model
	errMsg   string
	width    int
	height   int
}

func newGameModel(state *game.State, width, height int) gameModel {
	cw := contentW(width)
	ti := textinput.New()
	ti.Placeholder = fmt.Sprintf("enter a %d-letter word", state.Config.WordLen)
	ti.CharLimit = state.Config.WordLen
	ti.Width = cw - 2
	ti.Focus()

	vp := viewport.New(cw, viewportHeight(height))
	vp.SetContent(renderChain(state))
	vp.GotoBottom()

	return gameModel{
		state:    state,
		input:    ti,
		viewport: vp,
		width:    width,
		height:   height,
	}
}

func (m gameModel) resize(width, height int) gameModel {
	cw := contentW(width)
	m.width = width
	m.height = height
	m.input.Width = cw - 2
	m.viewport.Width = cw
	m.viewport.Height = viewportHeight(height)
	return m
}

func viewportHeight(totalHeight int) int {
	h := totalHeight - 5 // status bar + input + padding
	if h < 3 {
		return 3
	}
	return h
}

func (m gameModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m gameModel) Update(msg tea.Msg) (gameModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m, func() tea.Msg { return switchToTitleMsg{} }
		case "enter":
			return m.handleSubmit()
		default:
			if m.errMsg != "" {
				m.errMsg = ""
			}
		}
	}

	var cmds []tea.Cmd
	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, vpCmd)

	var tiCmd tea.Cmd
	m.input, tiCmd = m.input.Update(msg)
	cmds = append(cmds, tiCmd)

	return m, tea.Batch(cmds...)
}

func (m gameModel) handleSubmit() (gameModel, tea.Cmd) {
	word := strings.TrimSpace(m.input.Value())
	if word == "" {
		return m, nil
	}

	if err := m.state.Submit(word); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}

	m.input.Reset()
	m.errMsg = ""
	m.viewport.SetContent(renderChain(m.state))
	m.viewport.GotoBottom()

	if m.state.Done {
		record := stats.GameRecord{
			Date:       time.Now().UTC(),
			Start:      m.state.Path[0],
			Target:     m.state.Config.TargetWord,
			WordLen:    m.state.Config.WordLen,
			Difficulty: stats.Difficulty(m.state.Config.Difficulty),
			Turns:      m.state.Turns(),
			MinTurns:   m.state.MinTurns,
		}
		return m, func() tea.Msg { return switchToResultMsg{record} }
	}
	return m, nil
}

func (m gameModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	status := fmt.Sprintf("Turn %d  (min: %d)  target: %s",
		m.state.Turns(), m.state.MinTurns, m.state.Config.TargetWord)

	var lines []string
	lines = append(lines, accent.Render("[ "+m.state.Config.TargetWord+" ]"))
	lines = append(lines, dim.Render(status))
	lines = append(lines, m.viewport.View())

	if m.errMsg != "" {
		lines = append(lines, errStyle.Render("✗ "+m.errMsg))
	} else {
		lines = append(lines, "")
	}
	lines = append(lines, m.input.View())
	lines = append(lines, dim.Render("esc: title  ctrl+c: quit"))

	return place(m.width, m.height, lipgloss.Center, lipgloss.Top, strings.Join(lines, "\n"))
}

func renderChain(state *game.State) string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	normal := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	var lines []string
	for i, w := range state.Path {
		if i == len(state.Path)-1 {
			lines = append(lines, accent.Render("▶ "+w))
		} else {
			lines = append(lines, normal.Render("  "+w))
		}
	}
	return strings.Join(lines, "\n")
}
