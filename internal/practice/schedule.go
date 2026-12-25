package practice

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/open-spaced-repetition/go-fsrs/v4"
)

// Prompt is the canonical deck text, independent of the UI language.
func (q Question) id() string {
	if q.Rule >= Keyboard {
		return q.Skill + "/" + string(q.Clef) + "/" + q.Prompt
	}
	if q.Clef != "" {
		return fmt.Sprintf("%s/%s/%d/%s", q.Skill, q.Clef, q.Note.Index(), q.Mark)
	}
	return q.Skill + "/" + q.Prompt
}

func (p Progress) validSchedule(decks []Deck) bool {
	ids := make(map[string]bool)
	for _, d := range decks {
		for _, q := range d.Cards {
			ids[q.id()] = true
		}
	}
	for _, a := range p.History {
		if !ids[a.Card] || !a.Valid() {
			return false
		}
	}
	scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
	for id, first := range p.FirstSeen {
		if first.IsZero() || first.After(p.Schedule[id].LastReview) {
			return false
		}
	}
	for id, c := range p.Schedule {
		if !ids[id] || c.Reps == 0 || c.Lapses > c.Reps || c.LastReview.IsZero() || !c.Due.After(c.LastReview) {
			return false
		}
		if c.Stability < fsrs.SMin || c.Stability > fsrs.SMax || c.Difficulty < fsrs.DMin || c.Difficulty > fsrs.DMax {
			return false
		}
		if c.State < fsrs.Learning || c.State > fsrs.Relearning || c.RemainingSteps < 0 || c.RemainingSteps > len(fsrs.DefaultLearningSteps()) {
			return false
		}
		if _, err := scheduler.Next(c, c.Due, fsrs.Good); err != nil {
			return false
		}
	}
	return true
}

// Compare recall at whole-percent precision. For similar strength,
// favor older memories (Jost), then the longest overdue card.
type priority struct {
	recall     int
	first, due time.Time
}

func (a priority) compare(b priority) int {
	return cmp.Or(cmp.Compare(a.recall, b.recall), a.first.Compare(b.first), a.due.Compare(b.due))
}

type Focus struct {
	Deck, Seen, Due, Missed int
	Recall                  float64
	best                    priority
	review                  Question
	next                    time.Time
	upcoming                Question
	fresh                   []Question
	due                     []ranked
}

func (p Progress) inspect(cards []Question, now time.Time) Focus {
	var f Focus
	scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
	for _, q := range cards {
		id := q.id()
		c, known := p.Schedule[id]
		missed := slices.Contains(p.Missed, q)
		if missed {
			f.Missed++
		}
		var rank priority
		if !known {
			if !missed {
				f.fresh = append(f.fresh, q)
				continue
			}
			// Legacy misses are due immediately, with no recall estimate.
			rank.recall = -1
		} else {
			recall, err := scheduler.Retrievability(c, now)
			if err != nil {
				continue
			} // Invalid schedules are rejected on load.
			f.Seen++
			f.Recall += recall
			if c.Due.After(now) {
				if f.next.IsZero() || c.Due.Before(f.next) {
					f.next, f.upcoming = c.Due, q
				}
				continue
			}
			rank = priority{int(math.Round(100 * recall)), cmp.Or(p.FirstSeen[id], c.LastReview), c.Due}
		}
		if f.Due == 0 || rank.compare(f.best) < 0 {
			f.best, f.review = rank, q
		}
		f.Due++
		f.due = append(f.due, ranked{q, rank})
	}
	if f.Seen > 0 {
		f.Recall /= float64(f.Seen)
	}
	return f
}

func (p Progress) Dashboard(decks []Deck, now time.Time) []Focus {
	rows := make([]Focus, len(decks))
	for i, d := range decks {
		rows[i] = p.inspect(d.Cards, now)
		rows[i].Deck = i
	}
	slices.SortStableFunc(rows, func(a, b Focus) int {
		if a.Due > 0 && b.Due > 0 {
			return a.best.compare(b.best)
		}
		if a.Due != b.Due {
			return cmp.Compare(b.Due, a.Due)
		}
		if a.Missed != b.Missed {
			return cmp.Compare(b.Missed, a.Missed)
		}
		if a.Seen == 0 || b.Seen == 0 {
			return cmp.Compare(b.Seen, a.Seen)
		}
		return cmp.Compare(a.Recall, b.Recall)
	})
	return rows
}

func (p Progress) Draw(cards []Question, rng *rand.Rand, now time.Time) (Round, time.Time, bool) {
	return p.DrawWithEarlyReview(cards, rng, now, false)
}

// DrawWithEarlyReview falls back to the next scheduled card only after
// exhausting due and unseen cards.
func (p Progress) DrawWithEarlyReview(cards []Question, rng *rand.Rand, now time.Time, early bool) (Round, time.Time, bool) {
	f := p.inspect(cards, now)
	if f.Due > 0 {
		return Round{Question: f.review, Review: true}, time.Time{}, true
	}
	if len(f.fresh) > 0 {
		// Delay the inverse question when another new card is available.
		if len(p.History) > 0 {
			last := p.History[len(p.History)-1].Card
			for i, q := range f.fresh {
				if len(f.fresh) > 1 && q.sibling() == last {
					f.fresh = slices.Delete(f.fresh, i, i+1)
					break
				}
			}
		}
		return Round{Question: f.fresh[rng.IntN(len(f.fresh))]}, time.Time{}, true
	}
	if early && !f.next.IsZero() {
		return Round{Question: f.upcoming, Review: true}, time.Time{}, true
	}
	return Round{}, f.next, false
}
