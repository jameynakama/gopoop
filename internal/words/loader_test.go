package words

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_FourLetterWords(t *testing.T) {
	words, err := Load(4)
	require.NoError(t, err)
	assert.NotEmpty(t, words)
	_, hasPoop := words["poop"]
	assert.True(t, hasPoop, "should contain 'poop'")
}

func TestLoad_FiveLetterWords(t *testing.T) {
	words, err := Load(5)
	require.NoError(t, err)
	assert.NotEmpty(t, words)
}

func TestLoad_SixLetterWords(t *testing.T) {
	words, err := Load(6)
	require.NoError(t, err)
	assert.NotEmpty(t, words)
	_, hasSnoops := words["snoops"]
	assert.True(t, hasSnoops, "should contain 'snoops'")
}

func TestLoad_UnsupportedLength(t *testing.T) {
	_, err := Load(3)
	assert.Error(t, err)
}

func TestLoad_AllWordsCorrectLength(t *testing.T) {
	for _, wordLen := range []int{4, 5} {
		words, err := Load(wordLen)
		require.NoError(t, err)
		for w := range words {
			assert.Len(t, w, wordLen, "word %q has wrong length", w)
		}
	}
}

func TestLoad_NoNonAlphaChars(t *testing.T) {
	words, err := Load(4)
	require.NoError(t, err)
	for w := range words {
		for _, ch := range w {
			assert.True(t, ch >= 'a' && ch <= 'z', "word %q contains non-alpha char %q", w, ch)
		}
	}
}
