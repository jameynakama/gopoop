package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/words"
)

func pressKey(m titleModel, key string) (titleModel, tea.Cmd) {
	return m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
}

func pressSpecial(m titleModel, key tea.KeyType) (titleModel, tea.Cmd) {
	return m.Update(tea.KeyMsg{Type: key})
}

func TestTitleModel_InitialState(t *testing.T) {
	m := newTitleModel()
	assert.Equal(t, menuPlay, m.cursor)
	assert.Equal(t, words.Medium, m.difficulty)
}

func TestTitleModel_CursorDown(t *testing.T) {
	m := newTitleModel()
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuStats, m.cursor)
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuQuit, m.cursor)
	// Can't go past Quit.
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuQuit, m.cursor)
}

func TestTitleModel_CursorUp(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuQuit
	m, _ = pressSpecial(m, tea.KeyUp)
	assert.Equal(t, menuStats, m.cursor)
	// Can't go above Play.
	m.cursor = menuPlay
	m, _ = pressSpecial(m, tea.KeyUp)
	assert.Equal(t, menuPlay, m.cursor)
}

func TestTitleModel_DifficultyRight(t *testing.T) {
	m := newTitleModel() // Medium
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, words.Hard, m.difficulty)
	// Can't go past Hard.
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, words.Hard, m.difficulty)
}

func TestTitleModel_DifficultyLeft(t *testing.T) {
	m := newTitleModel() // Medium
	m, _ = pressSpecial(m, tea.KeyLeft)
	assert.Equal(t, words.Easy, m.difficulty)
	// Can't go past Easy.
	m, _ = pressSpecial(m, tea.KeyLeft)
	assert.Equal(t, words.Easy, m.difficulty)
}

func TestTitleModel_DifficultyIgnoredWhenNotOnPlay(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuStats
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, words.Medium, m.difficulty)
}

func TestTitleModel_EnterOnPlay(t *testing.T) {
	m := newTitleModel()
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(startGameMsg)
	assert.True(t, ok, "expected startGameMsg, got %T", msg)
}

func TestTitleModel_EnterOnStats(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuStats
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToStatsMsg)
	assert.True(t, ok, "expected switchToStatsMsg, got %T", msg)
}

func TestTitleModel_EnterOnQuit(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuQuit
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	// tea.Quit returns tea.QuitMsg when called
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok, "expected tea.QuitMsg, got %T", msg)
}

func TestTitleModel_QKeyQuits(t *testing.T) {
	m := newTitleModel()
	_, cmd := pressKey(m, "q")
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok)
}

func TestTitleModel_View(t *testing.T) {
	m := newTitleModel()
	v := m.View()
	assert.Contains(t, v, "Play")
	assert.Contains(t, v, "Stats")
	assert.Contains(t, v, "Quit")
	assert.Contains(t, v, "Medium")
}

func TestTitleModel_Init(t *testing.T) {
	m := newTitleModel()
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestTitleModel_ViewNotOnPlay(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuStats
	v := m.View()
	// Difficulty still shown but dimmed; title should still render
	assert.Contains(t, v, "Play")
	assert.Contains(t, v, "❯ Stats")
}
