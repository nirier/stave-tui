package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
)

func TestTimerAndEarlyReview(t *testing.T) {
	for _, zh := range []bool{false, true} {
		q := practice.Question{Skill: "Accidentals", Answer: "Bb", Rule: practice.Spell}
		m := New([]practice.Deck{{Name: q.Skill, Cards: []practice.Question{q}}}, false)
		m.Settings.Chinese = zh
		now := time.Now()
		m.now = func() time.Time { return now }
		size := tea.WindowSizeMsg{Width: 56, Height: 24}
		m.Update(size)
		keys := func(ks ...rune) {
			for _, k := range ks {
				m.Update(tea.KeyPressMsg{Code: k})
			}
		}
		check := func(label string) {
			t.Helper()
			v := m.View().Content
			if !strings.Contains(v, label) || lg.Width(v) > 56 || lg.Height(v) > 24 {
				t.Fatal(v)
			}
		}
		keys(tea.KeyEnter)
		now = now.Add(65 * time.Second)
		m.Update(m.clock.tick)
		check(m.text("Elapsed 01:05", "用时 01:05"))
		keys('s', 't', '-')
		check(m.text("Countdown", "倒计时模式"))
		keys(tea.KeyEnter, tea.KeyEsc, tea.KeyEnter, 'b', '-')
		check("00:09")
		old := m.clock.tick
		now = now.Add(2 * time.Second)
		keys('?')
		check(m.text("Timeout", "超时"))
		now = now.Add(time.Hour)
		keys(tea.KeyEsc)
		m.Update(tea.WindowSizeMsg{Width: 10, Height: 10})
		now = now.Add(time.Hour)
		m.Update(size)
		m.Update(old)
		check("00:07")
		if m.input != "Bb" {
			t.Fatal(m.input)
		}
		now = now.Add(7 * time.Second)
		tick := m.clock.tick
		keys(tea.KeyEnter)
		m.Update(tick)
		check(m.text("Time up!", "超时！"))
		check("Bb")
		if m.Progress.Scores[q.Skill] != (practice.Score{Attempts: 1}) || len(m.Progress.Missed) != 1 {
			t.Fatal(m.Progress)
		}
		keys(tea.KeyEnter)
		check(m.text("Review early? y", "提前复习？y"))
		keys('y')
		if !m.round.Review {
			t.Fatal("expected early review")
		}
		now = now.Add(9 * time.Second)
		m.Update(m.clock.tick)
		check(m.text("Time up!", "超时！"))
		keys(tea.KeyEnter)
		check("00:09")
		keys(tea.KeyEsc, 'j', tea.KeyEnter)
		check(m.text("Review early? y", "提前复习？y"))
		keys('y', 'b', '-', tea.KeyEnter)
		if m.Progress.Scores["Review"] != (practice.Score{Attempts: 2, Correct: 1}) || len(m.Progress.Missed) != 0 {
			t.Fatal(m.Progress)
		}
		keys(tea.KeyEnter, 'y')
		if m.round != nil {
			t.Fatal("empty missed list")
		}
	}
}
