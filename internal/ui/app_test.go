package ui

import (
	"math/rand/v2"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/game"
	"github.com/jameynakama/gopoop/internal/stats"
)

func newTestApp(t *testing.T) *AppModel {
	t.Helper()
	store := stats.NewWithPath(filepath.Join(t.TempDir(), "stats.json"))
	rng := rand.New(rand.NewPCG(42, 0))
	m, err := New(store, rng, "test")
	require.NoError(t, err)
	return m
}

func update(m *AppModel, msg tea.Msg) *AppModel {
	newModel, _ := m.Update(msg)
	next := newModel.(AppModel)
	return &next
}

func TestAppModel_InitialScreen(t *testing.T) {
	m := newTestApp(t)
	assert.Equal(t, screenTitle, m.current)
}

func TestAppModel_WindowSizePropagate(t *testing.T) {
	m := newTestApp(t)
	m = update(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 40, m.height)
}

func TestAppModel_SwitchToGame(t *testing.T) {
	m := newTestApp(t)
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)

	m = update(m, switchToGameMsg{state: state, dailyKey: ""})
	assert.Equal(t, screenGame, m.current)
}

func TestAppModel_SwitchToResult(t *testing.T) {
	m := newTestApp(t)
	record := stats.GameRecord{Target: "poop", WordLen: 4, Turns: 5, MinTurns: 3}
	m = update(m, switchToResultMsg{record: record, path: nil})
	assert.Equal(t, screenResult, m.current)
}

func TestAppModel_SwitchToStats(t *testing.T) {
	m := newTestApp(t)
	m = update(m, switchToStatsMsg{})
	assert.Equal(t, screenStats, m.current)
}

func TestAppModel_SwitchToTitle(t *testing.T) {
	m := newTestApp(t)
	// First go to stats, then back to title.
	m = update(m, switchToStatsMsg{})
	m = update(m, switchToTitleMsg{})
	assert.Equal(t, screenTitle, m.current)
}

func TestAppModel_GameErrStaysOnTitle(t *testing.T) {
	m := newTestApp(t)
	m = update(m, gameErrMsg{err: assert.AnError})
	assert.Equal(t, screenTitle, m.current)
}

func TestAppModel_StartGameMsg(t *testing.T) {
	m := newTestApp(t)
	cfg := game.DefaultConfig()
	_, cmd := m.Update(startGameMsg{cfg: cfg})
	// cmd should be non-nil (it will async create the game)
	assert.NotNil(t, cmd)
}

func TestAppModel_Init(t *testing.T) {
	m := newTestApp(t)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestAppModel_View_Title(t *testing.T) {
	m := newTestApp(t)
	v := m.View()
	assert.Contains(t, v, "Play")
}

func TestAppModel_View_Game(t *testing.T) {
	m := newTestApp(t)
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)
	m = update(m, switchToGameMsg{state: state, dailyKey: ""})
	v := m.View()
	assert.Contains(t, v, "Turn")
}

func TestAppModel_View_Result(t *testing.T) {
	m := newTestApp(t)
	record := stats.GameRecord{Target: "poop", WordLen: 4, Turns: 5, MinTurns: 3}
	m = update(m, switchToResultMsg{record: record, path: nil})
	v := m.View()
	assert.Contains(t, v, "Play Again")
}

func TestAppModel_View_Stats(t *testing.T) {
	m := newTestApp(t)
	m = update(m, switchToStatsMsg{})
	v := m.View()
	assert.Contains(t, v, "Stats")
}

func TestAppModel_WindowSizeOnGame(t *testing.T) {
	m := newTestApp(t)
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)
	m = update(m, switchToGameMsg{state: state})
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 50})
	assert.Equal(t, 120, m.game.width)
}

func TestAppModel_WindowSizeOnStats(t *testing.T) {
	m := newTestApp(t)
	m = update(m, switchToStatsMsg{})
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 50})
	assert.Equal(t, 120, m.stats.width)
}

func TestAppModel_SwitchToHowToPlay(t *testing.T) {
	m := newTestApp(t)
	m = update(m, switchToHowToPlayMsg{})
	assert.Equal(t, screenHowToPlay, m.current)
}

func TestAppModel_View_HowToPlay(t *testing.T) {
	m := newTestApp(t)
	m = update(m, switchToHowToPlayMsg{})
	v := m.View()
	assert.Contains(t, v, "How to Play")
}
