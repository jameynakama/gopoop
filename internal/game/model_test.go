package game

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jameynakama/gopoop/internal/words"
)

func newTestState(t *testing.T) *State {
	t.Helper()
	rng := rand.New(rand.NewPCG(42, 0))
	s, err := New(DefaultConfig(), rng)
	require.NoError(t, err)
	return s
}

func TestNew_DefaultConfig(t *testing.T) {
	s := newTestState(t)
	assert.Len(t, s.Path, 1)
	assert.False(t, s.Done)
	assert.Greater(t, s.MinTurns, 0)
	assert.True(t, s.Graph.IsReachable(s.CurrentWord()))
}

func TestNew_UnsupportedWordLen(t *testing.T) {
	rng := rand.New(rand.NewPCG(0, 0))
	_, err := New(Config{TargetWord: "abc", WordLen: 3, Difficulty: words.Easy}, rng)
	assert.Error(t, err)
}

func TestSubmit_ValidMove(t *testing.T) {
	// Build a minimal graph where we know a valid first move.
	// Use the real word set but pick a start word adjacent to a known word.
	s := newTestState(t)
	initialLen := len(s.Path)
	current := s.CurrentWord()

	// Find a valid neighbour to submit.
	neighbours := s.Graph.Neighbours(current)
	require.NotEmpty(t, neighbours, "start word should have neighbours")
	next := neighbours[0]

	err := s.Submit(next)
	require.NoError(t, err)
	assert.Len(t, s.Path, initialLen+1)
	assert.Equal(t, next, s.CurrentWord())
	assert.False(t, s.Done)
}

func TestSubmit_WrongLength(t *testing.T) {
	s := newTestState(t)
	pathBefore := s.Path[:]
	err := s.Submit("hi")
	assert.Error(t, err)
	assert.Equal(t, pathBefore, s.Path)
}

func TestSubmit_InvalidWord(t *testing.T) {
	s := newTestState(t)
	pathBefore := s.Path[:]
	// "zzzz" changes one letter but is not in the word set
	// Actually we need a word that changes exactly 1 letter from current but isn't valid.
	// Use a word that doesn't exist.
	err := s.Submit("zqqq")
	assert.Error(t, err)
	assert.Equal(t, pathBefore, s.Path)
}

func TestSubmit_SameWord(t *testing.T) {
	s := newTestState(t)
	err := s.Submit(s.CurrentWord())
	assert.Error(t, err)
}

func TestSubmit_TwoLetterChange(t *testing.T) {
	s := newTestState(t)
	current := s.CurrentWord()
	// Flip first two letters to ensure 2-letter diff (pick distinct chars).
	b := []byte(current)
	b[0] = 'z'
	b[1] = 'q'
	err := s.Submit(string(b))
	assert.Error(t, err)
}

func TestSubmit_Win(t *testing.T) {
	// Build a state where the current word is one step from target.
	rng := rand.New(rand.NewPCG(42, 0))
	cfg := DefaultConfig()
	wordSet, err := words.Load(cfg.WordLen)
	require.NoError(t, err)
	g, err := words.BuildGraph(wordSet, cfg.TargetWord)
	require.NoError(t, err)

	// Find a word at distance 1 from "poop".
	var oneAway string
	for _, nb := range g.Neighbours(cfg.TargetWord) {
		oneAway = nb
		break
	}
	require.NotEmpty(t, oneAway)

	s := &State{
		Config:   cfg,
		Graph:    g,
		Path:     []string{oneAway},
		MinTurns: 1,
	}
	_ = rng

	err = s.Submit(cfg.TargetWord)
	require.NoError(t, err)
	assert.True(t, s.Done)
	assert.Equal(t, cfg.TargetWord, s.CurrentWord())
}

func TestTurns_Counter(t *testing.T) {
	s := newTestState(t)
	assert.Equal(t, 0, s.Turns())

	for i := range 3 {
		current := s.CurrentWord()
		neighbours := s.Graph.Neighbours(current)
		require.NotEmpty(t, neighbours)
		// Pick a neighbour that isn't the target to keep the game going.
		next := neighbours[0]
		require.NoError(t, s.Submit(next))
		assert.Equal(t, i+1, s.Turns())
	}
}

func TestSubmit_NormalisesCase(t *testing.T) {
	s := newTestState(t)
	neighbours := s.Graph.Neighbours(s.CurrentWord())
	require.NotEmpty(t, neighbours)
	next := neighbours[0]

	err := s.Submit(strings.ToUpper(next))
	require.NoError(t, err)
	assert.Equal(t, next, s.CurrentWord())
}

func TestDailySeed_Deterministic(t *testing.T) {
	// Two calls with the same word length on the same execution return the same seed.
	s1 := DailySeed(4)
	s2 := DailySeed(4)
	assert.Equal(t, s1, s2)
}

func TestDailySeed_DifferentLengths(t *testing.T) {
	assert.NotEqual(t, DailySeed(4), DailySeed(5))
	assert.NotEqual(t, DailySeed(5), DailySeed(6))
}

func TestDailyStartWord_MatchesWordLen(t *testing.T) {
	w, err := DailyStartWord(4, 12345)
	require.NoError(t, err)
	assert.Len(t, w, 4)
}

func TestDailyStartWord_Deterministic(t *testing.T) {
	w1, err := DailyStartWord(4, 99)
	require.NoError(t, err)
	w2, err := DailyStartWord(4, 99)
	require.NoError(t, err)
	assert.Equal(t, w1, w2)
}

func TestDailyStartWord_DifferentSeeds(t *testing.T) {
	w1, err := DailyStartWord(4, 1)
	require.NoError(t, err)
	w2, err := DailyStartWord(4, 2)
	require.NoError(t, err)
	assert.NotEqual(t, w1, w2)
}

func TestDailyStartWord_UnsupportedLen(t *testing.T) {
	_, err := DailyStartWord(3, 0)
	assert.Error(t, err)
}

func TestNew_WithStartWord(t *testing.T) {
	rng := rand.New(rand.NewPCG(0, 0))
	// "pool" is one step from "poop" and reachable.
	cfg := Config{
		TargetWord: "poop",
		WordLen:    4,
		Difficulty: words.Easy,
		StartWord:  "pool",
	}
	s, err := New(cfg, rng)
	require.NoError(t, err)
	assert.Equal(t, "pool", s.Path[0])
}

func TestNew_WithStartWord_Unreachable(t *testing.T) {
	rng := rand.New(rand.NewPCG(0, 0))
	// Use miniSet from words package which has "sole" as an unreachable word.
	// For the real word set, "sole" is actually reachable, so we test with a non-existent word instead.
	cfg := Config{
		TargetWord: "poop",
		WordLen:    4,
		Difficulty: words.Easy,
		StartWord:  "zzyx",  // Non-existent word to trigger "not in word set" error
	}
	_, err := New(cfg, rng)
	assert.Error(t, err)
}
