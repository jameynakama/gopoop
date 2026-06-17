package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/game"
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
	assert.Equal(t, 0, m.wordLenIdx)
}

func TestTitleModel_CursorDown(t *testing.T) {
	m := newTitleModel()
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuStats, m.cursor)
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuHowToPlay, m.cursor)
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuDaily, m.cursor)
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
	assert.Equal(t, menuDaily, m.cursor)
	m, _ = pressSpecial(m, tea.KeyUp)
	assert.Equal(t, menuHowToPlay, m.cursor)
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

func TestTitleModel_WordLenIncrease(t *testing.T) {
	m := newTitleModel() // wordLenIdx=0 → len 4
	m, _ = pressKey(m, "]")
	assert.Equal(t, 1, m.wordLenIdx)
	assert.Equal(t, 5, m.wordLen())
}

func TestTitleModel_WordLenDecrease(t *testing.T) {
	m := newTitleModel()
	m.wordLenIdx = 2 // len 6
	m, _ = pressKey(m, "[")
	assert.Equal(t, 1, m.wordLenIdx)
}

func TestTitleModel_WordLenClamped(t *testing.T) {
	m := newTitleModel()
	m, _ = pressKey(m, "[") // already at 0
	assert.Equal(t, 0, m.wordLenIdx)
	m.wordLenIdx = len(game.SupportedWordLengths) - 1
	m, _ = pressKey(m, "]") // already at max
	assert.Equal(t, len(game.SupportedWordLengths)-1, m.wordLenIdx)
}

func TestTitleModel_WordLenIgnoredWhenNotOnPlay(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuStats
	m, _ = pressKey(m, "]")
	assert.Equal(t, 0, m.wordLenIdx)
}

func TestTitleModel_WordLenResetsCustomTarget(t *testing.T) {
	m := newTitleModel()
	m.targetInput.SetValue("test")
	m, _ = pressKey(m, "]")
	assert.Equal(t, "", m.targetInput.Value())
}

func TestTitleModel_DefaultTargetByLen(t *testing.T) {
	m := newTitleModel()
	assert.Equal(t, "poop", m.targetWord())
	m.wordLenIdx = 1
	assert.Equal(t, "poops", m.targetWord())
	m.wordLenIdx = 2
	assert.Equal(t, "pooped", m.targetWord())
}

func TestTitleModel_CustomTargetOverridesDefault(t *testing.T) {
	m := newTitleModel()
	m.targetInput.SetValue("pool")
	assert.Equal(t, "pool", m.targetWord())
}

func TestTitleModel_TargetEditMode(t *testing.T) {
	m := newTitleModel()
	m, _ = pressKey(m, "t")
	assert.True(t, m.editTarget)
	// Enter confirms and exits edit mode.
	m, _ = pressSpecial(m, tea.KeyEnter)
	assert.False(t, m.editTarget)
}

func TestTitleModel_TargetEditEscCancels(t *testing.T) {
	m := newTitleModel()
	m, _ = pressKey(m, "t")
	m.targetInput.SetValue("fish")
	m, _ = pressSpecial(m, tea.KeyEsc)
	assert.False(t, m.editTarget)
	assert.Equal(t, "", m.targetInput.Value())
}

func TestTitleModel_EnterOnPlay(t *testing.T) {
	m := newTitleModel()
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	sm, ok := msg.(startGameMsg)
	require.True(t, ok, "expected startGameMsg, got %T", msg)
	assert.Equal(t, "poop", sm.cfg.TargetWord)
	assert.Equal(t, 4, sm.cfg.WordLen)
}

func TestTitleModel_EnterOnPlayUsesCustomTarget(t *testing.T) {
	m := newTitleModel()
	m.targetInput.SetValue("pool")
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	sm, ok := msg.(startGameMsg)
	require.True(t, ok)
	assert.Equal(t, "pool", sm.cfg.TargetWord)
	assert.Equal(t, 4, sm.cfg.WordLen)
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

func TestTitleModel_EnterOnHowToPlay(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuHowToPlay
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToHowToPlayMsg)
	assert.True(t, ok, "expected switchToHowToPlayMsg, got %T", msg)
}

func TestTitleModel_EnterOnQuit(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuQuit
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok, "expected tea.QuitMsg, got %T", msg)
}

func TestTitleModel_EscQuits(t *testing.T) {
	m := newTitleModel()
	_, cmd := pressSpecial(m, tea.KeyEsc)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok)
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
	assert.Contains(t, v, "How to Play")
	assert.Contains(t, v, "Quit")
	assert.Contains(t, v, "Medium")
	assert.Contains(t, v, "[4]")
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
	assert.Contains(t, v, "Play")
	assert.Contains(t, v, "❯ Stats")
}

func TestTitleModel_ViewLoading(t *testing.T) {
	m := newTitleModel()
	v := m.ViewLoading("⠸")
	assert.Contains(t, v, "⠸")
	assert.Contains(t, v, "Shuffling")
}

func TestTitleModel_TargetEditWrongLength(t *testing.T) {
	m := newTitleModel() // wordLen=4
	m, _ = pressKey(m, "t")
	m.targetInput.SetValue("pools") // 5 letters
	m, _ = pressSpecial(m, tea.KeyEnter)
	assert.True(t, m.editTarget, "should stay in edit mode on length mismatch")
	assert.Contains(t, m.targetErr, "4 letters")
}

func TestTitleModel_TargetEditUnknownWord(t *testing.T) {
	m := newTitleModel() // wordLen=4
	m, _ = pressKey(m, "t")
	m.targetInput.SetValue("zzzz") // not a real word
	m, _ = pressSpecial(m, tea.KeyEnter)
	assert.True(t, m.editTarget, "should stay in edit mode for unknown word")
	assert.Contains(t, m.targetErr, "not a known word")
}

func TestTitleModel_TargetEditValidWord(t *testing.T) {
	m := newTitleModel() // wordLen=4
	m, _ = pressKey(m, "t")
	m.targetInput.SetValue("pool")
	m, _ = pressSpecial(m, tea.KeyEnter)
	assert.False(t, m.editTarget, "should exit edit mode for valid word")
	assert.Empty(t, m.targetErr)
	assert.Equal(t, "pool", m.targetInput.Value())
}

func TestTitleModel_TargetErrClearedOnWordLenChange(t *testing.T) {
	m := newTitleModel()
	m.targetErr = "some error"
	m, _ = pressKey(m, "]")
	assert.Empty(t, m.targetErr)
}

func TestTitleModel_TargetErrClearedOnEditOpen(t *testing.T) {
	m := newTitleModel()
	m.targetErr = "some error"
	m, _ = pressKey(m, "t")
	assert.Empty(t, m.targetErr)
}

func TestTitleModel_ViewShowsTargetErr(t *testing.T) {
	m := newTitleModel()
	m.targetErr = "must be 4 letters"
	v := m.View()
	assert.Contains(t, v, "must be 4 letters")
}

func TestTitleModel_View_ShowsDaily(t *testing.T) {
	m := newTitleModel()
	v := m.View()
	assert.Contains(t, v, "Daily")
}

func TestTitleModel_Daily_ArrowRightIncreasesWordLen(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	assert.Equal(t, 0, m.dailyWordLenIdx)
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, 1, m.dailyWordLenIdx)
}

func TestTitleModel_Daily_ArrowLeftDecreasesWordLen(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m.dailyWordLenIdx = 2
	m, _ = pressSpecial(m, tea.KeyLeft)
	assert.Equal(t, 1, m.dailyWordLenIdx)
}

func TestTitleModel_Daily_ArrowLeftClampedAtZero(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m, _ = pressSpecial(m, tea.KeyLeft)
	assert.Equal(t, 0, m.dailyWordLenIdx)
}

func TestTitleModel_Daily_ArrowRightClampedAtMax(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m.dailyWordLenIdx = len(game.SupportedWordLengths) - 1
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, len(game.SupportedWordLengths)-1, m.dailyWordLenIdx)
}

func TestTitleModel_Daily_ArrowsIgnoredWhenNotOnDaily(t *testing.T) {
	m := newTitleModel() // cursor = menuPlay
	initialIdx := m.dailyWordLenIdx
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, initialIdx, m.dailyWordLenIdx) // not changed
}

func TestTitleModel_EnterOnDaily_NotPlayed(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m.dailyStatus = map[int]bool{4: false}
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	dm, ok := msg.(startDailyMsg)
	assert.True(t, ok, "expected startDailyMsg, got %T", msg)
	assert.Equal(t, 4, dm.wordLen)
}

func TestTitleModel_EnterOnDaily_AlreadyPlayed(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m.dailyStatus = map[int]bool{4: true}
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	vm, ok := msg.(viewDailyReplayMsg)
	assert.True(t, ok, "expected viewDailyReplayMsg, got %T", msg)
	assert.Equal(t, 4, vm.wordLen)
}

func TestTitleModel_View_DailyCompletedIndicator(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuDaily
	m.dailyStatus = map[int]bool{4: true}
	v := m.View()
	assert.Contains(t, v, "✓")
}
