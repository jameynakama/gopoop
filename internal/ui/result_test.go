package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/stats"
	"github.com/jameynakama/gopoop/internal/words"
)

func newTestRecord() stats.GameRecord {
	return stats.GameRecord{
		Date:       time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		Start:      "bark",
		Target:     "poop",
		WordLen:    4,
		Difficulty: "medium",
		Turns:      8,
		MinTurns:   5,
	}
}

func pressResultKey(m resultModel, key tea.KeyType) (resultModel, tea.Cmd) {
	m2, cmd := m.Update(tea.KeyMsg{Type: key})
	return m2, cmd
}

func TestResultModel_CursorNavigation(t *testing.T) {
	m := newResultModel(newTestRecord(), nil, 80, 24)
	assert.Equal(t, resultPlayAgain, m.cursor)

	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultTitle, m.cursor)

	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultStats, m.cursor)

	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor)

	// Can't go past Share.
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor)

	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultStats, m.cursor)
}

func TestResultModel_PlayAgain(t *testing.T) {
	m := newResultModel(newTestRecord(), nil, 80, 24)
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(startGameMsg)
	assert.True(t, ok, "expected startGameMsg, got %T", msg)
}

func TestResultModel_Title(t *testing.T) {
	m := newResultModel(newTestRecord(), nil, 80, 24)
	m.cursor = resultTitle
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestResultModel_Stats(t *testing.T) {
	m := newResultModel(newTestRecord(), nil, 80, 24)
	m.cursor = resultStats
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToStatsMsg)
	assert.True(t, ok)
}

func TestResultModel_View(t *testing.T) {
	m := newResultModel(newTestRecord(), nil, 80, 24)
	v := m.View()
	assert.Contains(t, v, "8")    // turns
	assert.Contains(t, v, "5")    // min turns
	assert.Contains(t, v, "bark") // start
	assert.Contains(t, v, "poop") // target
	assert.Contains(t, v, "Play Again")
}

func TestResultModel_Share(t *testing.T) {
	path := []string{"bark", "poop"}
	m := newResultModel(newTestRecord(), path, 80, 24)
	m.cursor = resultShare
	m, _ = pressResultKey(m, tea.KeyEnter)
	assert.True(t, m.sharing)
	// Any key goes back.
	m, _ = pressResultKey(m, tea.KeyEnter)
	assert.False(t, m.sharing)
}

func TestResultModel_BuildShareText(t *testing.T) {
	path := []string{"pool", "poop"}
	m := newResultModel(newTestRecord(), path, 80, 24)
	text := m.buildShareText()
	assert.Contains(t, text, "gopoop")
	assert.Contains(t, text, "bark")  // start
	assert.Contains(t, text, "poop")  // target
	assert.Contains(t, text, "github.com/jameynakama/gopoop")
	assert.Contains(t, text, "🟣") // matched positions
	assert.Contains(t, text, "⬛") // unmatched positions
}

func TestResultModel_ShareableGridShown(t *testing.T) {
	// path: "poop" → "poop" (trivial win for testing; both letters match fully)
	path := []string{"pool", "poop"}
	m := newResultModel(newTestRecord(), path, 80, 24)
	v := m.View()
	// Grid uses "[]" for all cells; just verify it appears (styled, so we strip nothing)
	assert.Contains(t, v, "[]")
}

func TestRenderShareableGrid(t *testing.T) {
	// "poop" vs target "poop": all match → four highlighted cells
	// "pool" vs target "poop": p=p o=o o≠o l≠p → two match, two don't
	grid := renderShareableGrid([]string{"pool", "poop"}, "poop")
	// Both rows contain [] cells; exact ANSI codes aren't tested here,
	// just that the output has two newline-separated lines.
	lines := strings.Split(grid, "\n")
	assert.Len(t, lines, 2)
	for _, line := range lines {
		assert.Contains(t, line, "[]")
	}
}

func TestResultModel_ReadOnly_CursorStartsAtTitle(t *testing.T) {
	m := newReadOnlyResultModel(newTestRecord(), nil, 80, 24)
	assert.Equal(t, resultTitle, m.cursor)
}

func TestResultModel_ReadOnly_NavigationSkipsPlayAgainAndStats(t *testing.T) {
	m := newReadOnlyResultModel(newTestRecord(), nil, 80, 24)
	// Already at resultTitle. Down should go to resultShare.
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor)
	// Can't go past resultShare.
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor)
	// Up from resultShare goes back to resultTitle.
	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultTitle, m.cursor)
	// Can't go above resultTitle in readOnly.
	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultTitle, m.cursor)
}

func TestResultModel_ReadOnly_EnterOnTitleSwitchesToTitle(t *testing.T) {
	m := newReadOnlyResultModel(newTestRecord(), nil, 80, 24)
	// cursor is resultTitle
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestResultModel_ReadOnly_ViewHidesPlayAgainAndStats(t *testing.T) {
	m := newReadOnlyResultModel(newTestRecord(), nil, 80, 24)
	v := m.View()
	assert.NotContains(t, v, "Play Again")
	assert.NotContains(t, v, "Stats")
	assert.Contains(t, v, "Back to Menu")
	assert.Contains(t, v, "Share")
}

func TestResultModel_DailyPlayAgainFallsBackToMedium(t *testing.T) {
	r := newTestRecord()
	r.Difficulty = "daily"
	m := newResultModel(r, nil, 80, 24)
	m.cursor = resultPlayAgain
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	sm, ok := msg.(startGameMsg)
	require.True(t, ok)
	assert.Equal(t, words.Medium, sm.cfg.Difficulty)
}
