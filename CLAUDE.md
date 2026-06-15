# go poop

A terminal word-chain puzzle game. Start from a random word, reach the target word
(default: "poop") by changing one letter at a time. Every intermediate step must be
a real word. No move limit -- the joy is in a 45-step walk of shame.

## Tech stack

- **Language:** Go
- **TUI:** Bubble Tea + Lip Gloss + Bubbles (Charm ecosystem)
- **Stats:** JSON file in OS user data dir (`os.UserConfigDir()`)
- **Word list:** embedded via `//go:embed` (SOWPODS filtered by word length)

## Project structure

```
cmd/gopoop/main.go
internal/
  words/
    loader.go       -- load + filter embedded word list by length
    graph.go        -- build adjacency graph, BFS reachability + shortest path
  game/
    model.go        -- game state: path so far, start word, min turns, config
  stats/
    model.go        -- data structures
    store.go        -- read/write JSON to OS user data dir
  ui/
    app.go          -- root Bubble Tea model, screen switching
    title.go        -- title screen (logo, menu, difficulty selector)
    game.go         -- game screen
    result.go       -- end-of-game summary screen
    stats.go        -- stats screen
assets/
  words4.txt        -- SOWPODS 4-letter words (embedded)
  words5.txt        -- SOWPODS 5-letter words (embedded)
  -- add more lengths as needed
```

## Core design: GameConfig

All game behaviour derives from a single config struct. Never hardcode "poop" or 4.

```go
type GameConfig struct {
    TargetWord string  // default "poop"
    WordLen    int     // default 4
}
```

When `GameConfig` changes, rebuild the word graph. Everything else (reachability,
min turns, difficulty buckets) falls out of the graph automatically.

## Word graph

At startup (or on config change):

1. Load the embedded word list for `WordLen`
2. Build adjacency map: word → neighbours (words differing by exactly 1 letter)
3. BFS outward from `TargetWord` to compute:
   - **Reachability:** drop any word that can't reach the target
   - **Shortest path distance:** stored per word, used for min_turns and difficulty
4. Bucket reachable words into Easy / Medium / Hard by percentile thirds of the
   distance distribution (percentile-based so it stays meaningful for any target/length)

## Screens

### Title

```
 ██████╗  ██████╗     ██████╗  ██████╗  ██████╗ ██████╗
██╔════╝ ██╔═══██╗   ██╔══██╗██╔═══██╗██╔═══██╗██╔══██╗
██║  ███╗██║   ██║   ██████╔╝██║   ██║██║   ██║██████╔╝
██║   ██║██║   ██║   ██╔═══╝ ██║   ██║██║   ██║██╔═══╝
╚██████╔╝╚██████╔╝   ██║     ╚██████╔╝╚██████╔╝██║
 ╚═════╝  ╚═════╝    ╚═╝      ╚═════╝  ╚═════╝ ╚═╝

❯ Play  ← [Medium] →
  Stats
  Quit
```

Left/right arrows on Play cycle through Easy / Medium / Hard difficulty.

### Game

- Chain of words so far, scrollable, current word highlighted
- Input field at bottom
- Live turn counter and min_turns shown
- Inline errors for invalid input (not a word / must change exactly one letter) --
  invalid guesses do NOT count as turns

### Result (end of game)

Shows: turns taken, min possible, diff (+N). Options: Play Again / Title / Stats.

### Stats

- Games played, average turns, average diff from optimal
- Perfect games (turns == min_turns)
- Worst game (highest diff)
- Recent game history list

## Stats JSON schema

Stored at `<UserConfigDir>/gopoop/stats.json`.

```json
{
  "games_played": 42,
  "total_turns": 892,
  "perfect_games": 7,
  "history": [
    {
      "date": "2026-06-15T14:23:00Z",
      "start": "bark",
      "target": "poop",
      "word_len": 4,
      "difficulty": "medium",
      "turns": 12,
      "min_turns": 5
    }
  ]
}
```

Averages and worst game are derived at read time. `target` and `word_len` are stored
so stats can eventually be filtered/grouped by game mode.

## Key decisions

- **Percentile difficulty buckets:** fixed thresholds break for longer words or
  non-default targets. Recalculate buckets whenever `GameConfig` changes.
- **BFS from target, not from each start:** one BFS from `TargetWord` gives shortest
  distance for every reachable word in O(V+E). Much cheaper than per-word BFS.
- **Embedded word list:** self-contained binary, no filesystem path assumptions.
- **Invalid guesses don't count as turns:** consistent with the original game's feel.
