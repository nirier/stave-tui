package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
	"stave-tui/internal/storage"
)

func TestDisplaySettings(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	key := func(k rune) { m.Update(tea.KeyPressMsg{Code: k}) }
	check := func(want string) {
		t.Helper()
		v := m.View().Content
		if !strings.Contains(v, want) || lg.Width(v) > 56 || lg.Height(v) > 24 {
			t.Fatal(v)
		}
	}
	check("s settings")
	key('s')
	check("Automatic (Simplified)")
	key(tea.KeyDown)
	key('f')
	check("◯")
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	check("> 标准")
	key('?')
	key(tea.KeyEsc)
	check("♯")
	key(tea.KeyEsc)
	check("s 设置")
	if m.standardSymbols() {
		t.Fatal("cancel applied preview")
	}
	key('s')
	key('f')
	key('j')
	key(tea.KeyEnter)
	m.Update(symbolsMsg(false))
	if !m.standardSymbols() {
		t.Fatal("probe overrode selection")
	}
	file := filepath.Join(t.TempDir(), "settings.json")
	if err := storage.Save(file, m.Settings); err != nil {
		t.Fatal(err)
	}
	var saved Settings
	if err := storage.Load(file, &saved); err != nil || saved.SymbolMode != "unicode" || !saved.FastMode {
		t.Fatal(saved, err)
	}
	key('s')
	key('l')
	key(tea.KeyEnter)
	m.Update(symbolsMsg(true))
	if m.standardSymbols() {
		t.Fatal("expected ASCII")
	}
	key('s')
	key('j')
	key(tea.KeyEnter)
	if !m.standardSymbols() || m.Settings.SymbolMode != "" {
		t.Fatal("expected automatic")
	}
}

func TestPracticeSettings(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	r := &practice.Round{Question: practice.Question{Skill: "Accidentals", Rule: practice.Spell, Answer: "C"}}
	m.round = r
	key := func(k rune) { m.Update(tea.KeyPressMsg{Code: k}) }
	toggle := func() { m.Update(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}) }
	key('f')
	key('+')
	toggle()
	if m.input != "F#" || !strings.Contains(m.exercise(), "ctrl+f switch [Fast]") {
		t.Fatal(m.exercise())
	}
	key('s')
	key('f')
	key(tea.KeyEsc)
	if !m.Settings.FastMode || m.round != r || m.input != "F#" {
		t.Fatal("cancel lost state")
	}
	key('s')
	key('f')
	key(tea.KeyEnter)
	if m.Settings.FastMode || r.Submitted != "" || m.input != "F#" {
		t.Fatal("apply submitted answer")
	}
	key(tea.KeyEnter)
	toggle()
	key('s')
	key(tea.KeyEnter)
	if m.round != r || r.Submitted != "F#" || m.Progress.Scores[r.Skill].Attempts != 1 || !m.Settings.FastMode {
		t.Fatal("feedback changed")
	}
	key(tea.KeyEnter)
	if m.round == r {
		t.Fatal("did not advance")
	}
}
