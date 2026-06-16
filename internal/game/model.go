package game

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/jameynakama/gopoop/internal/words"
)

// Config holds all parameters that define a game session.
type Config struct {
	TargetWord string
	WordLen    int
	Difficulty words.Difficulty
}

// DefaultTargets maps supported word lengths to their default target words.
var DefaultTargets = map[int]string{
	4: "poop",
	5: "poops",
	6: "pooped",
}

// SupportedWordLengths lists the word lengths with embedded word lists, in order.
var SupportedWordLengths = []int{4, 5, 6}

// DefaultConfig returns the canonical default configuration.
func DefaultConfig() Config {
	return Config{TargetWord: "poop", WordLen: 4, Difficulty: words.Medium}
}

// ConfigForLength returns a default Config for the given word length.
func ConfigForLength(wordLen int, diff words.Difficulty) Config {
	target, ok := DefaultTargets[wordLen]
	if !ok {
		target = DefaultTargets[4]
		wordLen = 4
	}
	return Config{TargetWord: target, WordLen: wordLen, Difficulty: diff}
}

// State holds the mutable state of an in-progress game.
type State struct {
	Config   Config
	Graph    *words.Graph
	Path     []string // Path[0] = start word, Path[last] = current word
	MinTurns int      // BFS distance from start word to target
	Done     bool
}

// New initialises a game from cfg, loading the word list, building the graph,
// and picking a start word. rng is injected for testability.
func New(cfg Config, rng *rand.Rand) (*State, error) {
	wordSet, err := words.Load(cfg.WordLen)
	if err != nil {
		return nil, fmt.Errorf("load words: %w", err)
	}

	g, err := words.BuildGraph(wordSet, cfg.TargetWord)
	if err != nil {
		return nil, fmt.Errorf("build graph: %w", err)
	}

	start, err := g.StartWord(cfg.Difficulty, rng)
	if err != nil {
		return nil, fmt.Errorf("pick start word: %w", err)
	}

	return &State{
		Config:   cfg,
		Graph:    g,
		Path:     []string{start},
		MinTurns: g.Distance(start),
		Done:     false,
	}, nil
}

// CurrentWord returns the last word in Path.
func (s *State) CurrentWord() string {
	return s.Path[len(s.Path)-1]
}

// Turns returns the number of moves made so far.
func (s *State) Turns() int {
	return len(s.Path) - 1
}

// Submit attempts to add next as the next step in the chain.
// Invalid submissions do not mutate State. Returns nil on success.
func (s *State) Submit(next string) error {
	next = strings.ToLower(strings.TrimSpace(next))

	if len(next) != s.Config.WordLen {
		return fmt.Errorf("must be a %d-letter word", s.Config.WordLen)
	}

	current := s.CurrentWord()
	if next == current {
		return fmt.Errorf("must change exactly one letter")
	}

	diff := 0
	for i := range len(next) {
		if next[i] != current[i] {
			diff++
		}
	}
	if diff != 1 {
		return fmt.Errorf("must change exactly one letter")
	}

	if !s.Graph.IsValidStep(current, next) {
		return fmt.Errorf("%q is not a valid word", next)
	}

	s.Path = append(s.Path, next)
	if next == s.Config.TargetWord {
		s.Done = true
	}
	return nil
}
