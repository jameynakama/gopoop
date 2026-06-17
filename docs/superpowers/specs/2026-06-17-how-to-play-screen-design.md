# How to Play Screen Design

**Date:** 2026-06-17
**Status:** Approved

## Goal

Add a "How to Play" menu item to the title screen that opens a static help screen explaining the rules, showing an example chain to "poop", and listing in-game controls.

## Menu Order

```
❯ Play  ← [Medium] →  [ [4] ]  target: poop
  Stats
  How to Play
  Quit
```

`menuHowToPlay` is added as a new `menuItem` constant between `menuStats` and `menuQuit`. The cursor up/down clamp and the `entries` slice in `View` both get the new item.

## New Screen

- New constant: `screenHowToPlay` in `app.go`
- New message: `switchToHowToPlayMsg` in `app.go` (same pattern as `switchToStatsMsg`)
- New file: `internal/ui/howtoplay.go` containing `howToPlayModel`
- `AppModel` gets a `howToPlay howToPlayModel` field
- `AppModel.Update` and `AppModel.View` get a `screenHowToPlay` case

`howToPlayModel` is stateless (no data to load) -- it only needs `width` and `height` fields. No `Init` needed.

## Content

```
[logo]

How to Play

Change one letter at a time to reach the target word.
Every intermediate word must be a real word.
There's no move limit -- the fun is in the journey.

Example (target: poop):

  loop → loon → moon → moor → poor → poop

Controls:
  ↑↓ / jk   navigate    ←→ / hl   difficulty
  [ / ]      word length    t      set target
  enter      confirm    q / esc    back / quit
```

Styled consistently with the rest of the title screen: logo in accent (pink), section headers bold, example chain highlighted, controls in the existing `renderHint` dimmed style.

## Navigation

From the how-to-play screen: `q`, `esc`, or `enter` all send `switchToTitleMsg{}` to return to the title screen.

## Files Changed

| Action | Path |
|---|---|
| Create | `internal/ui/howtoplay.go` |
| Modify | `internal/ui/title.go` |
| Modify | `internal/ui/app.go` |
