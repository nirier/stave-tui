package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
)

func testKeys(m *Model, keys ...rune) {
	for _, key := range keys {
		m.Update(tea.KeyPressMsg{Code: key})
	}
}

func fits(t *testing.T, m *Model) {
	t.Helper()
	v := m.View().Content
	if lg.Height(v) > 24 || lg.Width(v) > 56 || !strings.Contains(v, "ctrl+l") {
		t.Fatalf("%dx%d\n%s", lg.Width(v), lg.Height(v), v)
	}
}

func TestStudyViews(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	for _, d := range m.Catalog {
		r := practice.Round{Question: d.Cards[0], Elapsed: 1234 * time.Millisecond}
		if err := r.Submit(&m.Progress, "G", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	for _, zh := range []bool{false, true} {
		m.Settings.Chinese = zh
		for _, p := range append(m.pages(), center, summary) {
			m.openPage(p)
			fits(t, m)
			testKeys(m, '?')
			fits(t, m)
			testKeys(m, tea.KeyEsc)
			if p == summary {
				continue
			}
			for range 22 {
				testKeys(m, 'j')
				fits(t, m)
			}
		}
		for _, d := range m.Catalog {
			for _, q := range d.Cards {
				if zh && m.term(q.Skill) == q.Skill {
					t.Fatal(q.Skill)
				}
				for _, view := range []string{m.explanation(q), m.questionLabel(q)} {
					if lg.Width(view) > 56 || lg.Height(view) > 24 {
						t.Fatal(view)
					}
				}
			}
		}
	}
}

func TestStudySession(t *testing.T) {
	m := New(practice.Decks(), false)
	now := time.Now()
	m.now = func() time.Time { return now }
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	testKeys(m, 'p', tea.KeyEnter, 'h', 'h', tea.KeyEnter)
	if m.study.page != daily || m.round != nil || !m.study.empty {
		t.Fatal("zero daily cap")
	}
	testKeys(m, 'l', tea.KeyEnter)
	if len(m.study.batch) != 5 {
		t.Fatal(m.study)
	}
	now = now.Add(2 * time.Second)
	testKeys(m, '?')
	now = now.Add(time.Hour)
	testKeys(m, tea.KeyEsc)
	for m.round != nil {
		testKeys(m, 's', tea.KeyEsc)
		now = now.Add(time.Second)
		answerCorrectly(m)
		if !m.round.Done() {
			t.Fatal(m.round)
		}
		testKeys(m, 'i')
		if !m.study.explain {
			t.Fatal("no explanation")
		}
		testKeys(m, tea.KeyEnter, tea.KeyEnter)
	}
	if len(m.Progress.History) != 5 || m.Progress.History[0].Elapsed != 3*time.Second || m.study.page != summary {
		t.Fatal(m.Progress.History)
	}
	fits(t, m)
	testKeys(m, tea.KeyEnter, tea.KeyEsc, tea.KeyEsc)
	if m.study.page != home {
		t.Fatal(m.study.page)
	}
	m.openPage(custom)
	testKeys(m, tea.KeyEnter)
	if !m.round.Drill {
		t.Fatal("expected drill")
	}
	testKeys(m, tea.KeyEsc)
	if len(m.Progress.History) != 5 || m.study.page != custom {
		t.Fatal("cancelled")
	}
}

func answerCorrectly(m *Model) {
	q := m.round.Question
	switch q.Rule {
	case practice.Keyboard:
		key := q.Note.Pitch() - 12*q.KeyboardStart()
		for tries := 0; m.study.position != key && tries < 24; tries++ {
			testKeys(m, 'l')
		}
		testKeys(m, tea.KeyEnter)
	case practice.Place:
		pos := q.Note.Index() - q.Clef.Bottom() + 2
		for tries := 0; m.study.position != pos && tries < 13; tries++ {
			testKeys(m, tea.KeyUp)
		}
		testKeys(m, tea.KeyEnter)
	default:
		for _, k := range strings.NewReplacer("#", "+", "b", "-").Replace(q.Answer) {
			testKeys(m, k)
		}
		if slices.Contains([]practice.Rule{practice.Read, practice.Spell, practice.Context, practice.Signature}, q.Rule) {
			testKeys(m, tea.KeyEnter)
		}
	}
}

func TestEveryFigure(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	for _, d := range m.libraryDecks() {
		for _, q := range d.Cards {
			m.round = &practice.Round{Question: q, Review: true}
			m.input = ""
			m.study.position = 6
			for _, zh := range []bool{false, true} {
				m.Settings.Chinese = zh
				for _, mode := range []string{"ascii", "unicode"} {
					m.Settings.SymbolMode = mode
					fits(t, m)
					m.round.TimedOut = true
					fits(t, m)
					m.round.TimedOut = false
				}
			}
			answerCorrectly(m)
			if m.round.Submitted != q.Answer {
				t.Fatal(q, m.round.Submitted)
			}
		}
	}
}

func TestLibraryNavigation(t *testing.T) {
	m := New(practice.Decks(), false)
	size := tea.WindowSizeMsg{Width: 56, Height: 24}
	m.Update(size)
	testKeys(m, 'p', 'k', 'k', tea.KeyEnter)
	if m.study.page != library {
		t.Fatal(m.study.page)
	}
	testKeys(m, 'k', tea.KeyEnter, 'a', 'b', tea.KeyBackspace)
	if m.round.Rule != practice.Read || m.input != "A" {
		t.Fatal(m.round, m.input)
	}
	m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	m.Update(tea.WindowSizeMsg{Width: 55, Height: 24})
	testKeys(m, 'b', tea.KeyEnter)
	if m.input != "A" || m.round.Done() {
		t.Fatal("lost input")
	}
	m.Update(size)
	testKeys(m, tea.KeyEsc, tea.KeyEsc, 'j', tea.KeyEnter)
	if m.study.page != circle {
		t.Fatal(m.study.page)
	}
	testKeys(m, 'l', tea.KeyEnter)
	if !m.round.Drill || m.round.Figure.Signature != 1 || len(m.study.batch) != 4 {
		t.Fatal(m.round)
	}
}

func TestScopeRows(t *testing.T) {
	m := New(practice.Decks(), false)
	for _, q := range m.libraryDecks()[4].Cards {
		rows := strings.Join(m.scoreRows(q), "\n")
		if strings.Count(rows, "o") != 3 {
			t.Fatal(rows)
		}
		if q.Figure.Bar > 0 && strings.Count(rows, "|") != len(m.scoreRows(q))*2+9 {
			t.Fatal(rows)
		}
		if q.Prompt == "1/38/1" && q.Clef == "Treble" {
			if q.Answer != "F#" || !strings.Contains(rows, "n") {
				t.Fatal(rows)
			}
		}
	}
	for _, v := range []int{0, 5, 10, 20, 50, -1, 500} {
		if (Settings{DailyNew: new(v)}).ValidDaily() != (v >= 0 && v <= 50) {
			t.Error(v)
		}
	}
}

func TestTargetedDrills(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	r := practice.Round{Question: m.Decks[0].Cards[1]}
	if err := r.Submit(&m.Progress, "G", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, p := range []page{confusion, heat, custom, lessons} {
		m.openPage(p)
		switch p {
		case heat:
			testKeys(m, 'c', 'c', 'k')
		case custom:
			testKeys(m, 'l', 'j', 'l')
		case lessons:
			testKeys(m, 'j')
		}
		row := m.study.row
		testKeys(m, tea.KeyEnter)
		if m.round == nil || !m.round.Drill {
			t.Fatal(p)
		}
		if p == confusion && m.round.Question != r.Question {
			t.Fatal("lost context")
		}
		if p == lessons && !strings.Contains(m.View().Content, "Landmark") {
			t.Fatal(m.View().Content)
		}
		fits(t, m)
		answerCorrectly(m)
		fits(t, m)
		testKeys(m, tea.KeyEsc)
		if m.study.row != row || m.study.page != p {
			t.Fatal("lost selection")
		}
	}
	if len(m.Progress.Schedule) != 1 || len(m.Progress.Missed) != 1 || len(m.Progress.History) != 5 {
		t.Fatal(m.Progress)
	}
}

func TestBatchLayouts(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	m.study.origin = lessons
	m.study.batch = make([]practice.Round, 1405)
	m.study.step = 1404
	for _, zh := range []bool{true, false} {
		m.Settings.Chinese = zh
		for _, d := range m.Catalog {
			for _, q := range d.Cards {
				m.round = &practice.Round{Question: q, Drill: true}
				fits(t, m)
				m.round.Submitted = q.Answer
				fits(t, m)
			}
		}
	}
}
