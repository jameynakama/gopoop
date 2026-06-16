package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jameynakama/gopoop/internal/stats"
	"github.com/jameynakama/gopoop/internal/ui"
)

// Version is set at build time via -ldflags; falls back to the module version
// embedded by go install, or "dev" for unbuilt local runs.
var Version = "dev"

func resolveVersion() string {
	if Version != "dev" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "(devel)" && info.Main.Version != "" {
		return info.Main.Version
	}
	return Version
}

func main() {
	store, err := stats.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gopoop: stats store: %v\n", err)
		os.Exit(1)
	}

	seed := uint64(time.Now().UnixNano())
	rng := rand.New(rand.NewPCG(seed, seed>>32))

	m, err := ui.New(store, rng, resolveVersion())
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
