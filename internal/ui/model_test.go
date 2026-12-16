package ui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
	"strings"
	"testing"
)

func TestKeys(t *testing.T) {
	m := New(practice.Decks(), false)
	key := func(k rune) tea.Cmd { _, cmd := m.Update(tea.KeyPressMsg{Code: k}); return cmd }
	size := tea.WindowSizeMsg{Width: 56, Height: 24}
	m.Update(size)
	key('j')
	key(tea.KeyUp)
	key(tea.KeyEnter)
	key('?')
	key('a')
	key(tea.KeyEsc)
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 10})
	key('a')
	if m.round.Submitted != "" || !strings.Contains(m.View().Content, "Resize") {
		t.Fatal(m.round)
	}
	m.Update(size)
	key('a')
	key('b')
	if m.Progress.Scores["Treble"].Attempts != 1 || !strings.Contains(m.View().Content, "Enter next") {
		t.Fatal(m.View().Content)
	}
	key(tea.KeyEsc)
	if m.round != nil || key('q') == nil {
		t.Fatal("navigation")
	}
}
func TestPlayable(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	for _, deck := range m.Decks {
		for _, q := range deck.Cards {
			m.round = &practice.Round{Question: q}
			m.input = ""
			v := m.View().Content
			if q.Grand && strings.Count(m.staff(q), "o") != 1 {
				t.Fatal(v)
			}
			if !strings.Contains(v, "? help") || strings.Count(v, "\n") >= 24 {
				t.Fatal(v)
			}
			for _, k := range strings.NewReplacer("#", "+", "b", "-").Replace(q.Answer) {
				m.answer(string(k))
			}
			if q.Rule == practice.Spell {
				m.answer("enter")
			}
			if m.round.Submitted != q.Answer {
				t.Fatal(q)
			}
		}
	}
}
func TestStaff(t *testing.T) {
	for _, tc := range []struct {
		c        theory.Clef
		idx, row int
	}{
		{theory.Treble, 30, 8}, {theory.Treble, 38, 0}, {theory.Bass, 18, 8}, {theory.Bass, 26, 0},
		{theory.Treble, 28, 10}, {theory.Bass, 28, 0}, {theory.Treble, 26, 12}, {theory.Bass, 30, 0},
	} {
		lines := strings.Split((&Model{}).staff(practice.Question{Clef: tc.c, Note: theory.Note{Letter: theory.Letter(tc.idx % 7), Octave: tc.idx / 7}}), "\n")
		if !strings.Contains(lines[tc.row], "--o--") {
			t.Fatal(tc, lines)
		}
	}
}

func TestLanguageToggle(t *testing.T) {
	m := New(practice.Decks(), false)
	toggle := func() { m.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}) }
	check := func(want string) {
		t.Helper()
		if v := m.View().Content; !strings.Contains(v, want) || lg.Width(v) > 56 {
			t.Fatal(v)
		}
	}
	toggle()
	check("请调整")
	m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
	check("和声小调音阶")
	m.Update(tea.KeyPressMsg{Code: '?'})
	check("还原号")
	toggle()
	check("Quick guide")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.round = &practice.Round{Question: practice.Question{Skill: "Melodic minor", Prompt: "A Melodic minor ascending / degree 6 = ?", Answer: "F#", Rule: practice.Spell}}
	m.answer("f")
	toggle()
	check("A 旋律小调音阶上行 / 第 6 级音是？")
	check("F_")
	m.answer("enter")
	check("正确答案：F#")
	toggle()
	check("Correct answer: F#")
	if m.Progress.Scores["Melodic minor"].Attempts != 1 {
		t.Fatal(m.Progress)
	}
}

func TestChineseDecks(t *testing.T) {
	m := New(practice.Decks(), false)
	m.Settings.Chinese = true
	for _, d := range m.Decks {
		for _, q := range d.Cards {
			m.round = &practice.Round{Question: q, Review: true}
			if m.term(q.Skill) == q.Skill || m.prompt(q.Prompt) == q.Prompt {
				t.Fatal(q)
			}
			for _, answer := range []string{"", "X"} {
				m.round.Submitted = answer
				v := m.exercise()
				if lg.Width(v) > 56 || lg.Height(v) > 24 || !strings.Contains(v, "ctrl+l") {
					t.Fatal(v)
				}
			}
		}
	}
}

func TestMenuExerciseAlignment(t *testing.T) {
	m := New(practice.Decks(), false)
	for _, zh := range []bool{false, true} {
		m.Settings.Chinese = zh
		for _, size := range []tea.WindowSizeMsg{{Width: 56, Height: 24}, {Width: 93, Height: 35}} {
			m.Update(size)
			rows := strings.Split(m.View().Content, "\n")
			top := 0
			for strings.TrimSpace(rows[top]) == "" {
				top++
			}
			left := strings.Index(rows[top], "STAVE")
			header, _, ok := strings.Cut(rows[top], m.text("Correct / Total", "正确 / 总数"))
			if !ok || lg.Width(header) != left+31 {
				t.Fatal(rows[top])
			}
			count := 0
			for _, row := range rows {
				if prefix, _, ok := strings.Cut(row, "--"); ok {
					count++
					if lg.Width(prefix) != left+31 {
						t.Fatal(row)
					}
				}
			}
			if count != len(m.Decks) {
				t.Fatal(count)
			}
			for i := range m.Decks[:len(m.Decks)-1] {
				m.Settings.Cursor = i
				m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				view := strings.Split(m.View().Content, "\n")
				if strings.Index(view[top], strings.TrimSpace(view[top])) != left || strings.TrimSpace(view[top]) == "" || !strings.Contains(view[top+23], "ctrl+") {
					t.Fatal(strings.Join(view, "\n"))
				}
				m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
			}
		}
	}
}

func TestEscapeBindings(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEsc}, {Code: '[', Mod: tea.ModCtrl}} {
		t.Run(key.String(), func(t *testing.T) {
			m := New(practice.Decks(), false)
			m.Update(tea.WindowSizeMsg{Width: 56, Height: 24})
			for _, k := range []rune{tea.KeyEnter, 's', 'f', '?'} {
				m.Update(tea.KeyPressMsg{Code: k})
			}
			m.Update(key)
			if m.help || !m.settingsOpen {
				t.Fatal("expected settings")
			}
			m.Update(key)
			if m.settingsOpen || m.Settings.FastMode || m.round == nil {
				t.Fatal("expected cancellation")
			}
			m.Update(key)
			if m.round != nil || len(m.Progress.Scores) != 0 {
				t.Fatal("expected menu without grading")
			}
		})
	}
}
