package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jameynakama/gopoop/internal/stats"
)

type statsModel struct {
	st       *stats.Stats
	viewport viewport.Model
	width    int
	height   int
}

func newStatsModel(st *stats.Stats, width, height int) statsModel {
	vp := viewport.New(contentW(width), statsViewportHeight(height))
	vp.SetContent(renderHistory(st))
	return statsModel{st: st, viewport: vp, width: width, height: height}
}

func (m statsModel) resize(width, height int) statsModel {
	m.width = width
	m.height = height
	m.viewport.Width = contentW(width)
	m.viewport.Height = statsViewportHeight(height)
	return m
}

func statsViewportHeight(totalHeight int) int {
	h := totalHeight - 10 // summary lines + padding
	if h < 3 {
		return 3
	}
	return h
}

func (m statsModel) Init() tea.Cmd { return nil }

func (m statsModel) Update(msg tea.Msg) (statsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			return m, func() tea.Msg { return switchToTitleMsg{} }
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m statsModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	var out strings.Builder
	out.WriteString(accent.Render("Stats") + "\n\n")
	fmt.Fprintf(&out, "  Games played:   %d\n", m.st.GamesPlayed)
	fmt.Fprintf(&out, "  Average turns:  %.1f\n", m.st.AverageTurns())
	fmt.Fprintf(&out, "  Average diff:   +%.1f\n", m.st.AverageDiff())
	fmt.Fprintf(&out, "  Perfect games:  %d\n", m.st.PerfectGames)

	if w := m.st.WorstGame(); w != nil {
		fmt.Fprintf(&out, "  Worst game:     %s→%s (+%d turns)\n",
			w.Start, w.Target, w.Turns-w.MinTurns)
	}
	if m.st.DailyGamesPlayed() > 0 {
		out.WriteString("\n")
		out.WriteString(accent.Render("  Daily") + "\n")
		fmt.Fprintf(&out, "  Games: %d  Streak: %d days  Best: %d days  Perfect: %d\n",
			m.st.DailyGamesPlayed(),
			m.st.DailyStreak(),
			m.st.BestDailyStreak(),
			m.st.DailyPerfectGames(),
		)
	}
	out.WriteString("\n")
	out.WriteString(m.viewport.View())
	out.WriteString("\n" + dim.Render("↑↓ scroll  esc/q: back"))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Top, out.String())
}

func renderHistory(st *stats.Stats) string {
	if len(st.History) == 0 {
		return "  No games yet."
	}
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	green := lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	var lines []string
	for i := len(st.History) - 1; i >= 0; i-- {
		r := st.History[i]
		diff := r.Turns - r.MinTurns
		diffStr := fmt.Sprintf("+%d", diff)
		var diffStyled string
		if diff == 0 {
			diffStyled = green.Render(diffStr)
		} else {
			diffStyled = red.Render(diffStr)
		}
		line := fmt.Sprintf("  %s  %s→%s  %d turns (%s)  [%s]",
			dim.Render(r.Date.Format("2006-01-02")),
			r.Start, r.Target,
			r.Turns, diffStyled,
			r.Difficulty,
		)
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
