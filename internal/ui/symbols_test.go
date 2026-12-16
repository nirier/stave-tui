package ui

import (
	"strings"
	"testing"

	lg "charm.land/lipgloss/v2"
	"stave-tui/internal/practice"
)

func TestSymbolDetection(t *testing.T) {
	for _, tc := range []struct {
		key, value      string
		available, want bool
	}{
		{"LANG", "zh_CN.UTF-8", true, true},
		{"LANG", "en_US.utf8", false, false},
		{"LC_ALL", "C", true, false},
		{"SSH_CONNECTION", "remote", true, false},
		{"TERM", "linux", true, false},
		{"STAVE_SYMBOLS", "unicode", false, true},
		{"STAVE_SYMBOLS", "ascii", true, false},
	} {
		env := func(key string) string {
			if key == tc.key {
				return tc.value
			}
			return ""
		}
		if useSymbols(env, func() bool { return tc.available }) != tc.want {
			t.Error(tc)
		}
	}
}

func TestMusicStaff(t *testing.T) {
	t.Setenv("STAVE_SYMBOLS", "unicode")
	m := New(practice.Decks(), false)
	m.Update(m.Init()())
	m.width, m.height = 56, 24
	for _, zh := range []bool{false, true} {
		m.Settings.Chinese = zh
		for _, d := range m.Decks {
			for _, q := range d.Cards {
				if q.Prompt != "Name the letter" && q.Skill != "Accidentals" {
					continue
				}
				m.round = &practice.Round{Question: q}
				s := m.staff(q)
				if strings.Count(s, "◯") != 1 || !strings.Contains(s, map[string]string{"#": "♯", "b": "♭", "n": "♮"}[q.Mark]) {
					t.Fatal(s)
				}
				rows := strings.Split(s, "\n")
				if q.Grand && (!strings.HasPrefix(rows[6], "⠘⢷⣘") || !strings.HasPrefix(rows[14], "⢸⣿⣷")) {
					t.Fatal(s)
				}
				for _, row := range rows {
					if lg.Width(row) != 44 {
						t.Fatal(row)
					}
				}
				if v := m.View().Content; !strings.Contains(v, "◯") || lg.Width(v) > 56 || lg.Height(v) > 24 {
					t.Fatal(v)
				}
			}
		}
	}
}
