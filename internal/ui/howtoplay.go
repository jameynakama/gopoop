package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type howToPlayModel struct {
	width  int
	height int
}

func newHowToPlayModel(width, height int) howToPlayModel {
	return howToPlayModel{width: width, height: height}
}

func (m howToPlayModel) Init() tea.Cmd { return nil }

func (m howToPlayModel) Update(msg tea.Msg) (howToPlayModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "enter":
			return m, func() tea.Msg { return switchToTitleMsg{} }
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m howToPlayModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	blue := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)

	k := blue.Render
	var sb strings.Builder
	sb.WriteString(accent.Render(logo) + "\n\n")
	sb.WriteString(accent.Render("How to Play") + "\n\n")
	sb.WriteString("Change one letter at a time to reach the target word.\n")
	sb.WriteString("Every intermediate word must be a real word.\n")
	sb.WriteString("There's no move limit -- the fun is in the journey.\n\n")
	sb.WriteString(dim.Render("Example (target: poop):") + "\n\n")
	sb.WriteString("  " + blue.Render("book → boom → doom → door → poor → poop") + "\n\n")
	sb.WriteString(renderHint(dim,
		k("enter")+dim.Render("/")+k("q")+dim.Render("/")+k("esc"), "back to menu",
	))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, sb.String())
}
