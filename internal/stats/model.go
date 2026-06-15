package stats

import "time"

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

// Stats holds the persistent data written to stats.json.
// Aggregates are derived from History at read time.
type Stats struct {
	GamesPlayed  int          `json:"games_played"`
	TotalTurns   int          `json:"total_turns"`
	PerfectGames int          `json:"perfect_games"`
	History      []GameRecord `json:"history"`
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
