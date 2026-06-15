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
