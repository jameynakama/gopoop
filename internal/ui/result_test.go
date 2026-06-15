package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/stats"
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
	m := newResultModel(newTestRecord(), 80, 24)
	assert.Equal(t, resultPlayAgain, m.cursor)

	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultTitle, m.cursor)

	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultStats, m.cursor)

	// Can't go past Stats.
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultStats, m.cursor)

	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultTitle, m.cursor)
}

func TestResultModel_PlayAgain(t *testing.T) {
	m := newResultModel(newTestRecord(), 80, 24)
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(startGameMsg)
	assert.True(t, ok, "expected startGameMsg, got %T", msg)
}

func TestResultModel_Title(t *testing.T) {
	m := newResultModel(newTestRecord(), 80, 24)
	m.cursor = resultTitle
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestResultModel_Stats(t *testing.T) {
	m := newResultModel(newTestRecord(), 80, 24)
	m.cursor = resultStats
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToStatsMsg)
	assert.True(t, ok)
}

func TestResultModel_View(t *testing.T) {
	m := newResultModel(newTestRecord(), 80, 24)
	v := m.View()
	assert.Contains(t, v, "8")     // turns
	assert.Contains(t, v, "5")     // min turns
	assert.Contains(t, v, "bark")  // start
	assert.Contains(t, v, "poop")  // target
	assert.Contains(t, v, "Play Again")
}
