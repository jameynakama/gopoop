# Daily Challenge Design

**Date:** 2026-06-17
**Status:** Approved

## Goal

Add a Daily Challenge mode: one seeded puzzle per word length per calendar day, deterministically derived from the local date. No network required. Completions lock out replays and feed into both normal and daily-specific stats. A read-only result replay (with Share) is shown when the user tries to replay a completed daily.

---

## Title Screen

`menuDaily` is added between `menuHowToPlay` and `menuQuit`. Cursor up/down works as before (named constants remain the floor/ceiling).

```
  Play     ← [Medium] →  [ [4] ]  target: poop
  Stats
  How to Play
❯ Daily    ← [4] → ✓
  Quit
```

- **←/→** on the Daily row cycles `dailyWordLenIdx` through `game.SupportedWordLengths` (4, 5, 6). This is separate from Play's `wordLenIdx`.
- **✓** appears after the length selector when today's daily for the currently displayed length is already complete.
- **enter** on Daily:
  - Not yet played → start game (seeded, no difficulty bucket).
  - Already played → navigate to read-only result screen showing the stored result.
- `titleModel` gains `dailyWordLenIdx int` and `dailyStatus map[int]bool` (populated by `AppModel` from the store whenever the title screen is shown).

---

## Seeding

All seeding is in the `game` package.

```go
// DailySeed returns the deterministic seed for a given word length and today's local date.
func DailySeed(wordLen int) int64 {
    t := time.Now()
    y, m, d := t.Date()
    return int64(y)*10000 + int64(m)*100 + int64(d) + int64(wordLen)
}
```

Word length is added to the date component so the three lengths produce distinct words on the same day.

```go
// DailyStartWord builds the graph for wordLen, sorts all reachable words,
// and picks one deterministically using seed.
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
```

`words.Graph` gains:

```go
// DailyWord picks a reachable non-target word deterministically from seed.
func (g *Graph) DailyWord(seed int64) (string, error) {
    reachable := make([]string, 0, len(g.dist))
    for w := range g.dist {
        if w != g.target {
            reachable = append(reachable, w)
        }
    }
    sort.Strings(reachable) // required: map iteration order is random
    if len(reachable) == 0 {
        return "", fmt.Errorf("no reachable words")
    }
    rng := rand.New(rand.NewPCG(uint64(seed), 0))
    return reachable[rng.IntN(len(reachable))], nil
}
```

---

## game.Config: StartWord field

Daily games pre-select the start word before calling `game.New()`, bypassing the normal difficulty-bucket random selection.

```go
type Config struct {
    TargetWord string
    WordLen    int
    Difficulty words.Difficulty
    StartWord  string // if non-empty, used directly; random selection skipped
}
```

`game.New()` is updated: if `cfg.StartWord != ""`, validate it is reachable in the graph and use it directly; otherwise call `g.StartWord(cfg.Difficulty, rng)` as before.

Daily games are configured with `Difficulty: words.Difficulty("daily")`. This value flows through to `stats.GameRecord.Difficulty` so history entries are tagged automatically.

---

## Stats

### New types in `internal/stats/model.go`

```go
type DailyCompletion struct {
    Turns    int      `json:"turns"`
    MinTurns int      `json:"min_turns"`
    Start    string   `json:"start"`
    Target   string   `json:"target"`
    Path     []string `json:"path"` // stored so Share can render the emoji grid
}
```

`Stats` gains:

```go
DailyCompletions map[string]DailyCompletion `json:"daily_completions,omitempty"`
```

Key format: `"YYYY-MM-DD-N"` where N is the word length (e.g. `"2026-06-17-4"`).

### New package-level function

```go
// DailyKey returns the map key for a given time and word length.
func DailyKey(t time.Time, wordLen int) string {
    return fmt.Sprintf("%s-%d", t.Format("2006-01-02"), wordLen)
}
```

### New methods on `*Stats`

```go
func (s *Stats) HasPlayedDaily(key string) bool
func (s *Stats) GetDailyCompletion(key string) (DailyCompletion, bool)
// AddDailyGame calls AddGame (increments aggregates + history) AND stores the completion.
func (s *Stats) AddDailyGame(key string, r GameRecord, path []string)
func (s *Stats) DailyGamesPlayed() int  // len(DailyCompletions)
func (s *Stats) DailyPerfectGames() int // completions where Turns == MinTurns
func (s *Stats) DailyStreak() int       // consecutive days ending today-or-yesterday
func (s *Stats) BestDailyStreak() int   // longest consecutive-day run ever
```

Streak helpers extract unique date strings from keys (split on last `-`), sort them, and walk backwards or forward to count runs.

`AddDailyGame` initialises `DailyCompletions` lazily (nil map guard).

---

## App messages and flow

### New messages in `internal/ui/app.go`

```go
// startDailyMsg requests a new daily game for the given word length.
type startDailyMsg struct{ wordLen int }

// viewDailyReplayMsg requests the read-only result for a completed daily.
type viewDailyReplayMsg struct{ wordLen int }
```

### Modified messages

`switchToGameMsg` gains `dailyKey string` (empty for normal games):
```go
type switchToGameMsg struct {
    state    *game.State
    dailyKey string
}
```

`switchToResultMsg` gains `dailyKey string`:
```go
type switchToResultMsg struct {
    record   stats.GameRecord
    path     []string
    dailyKey string
}
```

`gameModel` gains `dailyKey string`; `newGameModel()` gains a `dailyKey string` parameter. `handleSubmit()` includes it in `switchToResultMsg`.

### AppModel.Update handlers

**`startDailyMsg`:** Sets `m.loading = true`, fires async goroutine that calls `game.DailyStartWord(msg.wordLen, game.DailySeed(msg.wordLen))`, builds `game.Config` with `StartWord` and `Difficulty: "daily"`, calls `game.New(cfg, m.rng)`, returns `switchToGameMsg{state, dailyKey}`.

**`viewDailyReplayMsg`:** Loads stats, looks up the completion, builds a `stats.GameRecord` from the stored fields, constructs `newResultModel(record, completion.Path, m.width, m.height)` with `readOnly: true`, sets `m.current = screenResult`.

**`switchToResultMsg`:** If `msg.dailyKey != ""`, call `st.AddDailyGame(msg.dailyKey, msg.record, msg.path)` instead of `st.AddGame(msg.record)`. Either way, update `m.title.dailyStatus` after saving (refresh all word lengths for today against the newly saved stats).

**`switchToTitleMsg`:** After setting `m.current = screenTitle`, load stats and refresh `m.title.dailyStatus` for today's completions across all word lengths.

**`AppModel.New()`:** Initialise `title.dailyStatus` from the store at startup.

---

## resultModel: read-only mode

`resultModel` gains `readOnly bool`. When true:

- Menu items shown: "Back to Menu" (maps to `resultTitle` action) and "Share".
- `resultPlayAgain` and `resultStats` are skipped in navigation and rendering.
- Cursor initialises to `resultTitle` (first visible item in readOnly mode).
- `activate()` maps `resultTitle` → `switchToTitleMsg{}` (same as normal; label change is cosmetic).
- Share works identically: `tea.ExitAltScreen`, render `buildShareText()`, any key returns.

---

## Stats screen: daily section

`statsModel.View()` gains a Daily section rendered above the history viewport:

```
  Daily
  Games: N  Streak: N days  Best: N days  Perfect: N
```

Rendered only if `s.st.DailyGamesPlayed() > 0`.

In `renderHistory`, daily entries already display `[daily]` in the difficulty bracket -- no change needed.

---

## Files changed

| Action | Path |
|--------|------|
| Modify | `internal/words/graph.go` -- add `DailyWord` |
| Modify | `internal/words/graph_test.go` |
| Modify | `internal/game/model.go` -- `Config.StartWord`, `DailySeed`, `DailyStartWord`, update `New` |
| Modify | `internal/game/model_test.go` |
| Modify | `internal/stats/model.go` -- `DailyCompletion`, `DailyKey`, new methods |
| Modify | `internal/stats/model_test.go` |
| Modify | `internal/ui/app.go` -- new messages, daily key propagation, status refresh |
| Modify | `internal/ui/app_test.go` |
| Modify | `internal/ui/title.go` -- `menuDaily`, `dailyWordLenIdx`, `dailyStatus` |
| Modify | `internal/ui/title_test.go` |
| Modify | `internal/ui/result.go` -- `readOnly bool` |
| Modify | `internal/ui/result_test.go` |
| Modify | `internal/ui/stats.go` -- daily summary section |
| Modify | `internal/ui/stats_test.go` |
| Modify | `internal/ui/game.go` -- `dailyKey` field, propagate to result msg |
| Modify | `internal/ui/game_test.go` |
