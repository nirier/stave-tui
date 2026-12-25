package ui

import (
	"fmt"
	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
	"strings"
)

func (m *Model) libraryDecks() []practice.Deck { return m.Catalog[len(m.Decks)-1:] }

func (m *Model) libraryKey(k string) {
	s := &m.study
	decks := m.libraryDecks()
	if s.page == circle {
		s.row = move(k, s.row, 15)
		if k == "enter" {
			var cards []practice.Question
			for _, d := range decks {
				for _, q := range d.Cards {
					if q.Rule == practice.Signature && int(q.Figure.Signature) == s.row-7 {
						cards = append(cards, q)
					}
				}
			}
			m.startBatch([]practice.Deck{{Cards: cards}}, practice.Plan{Limit: 4, Drill: true})
		}
		return
	}
	s.row = move(k, s.row, len(decks))
	switch k {
	case "n":
		s.limit = (s.limit + 1) % 4
	case "f":
		s.drill = !s.drill
	case "enter":
		m.startBatch(decks[s.row:s.row+1], practice.Plan{Limit: s.size(), New: s.size(), Drill: s.drill})
	}
}

func (m *Model) libraryLines(lines []string) ([]string, string) {
	s := &m.study
	if s.page == circle {
		sig := theory.Signature(s.row - 7)
		key := func(count int) string {
			label := theory.Signature(count).Degrees(theory.Major, theory.Up)[0].Name()
			if int(sig) == count {
				return "[" + label + "]"
			}
			return " " + label + " "
		}
		lines = append(lines,
			"                   "+key(0),
			"            "+key(-1)+"           "+key(1),
			"      "+key(-2)+"                    "+key(2),
			"   "+key(-3)+"                          "+key(3),
			"      "+key(-4)+"                    "+key(4),
			"        "+key(-5)+"/"+key(7)+"       "+key(5)+"/"+key(-7),
			"                "+key(-6)+"/"+key(6), "",
			m.text("Clockwise adds a sharp or removes a flat.", "顺时针增加一个升号或减少一个降号。"),
			fmt.Sprintf("%+d   %s", sig, m.term(sig.String())))
		for _, kind := range []theory.Kind{theory.Major, theory.Natural} {
			var names []string
			for _, n := range sig.Degrees(kind, theory.Up) {
				names = append(names, n.Name())
			}
			lines = append(lines, column(m.term(string(kind)), 16)+strings.Join(names, " "))
		}
		lines = append(lines, m.text("Enter drills this signature in both clefs.", "Enter 在高低音谱表上强化这个调号。"))
		return lines, m.text("h/j/k/l arrows key   Enter drill", "h/j/k/l 方向键选调   Enter 强化")
	}
	decks := m.libraryDecks()
	rows := m.Progress.Dashboard(decks, s.at)
	lines = append(lines, m.text("  Exercise             Seen       Due", "  练习                 已学       到期"))
	for _, row := range sortedDecks(rows) {
		d := decks[row.Deck]
		lines = append(lines, m.option(s.row == row.Deck, column(m.term(d.Name), 21)+column(fmt.Sprintf("%d/%d", row.Seen, len(d.Cards)), 11)+fmt.Sprint(row.Due)))
	}
	mode := m.text("FSRS due + new", "FSRS 到期题和新题")
	if s.drill {
		mode = m.text("Drill without rescheduling", "强化，不改排期")
	}
	lines = append(lines, "", mode+m.text("  Limit ", "  上限 ")+m.sizeLabel(),
		m.text("f mode    n size", "f 切换模式    n 题数"))
	return lines, m.text("h/j/k/l arrows move   Enter start", "h/j/k/l 方向键移动   Enter 开始")
}

func sortedDecks(rows []practice.Focus) []practice.Focus {
	ordered := make([]practice.Focus, len(rows))
	for _, row := range rows {
		ordered[row.Deck] = row
	}
	return ordered
}
