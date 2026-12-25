package practice

import (
	"cmp"
	"slices"
	"stave-tui/internal/theory"
	"time"
)

type Confusion struct {
	Question Question
	Response string
	Count    int
}

type Analysis struct {
	Positions  map[theory.Clef]map[int]Stats
	Cards      map[Question]Stats
	Confusions []Confusion
}

func (p Progress) Analyze(index map[string]Question) Analysis {
	a := Analysis{Positions: map[theory.Clef]map[int]Stats{theory.Treble: {}, theory.Bass: {}}, Cards: make(map[Question]Stats)}
	counts := map[Confusion]int{}
	for _, h := range p.History {
		q, ok := index[h.Card]
		if !ok {
			continue
		}
		stats := a.Cards[q]
		stats.Add(h, q)
		a.Cards[q] = stats
		if q.Rule == Letter && q.Clef != "" {
			positions := a.Positions[q.Clef]
			pos := q.Note.Index()
			s := positions[pos]
			s.Add(h, q)
			positions[pos] = s
		}
		if h.Submitted != "" && h.Submitted != q.Answer {
			counts[Confusion{Question: q, Response: h.Submitted}]++
		}
	}
	for pair, count := range counts {
		pair.Count = count
		a.Confusions = append(a.Confusions, pair)
	}
	slices.SortFunc(a.Confusions, func(x, y Confusion) int {
		return cmp.Or(cmp.Compare(y.Count, x.Count), cmp.Compare(x.Question.id(), y.Question.id()), cmp.Compare(x.Response, y.Response))
	})
	return a
}

type Filter struct {
	Deck                      string
	Clef                      theory.Clef
	Low, High                 int
	Lines, Spaces, Weak, Slow bool
}

func (f Filter) Select(decks []Deck, a Analysis) []Deck {
	var result []Deck
	for _, d := range decks {
		if f.Deck != "" && d.Name != f.Deck {
			continue
		}
		group := Deck{Name: d.Name}
		for _, q := range d.Cards {
			if f.Clef != "" && q.Clef != f.Clef {
				continue
			}
			if q.Clef != "" && q.Rule != Signature {
				n := q.Note.Index()
				if n < f.Low || n > f.High || slices.ContainsFunc(q.Written(), func(w theory.Written) bool { return w.Index < f.Low || w.Index > f.High }) {
					continue
				}
				line := (n-q.Clef.Bottom())%2 == 0
				if f.Lines && !line || f.Spaces && line {
					continue
				}
			} else if f.Lines || f.Spaces {
				continue
			}
			stats := a.Cards[q]
			if f.Weak && stats.Correct*5 >= stats.Attempts*4 || f.Slow && stats.Median() <= 3*time.Second {
				continue
			}
			group.Cards = append(group.Cards, q)
		}
		if len(group.Cards) > 0 {
			result = append(result, group)
		}
	}
	return result
}

// Each level reuses canonical questions so progress follows the learner.
func Lesson(decks []Deck, level int) []Deck {
	var cards []Question
	for _, d := range decks {
		for _, q := range d.Cards {
			if q.Rule != Letter || q.Clef == "" {
				continue
			}
			_, delta := theory.Landmark(q.Clef, q.Note)
			if level < 3 && !q.Grand && delta >= -level && delta <= level ||
				level == 3 && (q.Skill == "Treble" || q.Skill == "Bass") ||
				level == 4 && q.Skill == "Ledger lines" || level == 5 && q.Grand {
				cards = append(cards, q)
			}
		}
	}
	return []Deck{{Cards: cards}}
}
