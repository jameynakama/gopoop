package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func record(turns, minTurns int) GameRecord {
	return GameRecord{
		Date:     time.Now(),
		Start:    "test",
		Target:   "poop",
		WordLen:  4,
		Turns:    turns,
		MinTurns: minTurns,
	}
}

func TestAverageTurns_Empty(t *testing.T) {
	s := &Stats{}
	assert.Equal(t, 0.0, s.AverageTurns())
}

func TestAverageTurns_SingleGame(t *testing.T) {
	s := &Stats{}
	s.AddGame(record(10, 5))
	assert.Equal(t, 10.0, s.AverageTurns())
}

func TestAverageTurns_MultipleGames(t *testing.T) {
	s := &Stats{}
	s.AddGame(record(10, 5))
	s.AddGame(record(20, 8))
	assert.Equal(t, 15.0, s.AverageTurns())
}

func TestAverageDiff_Empty(t *testing.T) {
	s := &Stats{}
	assert.Equal(t, 0.0, s.AverageDiff())
}

func TestAverageDiff_MultipleGames(t *testing.T) {
	s := &Stats{}
	s.AddGame(record(10, 5)) // diff=5
	s.AddGame(record(8, 4))  // diff=4
	assert.Equal(t, 4.5, s.AverageDiff())
}

func TestWorstGame_Empty(t *testing.T) {
	s := &Stats{}
	assert.Nil(t, s.WorstGame())
}

func TestWorstGame_ReturnsHighestDiff(t *testing.T) {
	s := &Stats{}
	s.AddGame(record(5, 3))  // diff=2
	s.AddGame(record(12, 4)) // diff=8 -- worst
	s.AddGame(record(7, 5))  // diff=2
	worst := s.WorstGame()
	assert.NotNil(t, worst)
	assert.Equal(t, 12, worst.Turns)
	assert.Equal(t, 4, worst.MinTurns)
}

func TestAddGame_UpdatesCounts(t *testing.T) {
	s := &Stats{}
	s.AddGame(record(5, 5)) // perfect
	s.AddGame(record(8, 5)) // not perfect
	assert.Equal(t, 2, s.GamesPlayed)
	assert.Equal(t, 13, s.TotalTurns)
	assert.Equal(t, 1, s.PerfectGames)
}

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
