package ui

import (
	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
	"strings"
)

func (m *Model) staff(q practice.Question) string {
	clefs := []theory.Clef{q.Clef}
	if q.Grand {
		clefs = []theory.Clef{theory.Treble, theory.Bass}
	}
	bar, rule, head, mark := "|", "-", "o", q.Mark
	if m.standardSymbols() {
		bar, rule, head = "│", "─", "◯"
		mark = map[string]string{"#": "♯", "b": "♭", "n": "♮"}[q.Mark]
	}
	var rows []string
	draw := func(label string, full, ledger, note bool) {
		fill := " "
		if full {
			fill = rule
		}
		line := strings.Split(strings.Repeat(fill, 33), "")
		if ledger {
			for i := 14; i <= 18; i++ {
				line[i] = rule
			}
		}
		if note {
			line[16] = head
			if mark != "" {
				line[13] = mark
			}
		}
		rows = append(rows, column(label, 9)+bar+strings.Join(line, "")+bar)
	}
	for _, c := range clefs {
		if q.Grand && c == theory.Bass {
			for gap := 29; gap >= 27; gap-- {
				note := q.Note.Index() == gap
				draw("", false, note && gap == 28, note)
			}
		}
		pos := q.Note.Index() - c.Bottom()
		active := q.Clef == c
		top, bottom := 8, 0
		if active && !q.Grand {
			top = max(top, pos)
			bottom = min(bottom, pos)
		}
		for y := top; y >= bottom; y-- {
			inside := y >= 0 && y <= 8
			label := ""
			if m.standardSymbols() && inside {
				label = clefArt(c)[8-y]
			} else if y == 4 {
				label = m.term(string(c))
			}
			draw(label, inside && y%2 == 0, !inside && y%2 == 0, active && y == pos)
		}
	}
	return strings.Join(rows, "\n")
}

// Each Braille cell holds 2 by 4 dots. Rows run from the top staff line
// down, with the bass dots bracketing F3 and the treble curl around G4.
func clefArt(c theory.Clef) [9]string {
	if c == theory.Bass {
		return [9]string{
			" ⢀⣴⠶⣦⣄",
			"⢠⡟⠁  ⣿⣧⢴",
			"⢸⣿⣷  ⢹⣿",
			" ⠉⠁  ⣾⣿⢴",
			"   ⢀⣼⣿⠃",
			" ⣀⣴⣿⠟⠁",
			"⣾⡿⠛⠁",
		}
	}
	return [9]string{
		"   ⢀⣾⣆",
		"   ⡾⢀⣿",
		"   ⣧⣾⠏",
		" ⢠⣾⢿⠁",
		"⢰⡿⢁⣼⣶⣶⣦⡀",
		"⢻⡇⣾⣏⢷ ⢹⣿",
		"⠘⢷⣘⠛⠸⣆⣼⠃",
		"  ⢉⣟⠛⣿",
		"  ⠙⢿⣥⠟",
	}
}
