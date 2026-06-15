package words

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed words4.txt
var words4 string

//go:embed words5.txt
var words5 string

//go:embed words6.txt
var words6 string

func embeddedList(wordLen int) (string, error) {
	switch wordLen {
	case 4:
		return words4, nil
	case 5:
		return words5, nil
	case 6:
		return words6, nil
	default:
		return "", fmt.Errorf("no embedded word list for length %d", wordLen)
	}
}

// Load returns the set of all lowercase words of exactly wordLen letters
// from the embedded word list.
func Load(wordLen int) (map[string]struct{}, error) {
	raw, err := embeddedList(wordLen)
	if err != nil {
		return nil, err
	}

	words := make(map[string]struct{})
	for line := range strings.Lines(raw) {
		w := strings.TrimSpace(line)
		if len(w) != wordLen {
			continue
		}
		valid := true
		for _, ch := range w {
			if ch < 'a' || ch > 'z' {
				valid = false
				break
			}
		}
		if valid {
			words[w] = struct{}{}
		}
	}
	return words, nil
}
