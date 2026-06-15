package stats

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_MissingFile(t *testing.T) {
	dir := t.TempDir()
	s := NewWithPath(filepath.Join(dir, "stats.json"))
	st, err := s.Load()
	require.NoError(t, err)
	assert.Equal(t, 0, st.GamesPlayed)
	assert.Empty(t, st.History)
}

func TestSaveAndLoad_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewWithPath(filepath.Join(dir, "stats.json"))

	original := &Stats{}
	original.AddGame(GameRecord{
		Date:       time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		Start:      "bark",
		Target:     "poop",
		WordLen:    4,
		Difficulty: "medium",
		Turns:      12,
		MinTurns:   5,
	})

	require.NoError(t, s.Save(original))

	loaded, err := s.Load()
	require.NoError(t, err)
	assert.Equal(t, original.GamesPlayed, loaded.GamesPlayed)
	assert.Equal(t, original.TotalTurns, loaded.TotalTurns)
	assert.Equal(t, original.PerfectGames, loaded.PerfectGames)
	assert.Len(t, loaded.History, 1)
	assert.Equal(t, "bark", loaded.History[0].Start)
	assert.Equal(t, 12, loaded.History[0].Turns)
}

func TestLoad_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stats.json")
	require.NoError(t, os.WriteFile(path, []byte("not json {{{"), 0o644))

	s := NewWithPath(path)
	_, err := s.Load()
	assert.Error(t, err)
}

func TestNew_CreatesDirectory(t *testing.T) {
	// Override UserConfigDir by checking that New() doesn't fail in CI.
	// We can't easily override os.UserConfigDir, so just verify it succeeds.
	_, err := New()
	assert.NoError(t, err)
}

func TestSave_AtomicWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stats.json")
	s := NewWithPath(path)

	require.NoError(t, s.Save(&Stats{}))

	// .tmp file must not exist after a successful save (it was renamed).
	_, err := os.Stat(path + ".tmp")
	assert.True(t, os.IsNotExist(err), ".tmp file should not exist after successful save")

	// Final file must exist.
	_, err = os.Stat(path)
	require.NoError(t, err)
}
