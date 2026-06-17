package ui

import (
	"math/rand/v2"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/game"
)

func newTestGameModel(t *testing.T) gameModel {
	t.Helper()
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)
	return newGameModel(state, 80, 24, "")
}

func TestGameModel_ValidSubmit(t *testing.T) {
	m := newTestGameModel(t)
	current := m.state.CurrentWord()
	neighbours := m.state.Graph.Neighbours(current)
	require.NotEmpty(t, neighbours)

	m.input.SetValue(neighbours[0])
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	assert.Equal(t, "", m2.errMsg)
	assert.Equal(t, 1, m2.state.Turns())
}

func TestGameModel_InvalidSubmit_SetsErrMsg(t *testing.T) {
	m := newTestGameModel(t)
	m.input.SetValue("zqqq")
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.NotEmpty(t, m2.errMsg)
	assert.Equal(t, 0, m2.state.Turns())
}

func TestGameModel_EmptySubmit_NoOp(t *testing.T) {
	m := newTestGameModel(t)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.Equal(t, 0, m2.state.Turns())
}

func TestGameModel_EscReturnsToTitle(t *testing.T) {
	m := newTestGameModel(t)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestGameModel_WinEmitsSwitchToResult(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 0))
	cfg := game.DefaultConfig()
	state, err := game.New(cfg, rng)
	require.NoError(t, err)

	// Force the path to be one step from target.
	oneAway := state.Graph.Neighbours(cfg.TargetWord)
	require.NotEmpty(t, oneAway)
	state.Path = []string{oneAway[0]}
	state.MinTurns = 1

	m := newGameModel(state, 80, 24, "")
	m.input.SetValue(cfg.TargetWord)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToResultMsg)
	assert.True(t, ok)
}

func TestGameModel_View(t *testing.T) {
	m := newTestGameModel(t)
	v := m.View()
	assert.Contains(t, v, "Turn")
	assert.Contains(t, v, "min:")
	assert.Contains(t, v, m.state.Config.TargetWord)
}

func TestGameModel_Init(t *testing.T) {
	m := newTestGameModel(t)
	cmd := m.Init()
	assert.NotNil(t, cmd) // textinput.Blink
}

func TestGameModel_Resize(t *testing.T) {
	m := newTestGameModel(t)
	m2 := m.resize(120, 50)
	assert.Equal(t, 120, m2.width)
	assert.Equal(t, 50, m2.height)
}

func TestGameModel_ErrorClearedOnNextKey(t *testing.T) {
	m := newTestGameModel(t)
	m.input.SetValue("zqqq")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotEmpty(t, m.errMsg)

	// Any key clears the error.
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	assert.Empty(t, m.errMsg)
}

func TestGameModel_CtrlCQuits(t *testing.T) {
	m := newTestGameModel(t)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok)
}

func TestGameModel_WinEmitsDailyKey(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 0))
	cfg := game.DefaultConfig()
	state, err := game.New(cfg, rng)
	require.NoError(t, err)

	oneAway := state.Graph.Neighbours(cfg.TargetWord)
	require.NotEmpty(t, oneAway)
	state.Path = []string{oneAway[0]}
	state.MinTurns = 1

	m := newGameModel(state, 80, 24, "2026-06-17-4")
	m.input.SetValue(cfg.TargetWord)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	msg := cmd()
	result, ok := msg.(switchToResultMsg)
	require.True(t, ok)
	assert.Equal(t, "2026-06-17-4", result.dailyKey)
}

func TestGameModel_NormalWinHasNoDailyKey(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 0))
	cfg := game.DefaultConfig()
	state, err := game.New(cfg, rng)
	require.NoError(t, err)

	oneAway := state.Graph.Neighbours(cfg.TargetWord)
	require.NotEmpty(t, oneAway)
	state.Path = []string{oneAway[0]}
	state.MinTurns = 1

	m := newGameModel(state, 80, 24, "") // no daily key
	m.input.SetValue(cfg.TargetWord)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	msg := cmd()
	result, ok := msg.(switchToResultMsg)
	require.True(t, ok)
	assert.Equal(t, "", result.dailyKey)
}
