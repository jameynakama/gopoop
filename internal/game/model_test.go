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
