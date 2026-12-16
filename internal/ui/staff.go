package ui

import (
	"fmt"
	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
	"strings"
)

func (m *Model) staff(q practice.Question) string {
	clefs := []theory.Clef{q.Clef}
	if q.Grand {
		clefs = []theory.Clef{theory.Treble, theory.Bass}
	}
	var rows []string
	for _, c := range clefs {
		if q.Grand && c == theory.Bass {
			for gap := 29; gap >= 27; gap-- {
				line := []byte(strings.Repeat(" ", 33))
				if q.Note.Index() == gap {
					if gap == 28 {
						copy(line[14:], "-----")
					}
					line[16] = 'o'
				}
				rows = append(rows, "         |"+string(line)+"|")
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
			line := []byte(strings.Repeat(" ", 33))
			if y%2 == 0 {
				if y >= 0 && y <= 8 {
					copy(line, strings.Repeat("-", 33))
				} else {
					copy(line[14:], "-----")
				}
			}
			if active && y == pos {
				line[16] = 'o'
				copy(line[13:], q.Mark)
			}
			label := ""
			if y == 4 {
				label = m.term(string(c))
			}
			rows = append(rows, fmt.Sprintf("%s|%s|", column(label, 9), line))
		}
	}
	return strings.Join(rows, "\n")
}
