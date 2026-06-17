package ui

import (
	"math/rand/v2"
	"path/filepath"
	"testing"
	"time"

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

func TestAppModel_StartDailyMsg_StartsLoading(t *testing.T) {
	m := newTestApp(t)
	_, cmd := m.Update(startDailyMsg{wordLen: 4})
	assert.NotNil(t, cmd)
}

func TestAppModel_ViewDailyReplayMsg_ShowsReadOnlyResult(t *testing.T) {
	m := newTestApp(t)
	// Pre-populate a daily completion in the store.
	st, _ := m.store.Load()
	if st == nil {
		st = &stats.Stats{}
	}
	key := stats.DailyKey(time.Now(), 4)
	r := stats.GameRecord{Start: "bark", Target: "poop", WordLen: 4, Difficulty: "daily", Turns: 8, MinTurns: 5}
	st.AddDailyGame(key, r, []string{"bark", "bork", "poop"})
	_ = m.store.Save(st)

	m = update(m, viewDailyReplayMsg{wordLen: 4})
	assert.Equal(t, screenResult, m.current)
	assert.True(t, m.result.readOnly)
	v := m.View()
	assert.Contains(t, v, "Back to Menu")
	assert.NotContains(t, v, "Play Again")
}

func TestAppModel_SwitchToResult_DailyKeySavesAsDaily(t *testing.T) {
	m := newTestApp(t)
	key := stats.DailyKey(time.Now(), 4)
	r := stats.GameRecord{Start: "bark", Target: "poop", WordLen: 4, Difficulty: "daily", Turns: 8, MinTurns: 5}
	m = update(m, switchToResultMsg{record: r, path: []string{"bark", "bork", "poop"}, dailyKey: key})

	st, err := m.store.Load()
	require.NoError(t, err)
	assert.True(t, st.HasPlayedDaily(key))
	assert.Equal(t, 1, st.GamesPlayed)
}

func TestAppModel_SwitchToResult_NoDailyKeyUsesAddGame(t *testing.T) {
	m := newTestApp(t)
	r := stats.GameRecord{Start: "bark", Target: "poop", WordLen: 4, Difficulty: "medium", Turns: 8, MinTurns: 5}
	m = update(m, switchToResultMsg{record: r, path: nil, dailyKey: ""})

	st, err := m.store.Load()
	require.NoError(t, err)
	assert.Equal(t, 1, st.GamesPlayed)
	assert.Equal(t, 0, st.DailyGamesPlayed())
}

func TestAppModel_SwitchToTitle_RefreshesDailyStatus(t *testing.T) {
	m := newTestApp(t)
	// Save a daily completion first.
	st, _ := m.store.Load()
	if st == nil {
		st = &stats.Stats{}
	}
	key := stats.DailyKey(time.Now(), 4)
	r := stats.GameRecord{Start: "bark", Target: "poop", WordLen: 4, Difficulty: "daily", Turns: 8, MinTurns: 5}
	st.AddDailyGame(key, r, nil)
	_ = m.store.Save(st)

	m = update(m, switchToTitleMsg{})
	assert.True(t, m.title.dailyStatus[4], "dailyStatus should show length 4 as played")
}
