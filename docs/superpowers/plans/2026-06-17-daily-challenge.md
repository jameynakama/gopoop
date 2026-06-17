# Daily Challenge Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a Daily Challenge mode: three seeded puzzles per day (one per word length), deterministically derived from the local date, with completion tracking, read-only replay, and daily stats.

**Architecture:** Changes flow bottom-up: `words` → `game` → `stats` → `ui/result` → `ui/game` → `ui/title` → `ui/app` → `ui/stats`. Each layer adds one focused piece; `app.go` wires them together. No new screens are added -- daily replay reuses `resultModel` with a `readOnly` flag.

**Tech Stack:** Go, Bubble Tea, Lip Gloss, `math/rand/v2` (PCG source for deterministic seeding)

---

## File Map

| Action | Path |
|--------|------|
| Modify | `internal/words/graph.go` -- add `DailyWord(seed int64) (string, error)` |
| Modify | `internal/words/graph_test.go` |
| Modify | `internal/game/model.go` -- add `Config.StartWord`, `DailyDifficulty`, `DailySeed`, `DailyStartWord`, update `New` |
| Modify | `internal/game/model_test.go` |
| Modify | `internal/stats/model.go` -- add `DailyCompletion`, `DailyCompletions`, `DailyKey`, and methods |
| Modify | `internal/stats/model_test.go` |
| Modify | `internal/ui/result.go` -- add `readOnly bool`, update `View`/`Update`/`activate` |
| Modify | `internal/ui/result_test.go` |
| Modify | `internal/ui/game.go` -- add `dailyKey string` field, propagate to result msg |
| Modify | `internal/ui/game_test.go` -- update callers of `newGameModel` |
| Modify | `internal/ui/title.go` -- add `menuDaily`, `dailyWordLenIdx`, `dailyStatus` |
| Modify | `internal/ui/title_test.go` |
| Modify | `internal/ui/app.go` -- new messages, daily handlers, status refresh |
| Modify | `internal/ui/app_test.go` |
| Modify | `internal/ui/stats.go` -- add daily summary section |
| Modify | `internal/ui/stats_test.go` |

---

### Task 1: `words.Graph.DailyWord`

**Files:**
- Modify: `internal/words/graph.go`
- Modify: `internal/words/graph_test.go`

- [ ] **Step 1: Write failing tests**

Add to `internal/words/graph_test.go`:

```go
func TestDailyWord_Deterministic(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)
	w1, err := g.DailyWord(12345)
	require.NoError(t, err)
	w2, err := g.DailyWord(12345)
	require.NoError(t, err)
	assert.Equal(t, w1, w2, "same seed must return same word")
}

func TestDailyWord_DifferentSeeds(t *testing.T) {
	// Use the real word set so the pool is large enough to make collision unlikely.
	wordSet, err := Load(4)
	require.NoError(t, err)
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)
	w1, err := g.DailyWord(1)
	require.NoError(t, err)
	w2, err := g.DailyWord(2)
	require.NoError(t, err)
	// Not strictly guaranteed but true for any reasonable pool size.
	assert.NotEqual(t, w1, w2)
}

func TestDailyWord_IsReachable(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)
	w, err := g.DailyWord(99)
	require.NoError(t, err)
	assert.True(t, g.IsReachable(w))
	assert.NotEqual(t, "poop", w, "must not return the target word")
}

func TestDailyWord_EmptyPool(t *testing.T) {
	wordSet := map[string]struct{}{"poop": {}}
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)
	_, err = g.DailyWord(0)
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/words/... -run TestDailyWord -v
```

Expected: compile error -- `g.DailyWord undefined`.

- [ ] **Step 3: Implement `DailyWord`**

Add to `internal/words/graph.go` (after the existing `StartWord` method):

```go
// DailyWord picks a reachable non-target word deterministically from seed.
// The pool is sorted before selection so map iteration order doesn't affect the result.
func (g *Graph) DailyWord(seed int64) (string, error) {
	reachable := make([]string, 0, len(g.dist))
	for w := range g.dist {
		if w != g.target {
			reachable = append(reachable, w)
		}
	}
	sort.Strings(reachable)
	if len(reachable) == 0 {
		return "", fmt.Errorf("no reachable words for daily selection")
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0))
	return reachable[rng.IntN(len(reachable))], nil
}
```

Also add `"fmt"` to the import block in `graph.go` (it currently only imports `"fmt"`, `"math/rand/v2"`, and `"sort"` -- double-check and add if missing).

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/words/... -run TestDailyWord -v
```

Expected: all 4 tests PASS.

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add Graph.DailyWord for deterministic daily word selection"
jj new
```

---

### Task 2: `game` package -- `Config.StartWord`, `DailyDifficulty`, `DailySeed`, `DailyStartWord`

**Files:**
- Modify: `internal/game/model.go`
- Modify: `internal/game/model_test.go`

- [ ] **Step 1: Write failing tests**

Add to `internal/game/model_test.go`:

```go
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
	// "sole" exists in the real word set but cannot reach "poop".
	cfg := Config{
		TargetWord: "poop",
		WordLen:    4,
		Difficulty: words.Easy,
		StartWord:  "sole",
	}
	_, err := New(cfg, rng)
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/game/... -run "TestDailySeed|TestDailyStartWord|TestNew_WithStartWord" -v
```

Expected: compile error -- `DailySeed`, `DailyStartWord` undefined; `Config` has no field `StartWord`.

- [ ] **Step 3: Implement**

Replace `internal/game/model.go` with:

```go
package game

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/jameynakama/gopoop/internal/words"
)

// Config holds all parameters that define a game session.
type Config struct {
	TargetWord string
	WordLen    int
	Difficulty words.Difficulty
	StartWord  string // if non-empty, used directly; random selection is skipped
}

// DailyDifficulty is the sentinel difficulty value stored in daily game records.
const DailyDifficulty words.Difficulty = "daily"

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

// DailySeed returns the deterministic seed for the given word length and today's local date.
// Word length is included so the three lengths yield distinct seeds on the same day.
func DailySeed(wordLen int) int64 {
	t := time.Now()
	y, m, d := t.Date()
	return int64(y)*10000 + int64(m)*100 + int64(d) + int64(wordLen)
}

// DailyStartWord builds the graph for wordLen and picks the start word deterministically from seed.
func DailyStartWord(wordLen int, seed int64) (string, error) {
	target, ok := DefaultTargets[wordLen]
	if !ok {
		return "", fmt.Errorf("no default target for word length %d", wordLen)
	}
	wordSet, err := words.Load(wordLen)
	if err != nil {
		return "", fmt.Errorf("load words: %w", err)
	}
	g, err := words.BuildGraph(wordSet, target)
	if err != nil {
		return "", fmt.Errorf("build graph: %w", err)
	}
	return g.DailyWord(seed)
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

	var start string
	if cfg.StartWord != "" {
		if !g.IsReachable(cfg.StartWord) {
			return nil, fmt.Errorf("start word %q cannot reach %q", cfg.StartWord, cfg.TargetWord)
		}
		start = cfg.StartWord
	} else {
		start, err = g.StartWord(cfg.Difficulty, rng)
		if err != nil {
			return nil, fmt.Errorf("pick start word: %w", err)
		}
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
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/game/... -run "TestDailySeed|TestDailyStartWord|TestNew_WithStartWord" -v
```

Expected: all 8 tests PASS.

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add Config.StartWord, DailySeed, DailyStartWord to game package"
jj new
```

---

### Task 3: `stats` package -- `DailyCompletion`, `DailyKey`, methods, streaks

**Files:**
- Modify: `internal/stats/model.go`
- Modify: `internal/stats/model_test.go`

- [ ] **Step 1: Write failing tests**

Add to `internal/stats/model_test.go`:

```go
func TestDailyKey_Format(t *testing.T) {
	t.Run("Should format as YYYY-MM-DD-N", func(t *testing.T) {
		key := DailyKey(time.Date(2026, 6, 17, 0, 0, 0, 0, time.UTC), 4)
		assert.Equal(t, "2026-06-17-4", key)
	})
}

func TestHasPlayedDaily(t *testing.T) {
	s := &Stats{}
	key := "2026-06-17-4"
	assert.False(t, s.HasPlayedDaily(key))
	s.AddDailyGame(key, record(8, 5), []string{"bark", "bork", "pork", "poop"})
	assert.True(t, s.HasPlayedDaily(key))
}

func TestGetDailyCompletion(t *testing.T) {
	s := &Stats{}
	key := "2026-06-17-4"
	_, ok := s.GetDailyCompletion(key)
	assert.False(t, ok)

	path := []string{"bark", "bork", "poop"}
	s.AddDailyGame(key, record(8, 5), path)
	c, ok := s.GetDailyCompletion(key)
	assert.True(t, ok)
	assert.Equal(t, 8, c.Turns)
	assert.Equal(t, 5, c.MinTurns)
	assert.Equal(t, path, c.Path)
}

func TestAddDailyGame_UpdatesBothHistoryAndCompletions(t *testing.T) {
	s := &Stats{}
	key := "2026-06-17-4"
	r := record(8, 5)
	r.Start = "bark"
	r.Target = "poop"
	r.WordLen = 4
	s.AddDailyGame(key, r, []string{"bark", "poop"})

	assert.Equal(t, 1, s.GamesPlayed)
	assert.Len(t, s.History, 1)
	assert.True(t, s.HasPlayedDaily(key))
	c, _ := s.GetDailyCompletion(key)
	assert.Equal(t, "bark", c.Start)
	assert.Equal(t, "poop", c.Target)
}

func TestDailyGamesPlayed(t *testing.T) {
	s := &Stats{}
	assert.Equal(t, 0, s.DailyGamesPlayed())
	s.AddDailyGame("2026-06-17-4", record(5, 5), nil)
	assert.Equal(t, 1, s.DailyGamesPlayed())
	s.AddDailyGame("2026-06-17-5", record(8, 4), nil)
	assert.Equal(t, 2, s.DailyGamesPlayed())
}

func TestDailyPerfectGames(t *testing.T) {
	s := &Stats{}
	s.AddDailyGame("2026-06-17-4", record(5, 5), nil) // perfect
	s.AddDailyGame("2026-06-17-5", record(8, 4), nil) // not perfect
	assert.Equal(t, 1, s.DailyPerfectGames())
}

func TestDailyStreak_Empty(t *testing.T) {
	s := &Stats{}
	assert.Equal(t, 0, s.DailyStreak())
}

func TestDailyStreak_ConsecutiveDays(t *testing.T) {
	s := &Stats{}
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	s.DailyCompletions = map[string]DailyCompletion{
		today + "-4":     {},
		yesterday + "-4": {},
	}
	assert.Equal(t, 2, s.DailyStreak())
}

func TestDailyStreak_OnlyYesterday(t *testing.T) {
	s := &Stats{}
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	s.DailyCompletions = map[string]DailyCompletion{
		yesterday + "-4": {},
	}
	assert.Equal(t, 1, s.DailyStreak())
}

func TestDailyStreak_GapBreaksStreak(t *testing.T) {
	s := &Stats{}
	today := time.Now().Format("2006-01-02")
	twoDaysAgo := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	// today played but yesterday skipped
	s.DailyCompletions = map[string]DailyCompletion{
		today + "-4":      {},
		twoDaysAgo + "-4": {},
	}
	assert.Equal(t, 1, s.DailyStreak())
}

func TestBestDailyStreak_Empty(t *testing.T) {
	s := &Stats{}
	assert.Equal(t, 0, s.BestDailyStreak())
}

func TestBestDailyStreak_LongestRun(t *testing.T) {
	s := &Stats{}
	s.DailyCompletions = map[string]DailyCompletion{
		"2026-06-10-4": {},
		"2026-06-11-4": {},
		"2026-06-12-4": {},
		"2026-06-20-4": {},
		"2026-06-21-4": {},
	}
	assert.Equal(t, 3, s.BestDailyStreak())
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/stats/... -run "TestDailyKey|TestHasPlayedDaily|TestGetDailyCompletion|TestAddDailyGame|TestDailyGamesPlayed|TestDailyPerfectGames|TestDailyStreak|TestBestDailyStreak" -v
```

Expected: compile error -- `DailyKey`, `DailyCompletion`, `HasPlayedDaily` etc. undefined.

- [ ] **Step 3: Implement**

Replace `internal/stats/model.go` with:

```go
package stats

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Difficulty string

// GameRecord is a single completed game entry.
type GameRecord struct {
	Date       time.Time  `json:"date"`
	Start      string     `json:"start"`
	Target     string     `json:"target"`
	WordLen    int        `json:"word_len"`
	Difficulty Difficulty `json:"difficulty"`
	Turns      int        `json:"turns"`
	MinTurns   int        `json:"min_turns"`
}

// DailyCompletion stores a completed daily puzzle for replay and streak tracking.
type DailyCompletion struct {
	Turns    int      `json:"turns"`
	MinTurns int      `json:"min_turns"`
	Start    string   `json:"start"`
	Target   string   `json:"target"`
	Path     []string `json:"path"` // stored so Share can render the emoji grid
}

// Stats holds the persistent data written to stats.json.
// Aggregates are derived from History at read time.
type Stats struct {
	GamesPlayed      int                        `json:"games_played"`
	TotalTurns       int                        `json:"total_turns"`
	PerfectGames     int                        `json:"perfect_games"`
	History          []GameRecord               `json:"history"`
	DailyCompletions map[string]DailyCompletion `json:"daily_completions,omitempty"`
}

// DailyKey returns the map key for a given time and word length.
// Format: "YYYY-MM-DD-N" (e.g. "2026-06-17-4").
func DailyKey(t time.Time, wordLen int) string {
	return fmt.Sprintf("%s-%d", t.Format("2006-01-02"), wordLen)
}

func (s *Stats) AverageTurns() float64 {
	if s.GamesPlayed == 0 {
		return 0
	}
	return float64(s.TotalTurns) / float64(s.GamesPlayed)
}

func (s *Stats) AverageDiff() float64 {
	if len(s.History) == 0 {
		return 0
	}
	total := 0
	for _, r := range s.History {
		total += r.Turns - r.MinTurns
	}
	return float64(total) / float64(len(s.History))
}

// WorstGame returns the GameRecord with the highest (Turns - MinTurns), or nil.
func (s *Stats) WorstGame() *GameRecord {
	if len(s.History) == 0 {
		return nil
	}
	worst := &s.History[0]
	for i := range s.History[1:] {
		r := &s.History[i+1]
		if (r.Turns - r.MinTurns) > (worst.Turns - worst.MinTurns) {
			worst = r
		}
	}
	return worst
}

// AddGame appends a completed game and updates aggregated counters.
func (s *Stats) AddGame(r GameRecord) {
	s.History = append(s.History, r)
	s.GamesPlayed++
	s.TotalTurns += r.Turns
	if r.Turns == r.MinTurns {
		s.PerfectGames++
	}
}

// HasPlayedDaily reports whether the daily for the given key has been completed.
func (s *Stats) HasPlayedDaily(key string) bool {
	_, ok := s.DailyCompletions[key]
	return ok
}

// GetDailyCompletion returns the stored completion for key, or false if not found.
func (s *Stats) GetDailyCompletion(key string) (DailyCompletion, bool) {
	c, ok := s.DailyCompletions[key]
	return c, ok
}

// AddDailyGame saves a daily completion: it calls AddGame (updates History and
// aggregate counters) and stores the completion for replay lookups.
func (s *Stats) AddDailyGame(key string, r GameRecord, path []string) {
	s.AddGame(r)
	if s.DailyCompletions == nil {
		s.DailyCompletions = make(map[string]DailyCompletion)
	}
	s.DailyCompletions[key] = DailyCompletion{
		Turns:    r.Turns,
		MinTurns: r.MinTurns,
		Start:    r.Start,
		Target:   r.Target,
		Path:     path,
	}
}

// DailyGamesPlayed returns the total number of distinct daily puzzles completed.
func (s *Stats) DailyGamesPlayed() int {
	return len(s.DailyCompletions)
}

// DailyPerfectGames returns the count of daily completions where Turns == MinTurns.
func (s *Stats) DailyPerfectGames() int {
	count := 0
	for _, c := range s.DailyCompletions {
		if c.Turns == c.MinTurns {
			count++
		}
	}
	return count
}

// DailyStreak returns the current consecutive-day streak ending today or yesterday.
func (s *Stats) DailyStreak() int {
	dates := s.dailyDates()
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	var start string
	switch {
	case dates[today]:
		start = today
	case dates[yesterday]:
		start = yesterday
	default:
		return 0
	}

	streak := 0
	d, _ := time.Parse("2006-01-02", start)
	for dates[d.Format("2006-01-02")] {
		streak++
		d = d.AddDate(0, 0, -1)
	}
	return streak
}

// BestDailyStreak returns the longest consecutive-day run ever recorded.
func (s *Stats) BestDailyStreak() int {
	dates := s.dailyDates()
	if len(dates) == 0 {
		return 0
	}
	sorted := make([]string, 0, len(dates))
	for d := range dates {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)

	best, cur := 1, 1
	for i := 1; i < len(sorted); i++ {
		prev, _ := time.Parse("2006-01-02", sorted[i-1])
		curr, _ := time.Parse("2006-01-02", sorted[i])
		if curr.Sub(prev) == 24*time.Hour {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 1
		}
	}
	return best
}

// dailyDates returns the set of unique calendar dates that appear in DailyCompletions.
// Keys have format "YYYY-MM-DD-N"; the date is extracted by trimming after the last "-".
func (s *Stats) dailyDates() map[string]bool {
	dates := make(map[string]bool)
	for k := range s.DailyCompletions {
		if i := strings.LastIndex(k, "-"); i > 0 {
			dates[k[:i]] = true
		}
	}
	return dates
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/stats/... -v
```

Expected: all tests PASS (existing + new).

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add DailyCompletion, DailyKey, and streak methods to stats package"
jj new
```

---

### Task 4: `resultModel` read-only mode

**Files:**
- Modify: `internal/ui/result.go`
- Modify: `internal/ui/result_test.go`

Read-only mode is used when showing a previously-completed daily. Menu items "Play Again" and "Stats" are hidden; only "Back to Menu" (`resultTitle`) and "Share" are shown. Additionally, when `Difficulty` is `"daily"`, Play Again falls back to Medium to avoid a missing-bucket error.

- [ ] **Step 1: Write failing tests**

Add to `internal/ui/result_test.go`:

```go
func newReadOnlyResult() resultModel {
	r := stats.GameRecord{
		Date:       time.Date(2026, 6, 17, 0, 0, 0, 0, time.UTC),
		Start:      "bark",
		Target:     "poop",
		WordLen:    4,
		Difficulty: "daily",
		Turns:      8,
		MinTurns:   5,
	}
	m := newResultModel(r, []string{"bark", "bork", "poop"}, 80, 24)
	m.readOnly = true
	return m
}

func TestResultModel_ReadOnly_ViewHidesPlayAgain(t *testing.T) {
	m := newReadOnlyResult()
	v := m.View()
	assert.NotContains(t, v, "Play Again")
	assert.Contains(t, v, "Back to Menu")
	assert.Contains(t, v, "Share")
}

func TestResultModel_ReadOnly_CursorNavOnlyTitleAndShare(t *testing.T) {
	m := newReadOnlyResult()
	assert.Equal(t, resultTitle, m.cursor)
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor)
	m, _ = pressResultKey(m, tea.KeyDown)
	assert.Equal(t, resultShare, m.cursor) // clamped
	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultTitle, m.cursor)
	m, _ = pressResultKey(m, tea.KeyUp)
	assert.Equal(t, resultTitle, m.cursor) // clamped
}

func TestResultModel_ReadOnly_BackToMenu(t *testing.T) {
	m := newReadOnlyResult()
	m.cursor = resultTitle
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok)
}

func TestResultModel_ReadOnly_ShareWorks(t *testing.T) {
	m := newReadOnlyResult()
	m.cursor = resultShare
	m, _ = pressResultKey(m, tea.KeyEnter)
	assert.True(t, m.sharing)
}

func TestResultModel_DailyDifficultyPlayAgainFallsBackToMedium(t *testing.T) {
	r := stats.GameRecord{
		Start:      "bark",
		Target:     "poop",
		WordLen:    4,
		Difficulty: "daily",
		Turns:      8,
		MinTurns:   5,
	}
	m := newResultModel(r, nil, 80, 24)
	m.cursor = resultPlayAgain
	_, cmd := pressResultKey(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	sm, ok := msg.(startGameMsg)
	require.True(t, ok)
	assert.Equal(t, "medium", string(sm.cfg.Difficulty))
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestResultModel_ReadOnly|TestResultModel_DailyDifficulty" -v
```

Expected: compile error on `m.readOnly`.

- [ ] **Step 3: Implement**

In `internal/ui/result.go`, make these changes:

**3a.** Add `readOnly bool` to `resultModel`:
```go
type resultModel struct {
	record   stats.GameRecord
	path     []string
	cursor   resultMenuItem
	sharing  bool
	readOnly bool
	width    int
	height   int
}
```

**3b.** Update `Update` -- when `readOnly`, restrict navigation and hide Play Again / Stats. Replace the cursor up/down cases:

```go
case "up", "k":
	if m.readOnly {
		if m.cursor > resultTitle {
			m.cursor = resultTitle
		}
	} else {
		if m.cursor > resultPlayAgain {
			m.cursor--
		}
	}
case "down", "j":
	if m.readOnly {
		if m.cursor < resultShare {
			m.cursor = resultShare
		}
	} else {
		if m.cursor < resultShare {
			m.cursor++
		}
	}
```

**3c.** Initialize cursor to `resultTitle` when `readOnly` is true. Since `readOnly` is set after construction via `m.readOnly = true`, we need to ensure the cursor is set at the same time. Update the caller in Task 7 to set both: `m.result.readOnly = true; m.result.cursor = resultTitle`. Document this expectation here -- Task 7 is responsible.

**3d.** Update `activate()` -- add fallback for daily Play Again and ensure readOnly only routes to Title/Share:

```go
func (m resultModel) activate() tea.Cmd {
	switch m.cursor {
	case resultPlayAgain:
		diff := words.Difficulty(m.record.Difficulty)
		if diff == DailyDifficulty || diff == "" {
			diff = words.Medium
		}
		cfg := game.Config{
			TargetWord: m.record.Target,
			WordLen:    m.record.WordLen,
			Difficulty: diff,
		}
		return func() tea.Msg { return startGameMsg{cfg} }
	case resultTitle:
		return func() tea.Msg { return switchToTitleMsg{} }
	case resultStats:
		return func() tea.Msg { return switchToStatsMsg{} }
	}
	return nil
}
```

Where `DailyDifficulty` must be referenced from `words` (since result.go already imports words). Add the constant reference -- use `words.Difficulty("daily")` directly since `game.DailyDifficulty` would require importing game into result.go, creating a cycle. Instead, compare the string directly:

```go
case resultPlayAgain:
	diff := words.Difficulty(m.record.Difficulty)
	if diff == "daily" || diff == "" {
		diff = words.Medium
	}
	cfg := game.Config{
		TargetWord: m.record.Target,
		WordLen:    m.record.WordLen,
		Difficulty: diff,
	}
	return func() tea.Msg { return startGameMsg{cfg} }
```

**3e.** Update `View()` -- when `readOnly`, show "Back to Menu" instead of "Play Again" and hide "Stats":

```go
func (m resultModel) View() string {
	// ... (existing sharing check and style setup remain unchanged) ...

	var menuItems []string
	if m.readOnly {
		menuItems = []string{"", "Back to Menu", "", "Share"} // indices match resultMenuItem iota
	} else {
		menuItems = []string{"Play Again", "Title", "Stats", "Share"}
	}
	for i, label := range menuItems {
		if label == "" {
			continue // skip hidden items in readOnly mode
		}
		if resultMenuItem(i) == m.cursor {
			out.WriteString(cursor.Render("❯") + " " + label + "\n")
		} else {
			out.WriteString(dim.Render("  "+label) + "\n")
		}
	}
	// ... (hint bar remains unchanged) ...
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestResultModel" -v
```

Expected: all result tests PASS.

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add readOnly mode to resultModel for daily replay"
jj new
```

---

### Task 5: `gameModel` daily key propagation

**Files:**
- Modify: `internal/ui/game.go`
- Modify: `internal/ui/game_test.go`

The game model needs to carry the `dailyKey` (empty for normal games) so it can include it in `switchToResultMsg` when the game ends. This lets `AppModel` know whether to save as a daily.

- [ ] **Step 1: Write failing tests**

Add to `internal/ui/game_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestGameModel_WinEmitsDailyKey|TestGameModel_NormalWinHasNoDailyKey" -v
```

Expected: compile error -- `newGameModel` doesn't accept 4 args; `switchToResultMsg` has no `dailyKey` field.

- [ ] **Step 3: Update `app.go` messages**

In `internal/ui/app.go`, update two message structs:

```go
// switchToGameMsg carries a ready-to-play state to the game screen.
type switchToGameMsg struct {
	state    *game.State
	dailyKey string // empty for normal games
}

// switchToResultMsg carries completed game data to the result screen.
type switchToResultMsg struct {
	record   stats.GameRecord
	path     []string
	dailyKey string // empty for normal games
}
```

- [ ] **Step 4: Update `game.go`**

**4a.** Add `dailyKey string` to `gameModel`:

```go
type gameModel struct {
	state    *game.State
	input    textinput.Model
	viewport viewport.Model
	errMsg   string
	dailyKey string
	width    int
	height   int
}
```

**4b.** Update `newGameModel` to accept and store `dailyKey`:

```go
func newGameModel(state *game.State, width, height int, dailyKey string) gameModel {
	cw := contentW(width)
	ti := textinput.New()
	ti.Placeholder = fmt.Sprintf("enter a %d-letter word", state.Config.WordLen)
	ti.CharLimit = state.Config.WordLen
	ti.Width = cw - 2
	ti.Focus()

	vp := viewport.New(cw, viewportHeight(height))
	vp.SetContent(renderChain(state))
	vp.GotoBottom()

	return gameModel{
		state:    state,
		input:    ti,
		viewport: vp,
		dailyKey: dailyKey,
		width:    width,
		height:   height,
	}
}
```

**4c.** Update `handleSubmit` to include `dailyKey` in the result message:

```go
return m, func() tea.Msg {
	return switchToResultMsg{record: record, path: path, dailyKey: m.dailyKey}
}
```

- [ ] **Step 5: Fix all callers of `newGameModel` and `switchToGameMsg`**

In `internal/ui/app.go`, update the `switchToGameMsg` handler:

```go
case switchToGameMsg:
	m.loading = false
	m.title.targetErr = ""
	m.current = screenGame
	m.game = newGameModel(msg.state, m.width, m.height, msg.dailyKey)
	return m, m.game.Init()
```

In `internal/ui/game_test.go`, update `newTestGameModel` and the existing `TestGameModel_WinEmitsSwitchToResult`:

```go
func newTestGameModel(t *testing.T) gameModel {
	t.Helper()
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)
	return newGameModel(state, 80, 24, "")
}

func TestGameModel_WinEmitsSwitchToResult(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 0))
	cfg := game.DefaultConfig()
	state, err := game.New(cfg, rng)
	require.NoError(t, err)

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
```

In `internal/ui/app_test.go`, update `TestAppModel_SwitchToGame` and `TestAppModel_View_Game`:

```go
func TestAppModel_SwitchToGame(t *testing.T) {
	m := newTestApp(t)
	rng := rand.New(rand.NewPCG(42, 0))
	state, err := game.New(game.DefaultConfig(), rng)
	require.NoError(t, err)

	m = update(m, switchToGameMsg{state: state, dailyKey: ""})
	assert.Equal(t, screenGame, m.current)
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
```

- [ ] **Step 6: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestGameModel" -v
```

Expected: all game model tests PASS.

- [ ] **Step 7: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 8: Commit**

```bash
jj describe -m "Propagate dailyKey through gameModel to switchToResultMsg"
jj new
```

---

### Task 6: `titleModel` daily menu item

**Files:**
- Modify: `internal/ui/title.go`
- Modify: `internal/ui/title_test.go`

Adds `menuDaily` between `menuHowToPlay` and `menuQuit`. Arrow keys on the Daily row cycle word length (not difficulty). `dailyStatus map[int]bool` is set by `AppModel` to show completion indicators.

- [ ] **Step 1: Write failing tests**

Add/update `internal/ui/title_test.go`:

First update the existing cursor tests (they break because `menuQuit` shifts from 3 → 4):

```go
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
```

Then add new tests:

```go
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
	m, _ = pressSpecial(m, tea.KeyRight)
	assert.Equal(t, 0, m.dailyWordLenIdx) // not changed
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestTitleModel_CursorDown|TestTitleModel_CursorUp|TestTitleModel_View_ShowsDaily|TestTitleModel_Daily|TestTitleModel_EnterOnDaily" -v
```

Expected: compile error -- `menuDaily`, `dailyWordLenIdx`, `dailyStatus`, `startDailyMsg`, `viewDailyReplayMsg` undefined.

- [ ] **Step 3: Add new message types to `app.go`**

In `internal/ui/app.go`, add after the existing message type definitions:

```go
// startDailyMsg requests a new daily game for the given word length.
type startDailyMsg struct{ wordLen int }

// viewDailyReplayMsg requests the read-only result for an already-completed daily.
type viewDailyReplayMsg struct{ wordLen int }
```

- [ ] **Step 4: Update `title.go`**

**4a.** Add `menuDaily` to the iota (between `menuHowToPlay` and `menuQuit`):

```go
const (
	menuPlay menuItem = iota
	menuStats
	menuHowToPlay
	menuDaily
	menuQuit
)
```

**4b.** Add `dailyWordLenIdx int` and `dailyStatus map[int]bool` to `titleModel`:

```go
type titleModel struct {
	cursor         menuItem
	difficulty     words.Difficulty
	wordLenIdx     int
	dailyWordLenIdx int
	dailyStatus    map[int]bool
	targetInput    textinput.Model
	editTarget     bool
	targetErr      string
	version        string
	width          int
	height         int
}
```

**4c.** Update `Update` -- add left/right handling for `menuDaily`:

```go
case "left", "h":
	if m.cursor == menuPlay {
		m.difficulty = prevDifficulty(m.difficulty)
	} else if m.cursor == menuDaily {
		if m.dailyWordLenIdx > 0 {
			m.dailyWordLenIdx--
		}
	}
case "right", "l":
	if m.cursor == menuPlay {
		m.difficulty = nextDifficulty(m.difficulty)
	} else if m.cursor == menuDaily {
		if m.dailyWordLenIdx < len(game.SupportedWordLengths)-1 {
			m.dailyWordLenIdx++
		}
	}
```

**4d.** Add `case menuDaily` to `activate()`:

```go
case menuDaily:
	wl := game.SupportedWordLengths[m.dailyWordLenIdx]
	if m.dailyStatus[wl] {
		return func() tea.Msg { return viewDailyReplayMsg{wordLen: wl} }
	}
	return func() tea.Msg { return startDailyMsg{wordLen: wl} }
```

**4e.** Add `renderDailyOptions` method and update `View`:

```go
func (m titleModel) renderDailyOptions(accent, dim lipgloss.Style) string {
	wl := game.SupportedWordLengths[m.dailyWordLenIdx]
	lenStr := fmt.Sprintf("← [%d] →", wl)
	var status string
	if m.dailyStatus[wl] {
		status = " ✓"
	}
	if m.cursor == menuDaily {
		return accent.Render(lenStr) + status
	}
	return dim.Render(lenStr) + status
}
```

Update `entries` in `View`:

```go
entries := []entry{
	{"Play", "  " + m.renderPlayOptions(accent, dim)},
	{"Stats", ""},
	{"How to Play", ""},
	{"Daily", "  " + m.renderDailyOptions(accent, dim)},
	{"Quit", ""},
}
```

- [ ] **Step 5: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestTitleModel" -v
```

Expected: all title model tests PASS.

- [ ] **Step 6: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 7: Commit**

```bash
jj describe -m "Add Daily menu item to title screen"
jj new
```

---

### Task 7: `AppModel` daily flow

**Files:**
- Modify: `internal/ui/app.go`
- Modify: `internal/ui/app_test.go`

This task wires everything together: handles `startDailyMsg` and `viewDailyReplayMsg`, tags daily saves, and refreshes `dailyStatus` on the title whenever returning to it.

- [ ] **Step 1: Write failing tests**

Add to `internal/ui/app_test.go`:

```go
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
```

Also add a necessary import to `app_test.go`:
```go
import (
	// existing imports ...
	"time"
	"github.com/jameynakama/gopoop/internal/stats"
)
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestAppModel_StartDailyMsg|TestAppModel_ViewDailyReplay|TestAppModel_SwitchToResult_Daily|TestAppModel_SwitchToResult_NoDailyKey|TestAppModel_SwitchToTitle_Refreshes" -v
```

Expected: compile errors on `startDailyMsg`, `viewDailyReplayMsg` (handlers not yet implemented).

- [ ] **Step 3: Implement in `app.go`**

**3a.** Add imports `"time"` to `app.go`. The `words` package is NOT needed (we use `game.DailyDifficulty`).

**3b.** Add `dailyCompletionStatus` helper at package level:

```go
func dailyCompletionStatus(st *stats.Stats) map[int]bool {
	status := make(map[int]bool, len(game.SupportedWordLengths))
	today := time.Now()
	for _, wl := range game.SupportedWordLengths {
		status[wl] = st.HasPlayedDaily(stats.DailyKey(today, wl))
	}
	return status
}
```

**3c.** Update `New()` to initialise `dailyStatus`:

```go
func New(store *stats.Store, rng *rand.Rand, version string) (*AppModel, error) {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	title := newTitleModel()
	title.version = version

	if st, _ := store.Load(); st != nil {
		title.dailyStatus = dailyCompletionStatus(st)
	} else {
		title.dailyStatus = make(map[int]bool)
	}

	return &AppModel{
		current: screenTitle,
		title:   title,
		spinner: sp,
		store:   store,
		rng:     rng,
	}, nil
}
```

**3d.** Update `switchToResultMsg` handler to branch on `dailyKey`:

```go
case switchToResultMsg:
	st, _ := m.store.Load()
	if st == nil {
		st = &stats.Stats{}
	}
	if msg.dailyKey != "" {
		st.AddDailyGame(msg.dailyKey, msg.record, msg.path)
		m.title.dailyStatus = dailyCompletionStatus(st)
	} else {
		st.AddGame(msg.record)
	}
	_ = m.store.Save(st)
	m.current = screenResult
	m.result = newResultModel(msg.record, msg.path, m.width, m.height)
	return m, nil
```

**3e.** Update `switchToTitleMsg` handler to refresh `dailyStatus`:

```go
case switchToTitleMsg:
	m.current = screenTitle
	if st, _ := m.store.Load(); st != nil {
		m.title.dailyStatus = dailyCompletionStatus(st)
	}
	return m, nil
```

**3f.** Add `startDailyMsg` handler (after `startGameMsg` handler):

```go
case startDailyMsg:
	wl := msg.wordLen
	rng := m.rng
	m.loading = true
	return m, tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			seed := game.DailySeed(wl)
			start, err := game.DailyStartWord(wl, seed)
			if err != nil {
				return gameErrMsg{err}
			}
			cfg := game.Config{
				TargetWord: game.DefaultTargets[wl],
				WordLen:    wl,
				Difficulty: game.DailyDifficulty,
				StartWord:  start,
			}
			state, err := game.New(cfg, rng)
			if err != nil {
				return gameErrMsg{err}
			}
			key := stats.DailyKey(time.Now(), wl)
			return switchToGameMsg{state: state, dailyKey: key}
		},
	)
```

**3g.** Add `viewDailyReplayMsg` handler (after `switchToHowToPlayMsg` handler):

```go
case viewDailyReplayMsg:
	st, _ := m.store.Load()
	if st == nil {
		st = &stats.Stats{}
	}
	key := stats.DailyKey(time.Now(), msg.wordLen)
	completion, ok := st.GetDailyCompletion(key)
	if !ok {
		m.current = screenTitle
		return m, nil
	}
	record := stats.GameRecord{
		Date:       time.Now().UTC(),
		Start:      completion.Start,
		Target:     completion.Target,
		WordLen:    msg.wordLen,
		Difficulty: "daily",
		Turns:      completion.Turns,
		MinTurns:   completion.MinTurns,
	}
	m.current = screenResult
	m.result = newResultModel(record, completion.Path, m.width, m.height)
	m.result.readOnly = true
	m.result.cursor = resultTitle
	return m, nil
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestAppModel_StartDailyMsg|TestAppModel_ViewDailyReplay|TestAppModel_SwitchToResult_Daily|TestAppModel_SwitchToResult_NoDailyKey|TestAppModel_SwitchToTitle_Refreshes" -v
```

Expected: all new tests PASS.

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Wire daily challenge flow in AppModel"
jj new
```

---

### Task 8: `statsModel` daily section

**Files:**
- Modify: `internal/ui/stats.go`
- Modify: `internal/ui/stats_test.go`

Adds a "Daily" summary section to the stats screen, shown only when at least one daily has been played.

- [ ] **Step 1: Write failing tests**

Add to `internal/ui/stats_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestStatsModel_View_Daily" -v
```

Expected: `TestStatsModel_View_DailySection` FAIL (no "Streak" in view); `TestStatsModel_View_NoDailySectionWhenEmpty` PASS.

- [ ] **Step 3: Implement**

In `internal/ui/stats.go`, update `View()` to add the daily section after the main stats block and before the viewport:

```go
func (m statsModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	var out strings.Builder
	out.WriteString(accent.Render("Stats") + "\n\n")
	fmt.Fprintf(&out, "  Games played:   %d\n", m.st.GamesPlayed)
	fmt.Fprintf(&out, "  Average turns:  %.1f\n", m.st.AverageTurns())
	fmt.Fprintf(&out, "  Average diff:   +%.1f\n", m.st.AverageDiff())
	fmt.Fprintf(&out, "  Perfect games:  %d\n", m.st.PerfectGames)

	if w := m.st.WorstGame(); w != nil {
		fmt.Fprintf(&out, "  Worst game:     %s→%s (+%d turns)\n",
			w.Start, w.Target, w.Turns-w.MinTurns)
	}

	if m.st.DailyGamesPlayed() > 0 {
		out.WriteString("\n")
		out.WriteString(accent.Render("  Daily") + "\n")
		fmt.Fprintf(&out, "  Games: %d  Streak: %d days  Best: %d days  Perfect: %d\n",
			m.st.DailyGamesPlayed(),
			m.st.DailyStreak(),
			m.st.BestDailyStreak(),
			m.st.DailyPerfectGames(),
		)
	}

	out.WriteString("\n")
	out.WriteString(m.viewport.View())
	out.WriteString("\n" + dim.Render("↑↓ scroll  esc/q: back"))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Top, out.String())
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestStatsModel" -v
```

Expected: all stats model tests PASS.

- [ ] **Step 5: Run full suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add daily challenge stats section to stats screen"
jj new
```

---

### Task 9: Push

- [ ] **Step 1: Verify the full diff**

```bash
jj diff --git -r @--..@-
```

Expected: changes across `words/graph.go`, `game/model.go`, `stats/model.go`, `ui/result.go`, `ui/game.go`, `ui/title.go`, `ui/app.go`, `ui/stats.go`, and their test files. No unintended files.

- [ ] **Step 2: Run the full test suite one final time**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 3: Push to main**

```bash
jj bookmark set main -r @-
jj git push
```

Expected: `main` bookmark moves forward and pushes cleanly.
