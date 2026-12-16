package ui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
	"strings"
	"testing"
	"time"
)

func TestFastMode(t *testing.T) {
	for _, tc := range []struct {
		q         practice.Question
		bad, good []rune
	}{
		{practice.Question{Skill: "Treble", Rule: practice.Letter, Answer: "C"}, []rune{'a'}, []rune{'c'}},
		{practice.Question{Skill: "Major", Rule: practice.Degree, Answer: "3"}, []rune{'2'}, []rune{'3'}},
		{practice.Question{Skill: "Accidentals", Rule: practice.Spell, Answer: "Bb"}, []rune{'a', '+', tea.KeyEnter}, []rune{'b', '-', tea.KeyEnter}},
	} {
		m := New([]practice.Deck{{Name: tc.q.Skill, Cards: []practice.Question{tc.q}}}, true)
		m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
		keys := func(ks ...rune) {
			for _, k := range ks {
				m.Update(tea.KeyPressMsg{Code: k})
			}
		}
		keys('s', 'f', tea.KeyEsc)
		if m.Settings.FastMode {
			t.Fatal("cancel")
		}
		keys('s', 'f', tea.KeyEnter, tea.KeyEnter)
		now := time.Now()
		m.now = func() time.Time { return now }
		old := m.round
		keys(tc.bad...)
		keys('d', '?', 'a', tea.KeyEsc)
		if old != m.round || old.Submitted == "" || len(m.Progress.Missed) != 1 || !strings.Contains(m.exercise(), "255;85;85") {
			t.Fatal(m.exercise())
		}
		keys(tea.KeyEnter)
		if m.round != nil || m.nextDue.IsZero() {
			t.Fatal("early replay")
		}
		for _, cn := range []bool{false, true} {
			m.Settings.Chinese = cn
			v := m.View().Content
			if !strings.Contains(v, m.text("Next review", "下次复习")) || lg.Height(v) > 24 || lg.Width(v) > 56 {
				t.Fatal(v)
			}
		}
		now = m.nextDue
		keys(tea.KeyEnter)
		next := m.round
		if next == nil || next == old {
			t.Fatal("did not advance")
		}
		keys(tc.good...)
		if m.round != nil || m.Progress.Scores[tc.q.Skill].Attempts != 1 || len(m.Progress.Missed) != 0 || m.Progress.Scores["Review"].Correct != 1 {
			t.Fatal(m.Progress)
		}
	}
}

func TestWrongLayout(t *testing.T) {
	m := New(practice.Decks(), false)
	for _, zh := range []bool{false, true} {
		m.Settings.Chinese = zh
		for _, deck := range m.Decks {
			for _, q := range deck.Cards {
				bad := "A"
				if q.Rule == practice.Spell {
					bad = "F#"
				}
				if bad == q.Answer {
					bad = "B"
				}
				m.round = &practice.Round{Question: q, Submitted: bad, Review: true}
				v := m.exercise()
				if lg.Width(v) > 56 || lg.Height(v) > 24 || !strings.Contains(v, "Enter") || strings.Contains(v, "\x1b") {
					t.Fatal(v)
				}
			}
		}
	}
}
