# How to Play Screen Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a "How to Play" screen accessible from the title menu that explains the rules and shows an example chain.

**Architecture:** A new stateless `howToPlayModel` in its own file follows the existing Bubble Tea screen pattern. `app.go` gains a new screen constant, message type, model field, and Update/View cases. `title.go` gets a new `menuHowToPlay` item inserted between Stats and Quit.

**Tech Stack:** Go, Bubble Tea, Lip Gloss

---

## File Map

| Action | Path |
|---|---|
| Create | `internal/ui/howtoplay.go` |
| Create | `internal/ui/howtoplay_test.go` |
| Modify | `internal/ui/app.go` |
| Modify | `internal/ui/app_test.go` |
| Modify | `internal/ui/title.go` |
| Modify | `internal/ui/title_test.go` |

---

### Task 1: Create `howToPlayModel`

**Files:**
- Create: `internal/ui/howtoplay.go`
- Create: `internal/ui/howtoplay_test.go`

- [ ] **Step 1: Write failing tests**

Create `internal/ui/howtoplay_test.go`:

```go
package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHowToPlayModel_Init(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestHowToPlayModel_EscReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_QReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_EnterReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_CtrlCQuits(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok, "expected tea.QuitMsg, got %T", msg)
}

func TestHowToPlayModel_View(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	v := m.View()
	assert.Contains(t, v, "How to Play")
	assert.Contains(t, v, "one letter at a time")
	assert.Contains(t, v, "loop")
	assert.Contains(t, v, "poop")
}

func TestHowToPlayModel_UnhandledKeyNoOp(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	assert.Nil(t, cmd)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run TestHowToPlay -v
```

Expected: compile error -- `newHowToPlayModel undefined`.

- [ ] **Step 3: Implement `howtoplay.go`**

Create `internal/ui/howtoplay.go`:

```go
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type howToPlayModel struct {
	width  int
	height int
}

func newHowToPlayModel(width, height int) howToPlayModel {
	return howToPlayModel{width: width, height: height}
}

func (m howToPlayModel) Init() tea.Cmd { return nil }

func (m howToPlayModel) Update(msg tea.Msg) (howToPlayModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "enter":
			return m, func() tea.Msg { return switchToTitleMsg{} }
		case "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m howToPlayModel) View() string {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	blue := lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)

	k := blue.Render
	var sb strings.Builder
	sb.WriteString(accent.Render(logo) + "\n\n")
	sb.WriteString(accent.Render("How to Play") + "\n\n")
	sb.WriteString("Change one letter at a time to reach the target word.\n")
	sb.WriteString("Every intermediate word must be a real word.\n")
	sb.WriteString("There's no move limit -- the fun is in the journey.\n\n")
	sb.WriteString(dim.Render("Example (target: poop):") + "\n\n")
	sb.WriteString("  " + blue.Render("loop → loon → moon → moor → poor → poop") + "\n\n")
	sb.WriteString(renderHint(dim,
		k("enter")+dim.Render("/")+k("q")+dim.Render("/")+k("esc"), "back to menu",
	))
	return place(m.width, m.height, lipgloss.Center, lipgloss.Center, sb.String())
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run TestHowToPlay -v
```

Expected: all 7 tests PASS.

- [ ] **Step 5: Run full test suite to confirm nothing broke**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add howToPlayModel"
jj new
```

---

### Task 2: Wire `howToPlayModel` into `app.go`

**Files:**
- Modify: `internal/ui/app.go`
- Modify: `internal/ui/app_test.go`

- [ ] **Step 1: Write failing tests**

Add to `internal/ui/app_test.go` (append after the last test):

```go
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run TestAppModel_SwitchToHowToPlay -v
go test ./internal/ui/... -run TestAppModel_View_HowToPlay -v
```

Expected: compile error -- `switchToHowToPlayMsg undefined`, `screenHowToPlay undefined`.

- [ ] **Step 3: Update `app.go`**

**3a.** Add `screenHowToPlay` to the screen constants block (currently at lines 14-21 of `app.go`):

```go
const (
	screenTitle screen = iota
	screenGame
	screenResult
	screenStats
	screenHowToPlay
)
```

**3b.** Add the message type after `switchToTitleMsg` in the messages block:

```go
// switchToHowToPlayMsg requests the how-to-play screen.
type switchToHowToPlayMsg struct{}
```

**3c.** Add `howToPlay howToPlayModel` field to `AppModel`:

```go
type AppModel struct {
	current   screen
	title     titleModel
	game      gameModel
	result    resultModel
	stats     statsModel
	howToPlay howToPlayModel
	store     *stats.Store
	rng       *rand.Rand
	spinner   spinner.Model
	loading   bool
	width     int
	height    int
}
```

**3d.** Add `m.howToPlay.width, m.howToPlay.height = msg.Width, msg.Height` to the `WindowSizeMsg` case, alongside the other model size updates:

```go
case tea.WindowSizeMsg:
	m.width, m.height = msg.Width, msg.Height
	m.title.width, m.title.height = msg.Width, msg.Height
	m.game.width, m.game.height = msg.Width, msg.Height
	m.result.width, m.result.height = msg.Width, msg.Height
	m.stats.width, m.stats.height = msg.Width, msg.Height
	m.howToPlay.width, m.howToPlay.height = msg.Width, msg.Height
	if m.current == screenGame {
		m.game = m.game.resize(msg.Width, msg.Height)
	}
	if m.current == screenStats {
		m.stats = m.stats.resize(msg.Width, msg.Height)
	}
	return m, nil
```

**3e.** Add a case to the message switch in `Update`, after the `switchToTitleMsg` case:

```go
case switchToHowToPlayMsg:
	m.current = screenHowToPlay
	m.howToPlay = newHowToPlayModel(m.width, m.height)
	return m, nil
```

**3f.** Add a case to the screen dispatch switch at the bottom of `Update`:

```go
case screenHowToPlay:
	newHTP, cmd := m.howToPlay.Update(msg)
	m.howToPlay = newHTP
	return m, cmd
```

**3g.** Add a case to `View`:

```go
case screenHowToPlay:
	return m.howToPlay.View()
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestAppModel_SwitchToHowToPlay|TestAppModel_View_HowToPlay" -v
```

Expected: both PASS.

- [ ] **Step 5: Run full test suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Wire howToPlayModel into AppModel"
jj new
```

---

### Task 3: Add `menuHowToPlay` to `title.go`

**Files:**
- Modify: `internal/ui/title.go`
- Modify: `internal/ui/title_test.go`

- [ ] **Step 1: Update existing tests and add new ones**

In `internal/ui/title_test.go`, make these changes:

**Update `TestTitleModel_CursorDown`** -- insert the extra step through `menuHowToPlay`:

```go
func TestTitleModel_CursorDown(t *testing.T) {
	m := newTitleModel()
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuStats, m.cursor)
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuHowToPlay, m.cursor)
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuQuit, m.cursor)
	// Can't go past Quit.
	m, _ = pressSpecial(m, tea.KeyDown)
	assert.Equal(t, menuQuit, m.cursor)
}
```

**Update `TestTitleModel_CursorUp`** -- going up from Quit now lands on `menuHowToPlay` first:

```go
func TestTitleModel_CursorUp(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuQuit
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

**Update `TestTitleModel_View`** -- add check for "How to Play":

```go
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
```

**Add `TestTitleModel_EnterOnHowToPlay`** after `TestTitleModel_EnterOnStats`:

```go
func TestTitleModel_EnterOnHowToPlay(t *testing.T) {
	m := newTitleModel()
	m.cursor = menuHowToPlay
	_, cmd := pressSpecial(m, tea.KeyEnter)
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToHowToPlayMsg)
	assert.True(t, ok, "expected switchToHowToPlayMsg, got %T", msg)
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/ui/... -run "TestTitleModel_CursorDown|TestTitleModel_CursorUp|TestTitleModel_View$|TestTitleModel_EnterOnHowToPlay" -v
```

Expected: compile error -- `menuHowToPlay undefined`.

- [ ] **Step 3: Update `title.go`**

**3a.** Add `menuHowToPlay` to the `menuItem` constants (between `menuStats` and `menuQuit`):

```go
const (
	menuPlay menuItem = iota
	menuStats
	menuHowToPlay
	menuQuit
)
```

**3b.** Add `{"How to Play", ""}` to the `entries` slice in `View`, between Stats and Quit:

```go
entries := []entry{
	{"Play", "  " + m.renderPlayOptions(accent, dim)},
	{"Stats", ""},
	{"How to Play", ""},
	{"Quit", ""},
}
```

**3c.** Add `case menuHowToPlay` to `activate()`, between Stats and Quit:

```go
func (m titleModel) activate() tea.Cmd {
	switch m.cursor {
	case menuPlay:
		target := m.targetWord()
		cfg := game.Config{
			TargetWord: target,
			WordLen:    len(target),
			Difficulty: m.difficulty,
		}
		return func() tea.Msg { return startGameMsg{cfg} }
	case menuStats:
		return func() tea.Msg { return switchToStatsMsg{} }
	case menuHowToPlay:
		return func() tea.Msg { return switchToHowToPlayMsg{} }
	case menuQuit:
		return tea.Quit
	}
	return nil
}
```

No changes needed to the cursor up/down logic -- it already uses `menuPlay` as the floor and `menuQuit` as the ceiling, which still work correctly now that `menuQuit` is 3.

- [ ] **Step 4: Run tests to confirm they pass**

```bash
go test ./internal/ui/... -run "TestTitleModel_CursorDown|TestTitleModel_CursorUp|TestTitleModel_View$|TestTitleModel_EnterOnHowToPlay" -v
```

Expected: all PASS.

- [ ] **Step 5: Run full test suite**

```bash
go test ./...
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
jj describe -m "Add How to Play menu item and screen"
jj new
```

---

### Task 4: Push

- [ ] **Step 1: Verify the full diff**

```bash
jj diff --git -r @--..@-
```

Expected: changes across `howtoplay.go`, `howtoplay_test.go`, `app.go`, `app_test.go`, `title.go`, `title_test.go`. No unintended files.

- [ ] **Step 2: Push to main**

```bash
jj bookmark set main -r @-
jj git push
```

Expected: `main` bookmark moves forward and pushes cleanly.
