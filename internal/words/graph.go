package words

import (
	"fmt"
	"math/rand/v2"
	"sort"
)

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

// Graph is the word adjacency graph with BFS-derived metadata.
// Built once per target word; reused for the entire game session.
type Graph struct {
	adjacency map[string][]string
	dist      map[string]int // BFS distance to target; absent = unreachable
	buckets   map[Difficulty][]string
	wordSet   map[string]struct{}
	target    string
}

// BuildGraph constructs the word graph for wordSet and target.
// Uses wildcard-bucket adjacency (O(N*L)) then a single BFS from target.
func BuildGraph(wordSet map[string]struct{}, target string) (*Graph, error) {
	if _, ok := wordSet[target]; !ok {
		return nil, fmt.Errorf("target word %q not in word set", target)
	}

	adjacency := buildAdjacency(wordSet)
	dist := bfsFromTarget(target, adjacency)
	buckets := buildBuckets(dist, target)

	return &Graph{
		adjacency: adjacency,
		dist:      dist,
		buckets:   buckets,
		wordSet:   wordSet,
		target:    target,
	}, nil
}

// buildAdjacency builds the adjacency map in O(N*L) using wildcard patterns.
func buildAdjacency(wordSet map[string]struct{}) map[string][]string {
	// pattern -> list of words that match it
	patterns := make(map[string][]string)
	for w := range wordSet {
		for i := range len(w) {
			pat := w[:i] + "_" + w[i+1:]
			patterns[pat] = append(patterns[pat], w)
		}
	}

	adjacency := make(map[string][]string, len(wordSet))
	seen := make(map[[2]string]struct{})
	for _, group := range patterns {
		for i, a := range group {
			for _, b := range group[i+1:] {
				key := [2]string{a, b}
				if _, already := seen[key]; already {
					continue
				}
				seen[key] = struct{}{}
				adjacency[a] = append(adjacency[a], b)
				adjacency[b] = append(adjacency[b], a)
			}
		}
	}
	return adjacency
}

// bfsFromTarget runs BFS outward from target and returns distance map.
func bfsFromTarget(target string, adjacency map[string][]string) map[string]int {
	dist := map[string]int{target: 0}
	queue := []string{target}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, nb := range adjacency[curr] {
			if _, visited := dist[nb]; !visited {
				dist[nb] = dist[curr] + 1
				queue = append(queue, nb)
			}
		}
	}
	return dist
}

// buildBuckets splits reachable non-target words into percentile thirds.
func buildBuckets(dist map[string]int, target string) map[Difficulty][]string {
	type wordDist struct {
		word string
		d    int
	}
	var candidates []wordDist
	for w, d := range dist {
		if w != target {
			candidates = append(candidates, wordDist{w, d})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].d < candidates[j].d
	})

	n := len(candidates)
	easy := candidates[:n/3]
	medium := candidates[n/3 : 2*n/3]
	hard := candidates[2*n/3:]

	toSlice := func(wds []wordDist) []string {
		s := make([]string, len(wds))
		for i, wd := range wds {
			s[i] = wd.word
		}
		return s
	}
	return map[Difficulty][]string{
		Easy:   toSlice(easy),
		Medium: toSlice(medium),
		Hard:   toSlice(hard),
	}
}

// StartWord selects a random word from the given difficulty bucket.
func (g *Graph) StartWord(d Difficulty, rng *rand.Rand) (string, error) {
	bucket := g.buckets[d]
	if len(bucket) == 0 {
		return "", fmt.Errorf("no words in %s bucket", d)
	}
	return bucket[rng.IntN(len(bucket))], nil
}

// DailyWord picks a reachable non-target word deterministically from seed.
// The pool is sorted before selection so map iteration order doesn't affect the result.
func (g *Graph) DailyWord(seed int64) (string, error) {
	reachable := make([]string, 0, len(g.dist))
	for w := range g.dist {
		if w != g.target {
			reachable = append(reachable, w)
		}
	}
	sort.Strings(reachable)
	if len(reachable) == 0 {
		return "", fmt.Errorf("no reachable words for daily selection")
	}
	rng := rand.New(rand.NewPCG(uint64(seed), 0))
	return reachable[rng.IntN(len(reachable))], nil
}

// IsReachable reports whether word can reach the target.
func (g *Graph) IsReachable(word string) bool {
	_, ok := g.dist[word]
	return ok
}

// Neighbours returns adjacency neighbours of word (any adjacent word in the word set).
func (g *Graph) Neighbours(word string) []string {
	return g.adjacency[word]
}

// Distance returns the shortest BFS distance from word to target, or -1 if unreachable.
func (g *Graph) Distance(word string) int {
	if d, ok := g.dist[word]; ok {
		return d
	}
	return -1
}

// IsValidStep reports whether next is a valid step from current:
// next must be in the word set and differ from current by exactly one letter.
func (g *Graph) IsValidStep(current, next string) bool {
	if _, ok := g.wordSet[next]; !ok {
		return false
	}
	return isNeighbour(current, next)
}

// isNeighbour reports whether a and b differ by exactly one character.
func isNeighbour(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	diff := 0
	for i := range len(a) {
		if a[i] != b[i] {
			diff++
			if diff > 1 {
				return false
			}
		}
	}
	return diff == 1
}
