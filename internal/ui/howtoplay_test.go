package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHowToPlayModel_Init(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestHowToPlayModel_EscReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_QReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_EnterReturnsToTitle(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(switchToTitleMsg)
	assert.True(t, ok, "expected switchToTitleMsg, got %T", msg)
}

func TestHowToPlayModel_CtrlCQuits(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.NotNil(t, cmd)
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	assert.True(t, ok, "expected tea.QuitMsg, got %T", msg)
}

func TestHowToPlayModel_View(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	v := m.View()
	assert.Contains(t, v, "How to Play")
	assert.Contains(t, v, "one letter at a time")
	assert.Contains(t, v, "loop")
	assert.Contains(t, v, "poop")
}

func TestHowToPlayModel_UnhandledKeyNoOp(t *testing.T) {
	m := newHowToPlayModel(80, 24)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	assert.Nil(t, cmd)
}
