package ui

import (
	"math/rand/v2"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jameynakama/gopoop/internal/game"
	"github.com/jameynakama/gopoop/internal/stats"
)

type screen int

const (
	screenTitle screen = iota
	screenGame
	screenResult
	screenStats
	screenHowToPlay
)

// startGameMsg requests a new game with the given config.
// AppModel handles this by building the graph in a goroutine.
type startGameMsg struct{ cfg game.Config }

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

// switchToStatsMsg requests the stats screen.
type switchToStatsMsg struct{}

// switchToTitleMsg requests the title screen.
type switchToTitleMsg struct{}

// switchToHowToPlayMsg requests the how-to-play screen.
type switchToHowToPlayMsg struct{}

// gameErrMsg carries an error from async game creation.
type gameErrMsg struct{ err error }

// startDailyMsg requests a new daily game for the given word length.
type startDailyMsg struct{ wordLen int }

// viewDailyReplayMsg requests the read-only result for an already-completed daily.
type viewDailyReplayMsg struct{ wordLen int }

// AppModel is the root Bubble Tea model.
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

// New constructs the root AppModel.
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

func (m AppModel) Init() tea.Cmd {
	return nil
}

// contentW caps content at 80 cols so wide terminals get a centred panel.
func contentW(termW int) int {
	const max = 80
	if termW <= 0 {
		return max
	}
	return min(termW, max)
}

// place centres s inside a termW×termH box; no-ops if dimensions are unset.
func place(termW, termH int, hPos, vPos lipgloss.Position, s string) string {
	if termW <= 0 || termH <= 0 {
		return s
	}
	return lipgloss.Place(termW, termH, hPos, vPos, s)
}

// dailyCompletionStatus returns a map of word length → whether today's daily has been played.
func dailyCompletionStatus(st *stats.Stats) map[int]bool {
	status := make(map[int]bool, len(game.SupportedWordLengths))
	today := time.Now()
	for _, wl := range game.SupportedWordLengths {
		status[wl] = st.HasPlayedDaily(stats.DailyKey(today, wl))
	}
	return status
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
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

	case startGameMsg:
		cfg := msg.cfg
		rng := m.rng
		m.loading = true
		return m, tea.Batch(
			m.spinner.Tick,
			func() tea.Msg {
				state, err := game.New(cfg, rng)
				if err != nil {
					return gameErrMsg{err}
				}
				return switchToGameMsg{state: state}
			},
		)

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

	case switchToGameMsg:
		m.loading = false
		m.title.targetErr = ""
		m.current = screenGame
		m.game = newGameModel(msg.state, m.width, m.height, msg.dailyKey)
		return m, m.game.Init()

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

	case switchToStatsMsg:
		st, _ := m.store.Load()
		if st == nil {
			st = &stats.Stats{}
		}
		m.current = screenStats
		m.stats = newStatsModel(st, m.width, m.height)
		return m, nil

	case switchToTitleMsg:
		m.current = screenTitle
		if st, _ := m.store.Load(); st != nil {
			m.title.dailyStatus = dailyCompletionStatus(st)
		}
		return m, nil

	case switchToHowToPlayMsg:
		m.current = screenHowToPlay
		m.howToPlay = newHowToPlayModel(m.width, m.height)
		return m, nil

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
		m.result = newReadOnlyResultModel(record, completion.Path, m.width, m.height)
		return m, nil

	case gameErrMsg:
		m.loading = false
		m.current = screenTitle
		m.title.targetErr = "no path exists to that word -- try another"
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	switch m.current {
	case screenTitle:
		newTitle, cmd := m.title.Update(msg)
		m.title = newTitle
		return m, cmd
	case screenGame:
		newGame, cmd := m.game.Update(msg)
		m.game = newGame
		return m, cmd
	case screenResult:
		newResult, cmd := m.result.Update(msg)
		m.result = newResult
		return m, cmd
	case screenStats:
		newStats, cmd := m.stats.Update(msg)
		m.stats = newStats
		return m, cmd
	case screenHowToPlay:
		newHTP, cmd := m.howToPlay.Update(msg)
		m.howToPlay = newHTP
		return m, cmd
	}
	return m, nil
}

func (m AppModel) View() string {
	switch m.current {
	case screenTitle:
		if m.loading {
			return m.title.ViewLoading(m.spinner.View())
		}
		return m.title.View()
	case screenGame:
		return m.game.View()
	case screenResult:
		return m.result.View()
	case screenStats:
		return m.stats.View()
	case screenHowToPlay:
		return m.howToPlay.View()
	}
	return ""
}
