package practice

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

// Attempt deliberately references the stable card ID. A blank response means timeout.
type Attempt struct {
	Card          string
	When          time.Time
	Elapsed       time.Duration
	Submitted     string
	Review, Drill bool
}

func (a Attempt) Valid() bool {
	return !a.When.IsZero() && a.Elapsed >= 0 && !(a.Review && a.Drill) && len(a.Submitted) <= 12 &&
		strings.Trim(a.Submitted, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#b") == ""
}

func Index(decks []Deck) map[string]Question {
	cards := make(map[string]Question)
	for _, d := range decks {
		for _, q := range d.Cards {
			cards[q.id()] = q
		}
	}
	return cards
}

type Stats struct {
	Attempts, Correct, Timeouts int
	times                       []time.Duration
}

func (s *Stats) Add(a Attempt, q Question) {
	s.Attempts++
	if a.Submitted == "" {
		s.Timeouts++
		return
	}
	if a.Submitted == q.Answer {
		s.Correct++
		s.times = append(s.times, a.Elapsed)
	}
}

// Median measures successful recall. Timeouts are censored and counted separately.
func (s Stats) Median() time.Duration {
	if len(s.times) == 0 {
		return 0
	}
	t := slices.Clone(s.times)
	slices.Sort(t)
	a, b := t[(len(t)-1)/2], t[len(t)/2]
	return a + (b-a)/2
}

func (p Progress) Forecast(now time.Time) [7]int {
	var days [7]int
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for _, c := range p.Schedule {
		for i := range days {
			if c.Due.Before(start.AddDate(0, 0, i+1)) {
				days[i]++
				break
			}
		}
	}
	for _, q := range p.Missed {
		if _, ok := p.Schedule[q.id()]; !ok {
			days[0]++
		}
	}
	return days
}

func (p Progress) NewToday(now time.Time) int {
	n := 0
	for _, a := range p.History {
		t := a.When.In(now.Location())
		if !a.Review && !a.Drill && t.Year() == now.Year() && t.YearDay() == now.YearDay() {
			n++
		}
	}
	return n
}

// Scale cards come in reciprocal degree/name pairs. Keep existing prompts and IDs.
func (q Question) sibling() string {
	label, task, ok := strings.Cut(q.Prompt, " / degree ")
	if !ok {
		return ""
	}
	if strings.HasPrefix(task, "of ") {
		return fmt.Sprintf("%s/%s / degree %s = ?", q.Skill, label, q.Answer)
	}
	return fmt.Sprintf("%s/%s / degree of %s?", q.Skill, label, q.Answer)
}

type ranked struct {
	q    Question
	rank priority
}

type Plan struct {
	Limit, New int
	Drill      bool
}

// Build a finite session at a single point in time. A cancelled session has
// no effect on the remaining cards. Drills never touch FSRS or formal scores.
func (p Progress) Plan(decks []Deck, plan Plan, rng *rand.Rand, now time.Time) []Round {
	var due []ranked
	var groups [][]Question
	for _, d := range decks {
		var pool []Question
		if plan.Drill {
			pool = slices.Clone(d.Cards)
		} else {
			f := p.inspect(d.Cards, now)
			due = append(due, f.due...)
			pool = f.fresh
		}
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		if len(pool) > 0 {
			groups = append(groups, pool)
		}
	}
	slices.SortStableFunc(due, func(a, b ranked) int { return a.rank.compare(b.rank) })
	var rounds []Round
	hidden := map[string]bool{}
	for i := range due {
		// Keep both due reviews, but insert an unrelated due card when possible.
		if i > 0 && i+1 < len(due) && due[i-1].q.sibling() == due[i].q.id() {
			due[i], due[i+1] = due[i+1], due[i]
		}
		item := due[i]
		if len(rounds) >= plan.Limit {
			return rounds
		}
		rounds = append(rounds, Round{Question: item.q, Review: true})
		hidden[item.q.sibling()] = true
	}
	// Rotate through decks so large scale decks do not dominate new material.
	rng.Shuffle(len(groups), func(i, j int) { groups[i], groups[j] = groups[j], groups[i] })
	for len(groups) > 0 && len(rounds) < plan.Limit && (plan.New > 0 || plan.Drill) {
		group := groups[0]
		groups = groups[1:]
		q := group[0]
		if len(group) > 1 {
			groups = append(groups, group[1:])
		}
		if hidden[q.id()] {
			continue
		}
		rounds = append(rounds, Round{Question: q, Drill: plan.Drill})
		hidden[q.sibling()] = true
		plan.New--
	}
	return rounds
}
