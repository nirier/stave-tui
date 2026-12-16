package ui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
	"strings"
	"testing"
	"time"
)

func TestDashboard(t *testing.T) {
	m := New(practice.Decks(), false)
	now := time.Now()
	m.now = func() time.Time { return now }
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	key := func(k rune) { m.Update(tea.KeyPressMsg{Code: k}) }
	check := func(label string) {
		v := m.View().Content
		if !strings.Contains(v, label) || lg.Width(v) > 56 || lg.Height(v) > 24 {
			t.Fatal(v)
		}
	}
	r := practice.Round{Question: m.Decks[1].Cards[0]}
	if err := r.Submit(&m.Progress, "Z", now); err != nil {
		t.Fatal(err)
	}
	key('d')
	check("No reviews due")
	now = now.Add(time.Hour)
	key('d')
	check("Review first  Bass")
	key('j')
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	check("建议先复习  低音谱表")
	if m.focusIndex != 1 {
		t.Fatal("selection")
	}
	key('?')
	check("学习看板")
	key(tea.KeyEsc)
	key('k')
	key(tea.KeyEnter)
	if m.round == nil || m.round.Question != r.Question || !m.round.Review || m.Progress.Scores["Review"].Attempts != 0 {
		t.Fatal(m.round)
	}
	key(tea.KeyEsc)
	key('d')
	key(tea.KeyEsc)
	check("学习看板")
	if m.focus != nil {
		t.Fatal("dashboard still open")
	}
}
