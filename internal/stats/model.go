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
