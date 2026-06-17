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

func newTestStatsWithDailies() *stats.Stats {
	st := &stats.Stats{}
	today := time.Now().Format("2006-01-02")
	st.DailyCompletions = map[string]stats.DailyCompletion{
		today + "-4": {Turns: 5, MinTurns: 5},
		today + "-5": {Turns: 9, MinTurns: 6},
	}
	return st
}

func TestStatsModel_View_DailySection(t *testing.T) {
	m := newStatsModel(newTestStatsWithDailies(), 80, 24)
	v := m.View()
	assert.Contains(t, v, "Daily")
	assert.Contains(t, v, "Streak")
}

func TestStatsModel_View_NoDailySectionWhenEmpty(t *testing.T) {
	m := newStatsModel(&stats.Stats{}, 80, 24)
	v := m.View()
	assert.NotContains(t, v, "Streak")
}
