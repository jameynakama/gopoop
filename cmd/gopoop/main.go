package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jameynakama/gopoop/internal/stats"
	"github.com/jameynakama/gopoop/internal/ui"
)

var Version = "development"

func main() {
	store, err := stats.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gopoop: stats store: %v\n", err)
		os.Exit(1)
	}

	seed := uint64(time.Now().UnixNano())
	rng := rand.New(rand.NewPCG(seed, seed>>32))

	m, err := ui.New(store, rng)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gopoop: init: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "gopoop: %v\n", err)
		os.Exit(1)
	}
}
