package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/stats"
)

func newTestStats() *stats.Stats {
	st := &stats.Stats{}
	st.AddGame(stats.GameRecord{
		Date:     time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		Start:    "bark",
		Target:   "poop",
		WordLen:  4,
		Turns:    8,
		MinTurns: 5,
	})
	return st
}

func TestStatsModel_EscReturnsToTitle(t *testing.T) {
	m := newStatsModel(newTestStats(), 80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestStatsModel_QReturnsToTitle(t *testing.T) {
	m := newStatsModel(newTestStats(), 80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestStatsModel_View(t *testing.T) {
	m := newStatsModel(newTestStats(), 80, 24)
	v := m.View()
	assert.Contains(t, v, "Games played")
	assert.Contains(t, v, "bark")
	assert.Contains(t, v, "poop")
}

func TestStatsModel_EmptyStats(t *testing.T) {
	m := newStatsModel(&stats.Stats{}, 80, 24)
	v := m.View()
	assert.Contains(t, v, "0")
}

func TestStatsModel_Init(t *testing.T) {
	m := newStatsModel(&stats.Stats{}, 80, 24)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestStatsModel_Resize(t *testing.T) {
	m := newStatsModel(&stats.Stats{}, 80, 24)
	m2 := m.resize(120, 50)
	assert.Equal(t, 120, m2.width)
	assert.Equal(t, 50, m2.height)
}

func TestStatsModel_CtrlCQuits(t *testing.T) {
	m := newStatsModel(&stats.Stats{}, 80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok)
}
