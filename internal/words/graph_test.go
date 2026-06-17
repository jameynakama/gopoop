package words

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// miniSet is a tiny hand-crafted word set for deterministic graph tests.
// Reachability from "poop":
//   poop -> pool -> poll -> pull -> bull -> bill -> bile -> ...
//   sole is disconnected from poop (no path)
func miniSet() map[string]struct{} {
	words := []string{"poop", "pool", "poll", "pull", "bull", "bill", "fill", "film", "sole"}
	m := make(map[string]struct{}, len(words))
	for _, w := range words {
		m[w] = struct{}{}
	}
	return m
}

func TestIsNeighbour(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"poop", "pool", true},
		{"poop", "poll", false}, // two letters differ
		{"poop", "poop", false}, // same word
		{"pool", "poll", true},
		{"bull", "bill", true},
		{"fill", "film", true},
		{"poop", "sole", false},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, isNeighbour(tc.a, tc.b), "%q vs %q", tc.a, tc.b)
	}
}

func TestBuildGraph_ErrorOnMissingTarget(t *testing.T) {
	_, err := BuildGraph(miniSet(), "xxxx")
	assert.Error(t, err)
}

func TestBuildGraph_DistanceCorrectness(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	assert.Equal(t, 0, g.Distance("poop"))
	assert.Equal(t, 1, g.Distance("pool"))
	assert.Equal(t, 2, g.Distance("poll"))
	assert.Equal(t, 3, g.Distance("pull"))
	assert.Equal(t, 4, g.Distance("bull"))
	assert.Equal(t, 5, g.Distance("bill"))
	assert.Equal(t, 6, g.Distance("fill"))
	assert.Equal(t, 7, g.Distance("film"))
}

func TestBuildGraph_ReachabilityExclusion(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	assert.False(t, g.IsReachable("sole"), "sole should be unreachable from poop")
	assert.Equal(t, -1, g.Distance("sole"))
}

func TestBuildGraph_BucketCoverage(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	// Every reachable non-target word must appear in exactly one bucket.
	counted := make(map[string]int)
	for _, d := range []Difficulty{Easy, Medium, Hard} {
		for _, w := range g.buckets[d] {
			counted[w]++
		}
	}
	for w := range g.dist {
		if w == "poop" {
			continue
		}
		if g.IsReachable(w) {
			assert.Equal(t, 1, counted[w], "word %q appears in wrong number of buckets", w)
		}
	}
}

func TestBuildGraph_UnreachableNotInBuckets(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	for _, d := range []Difficulty{Easy, Medium, Hard} {
		for _, w := range g.buckets[d] {
			assert.NotEqual(t, "sole", w, "unreachable word 'sole' should not be in any bucket")
		}
	}
}

func TestStartWord_ReturnsFromBucket(t *testing.T) {
	wordSet, err := Load(4)
	require.NoError(t, err)
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)

	rng := rand.New(rand.NewPCG(42, 0))
	for _, d := range []Difficulty{Easy, Medium, Hard} {
		w, err := g.StartWord(d, rng)
		require.NoError(t, err)
		assert.True(t, slices.Contains(g.buckets[d], w), "StartWord(%s) returned %q which is not in the bucket", d, w)
	}
}

func TestIsValidStep(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	assert.True(t, g.IsValidStep("poop", "pool"))
	assert.False(t, g.IsValidStep("poop", "poll")) // two letters differ
	assert.False(t, g.IsValidStep("poop", "xxxx")) // not in word set
	assert.False(t, g.IsValidStep("poop", "poop")) // same word
}

func TestBuildGraph_PoopReachableInRealWordSet(t *testing.T) {
	wordSet, err := Load(4)
	require.NoError(t, err)
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)

	assert.True(t, len(g.buckets[Easy]) > 0)
	assert.True(t, len(g.buckets[Medium]) > 0)
	assert.True(t, len(g.buckets[Hard]) > 0)
}

func TestNeighbours(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)

	nbs := g.Neighbours("poop")
	assert.Contains(t, nbs, "pool")
}

func TestStartWord_ErrorOnEmptyBucket(t *testing.T) {
	// Use a graph with only the target word so all buckets are empty.
	wordSet := map[string]struct{}{"poop": {}}
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)

	rng := rand.New(rand.NewPCG(0, 0))
	_, err = g.StartWord(Easy, rng)
	assert.Error(t, err)
}

func TestDailyWord_Deterministic(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)
	w1, err := g.DailyWord(12345)
	require.NoError(t, err)
	w2, err := g.DailyWord(12345)
	require.NoError(t, err)
	assert.Equal(t, w1, w2, "same seed must return same word")
}

func TestDailyWord_DifferentSeeds(t *testing.T) {
	// Use the real word set so the pool is large enough to make collision unlikely.
	wordSet, err := Load(4)
	require.NoError(t, err)
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)
	w1, err := g.DailyWord(1)
	require.NoError(t, err)
	w2, err := g.DailyWord(2)
	require.NoError(t, err)
	// Not strictly guaranteed but true for any reasonable pool size.
	assert.NotEqual(t, w1, w2)
}

func TestDailyWord_IsReachable(t *testing.T) {
	g, err := BuildGraph(miniSet(), "poop")
	require.NoError(t, err)
	w, err := g.DailyWord(99)
	require.NoError(t, err)
	assert.True(t, g.IsReachable(w))
	assert.NotEqual(t, "poop", w, "must not return the target word")
}

func TestDailyWord_EmptyPool(t *testing.T) {
	wordSet := map[string]struct{}{"poop": {}}
	g, err := BuildGraph(wordSet, "poop")
	require.NoError(t, err)
	_, err = g.DailyWord(0)
	assert.Error(t, err)
}
