package practice

import (
	"math/rand/v2"
	"testing"
	"time"
)

func TestStudyPlan(t *testing.T) {
	decks := Decks()
	now := time.Date(2026, 12, 31, 23, 55, 0, 0, time.FixedZone("CST", 8*3600))
	rng := rand.New(rand.NewPCG(1, 2))
	var p Progress
	for i := range 2 {
		r := Round{Question: decks[i].Cards[0], Elapsed: 1500 * time.Millisecond}
		if err := r.Submit(&p, r.Answer, now); err != nil {
			t.Fatal(err)
		}
		r.Timeout(&p, now)
	}
	if len(p.History) != 2 || p.NewToday(now) != 2 || p.Forecast(now) != [7]int{0, 2} {
		t.Fatal(p)
	}
	later := now.Add(10 * time.Minute)
	if p.NewToday(later) != 0 || p.Forecast(later)[0] != 2 {
		t.Fatal("calendar rollover")
	}
	plan := p.Plan(decks, Plan{Limit: 10, New: 4}, rng, later)
	if len(plan) != 6 || !plan[0].Review || !plan[1].Review || plan[2].Review {
		t.Fatal(plan)
	}
	skills := map[string]bool{}
	for _, r := range plan[2:] {
		skills[r.Skill] = true
	}
	if len(skills) != 4 {
		t.Fatal(skills)
	}
	if got := p.Plan(decks, Plan{Limit: 10}, rng, later); len(got) != 2 {
		t.Fatal(got)
	}
	if got := p.Plan(nil, Plan{Limit: 10}, rng, later); len(got) != 0 {
		t.Fatal(got)
	}
	pairs := decks[5].Cards[:2]
	if pairs[0].sibling() != pairs[1].id() || pairs[1].sibling() != pairs[0].id() {
		t.Fatal(pairs)
	}
	drill := p.Plan([]Deck{{Cards: pairs}}, Plan{Limit: 2, Drill: true}, rng, later)
	if len(drill) != 1 {
		t.Fatal(drill)
	}
	if err := drill[0].Timeout(&p, later); err != nil {
		t.Fatal(err)
	}
	if len(p.History) != 3 || len(p.Schedule) != 2 || len(p.Missed) != 0 || p.NewToday(later) != 0 || !p.Valid(decks) {
		t.Fatal(p)
	}
	p.History[0].Elapsed = -1
	if p.Valid(decks) {
		t.Fatal("invalid elapsed")
	}
}

func TestStats(t *testing.T) {
	var stats Stats
	q := Question{Answer: "C"}
	for i, answer := range []string{"C", "D", "", "C"} {
		stats.Add(Attempt{Submitted: answer, Elapsed: time.Duration(i+1) * time.Second}, q)
	}
	if stats.Median() != 2500*time.Millisecond || stats.Correct != 2 || stats.Timeouts != 1 || stats.Attempts != 4 {
		t.Fatal(stats)
	}
}

func TestAnalysis(t *testing.T) {
	decks := Decks()
	q := decks[0].Cards[1]
	var p Progress
	for _, answer := range []string{"G", "G", "A", q.Answer, ""} {
		r := Round{Question: q, Drill: true, Elapsed: 4 * time.Second}
		if err := r.grade(&p, answer, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	a := p.Analyze(Index(decks))
	if len(a.Confusions) != 2 || a.Confusions[0].Response != "G" || a.Confusions[0].Count != 2 || a.Positions[q.Clef][30].Timeouts != 1 {
		t.Fatal(a)
	}
	f := Filter{Low: 30, High: 30, Weak: true, Slow: true, Lines: true}
	if got := f.Select(decks, a); len(got) != 1 || got[0].Cards[0] != q {
		t.Fatal(got)
	}
	f.Spaces = true
	if len(f.Select(decks, a)) != 0 {
		t.Fatal("expected empty selection")
	}
	for level := range 6 {
		lesson := Lesson(decks, level)[0]
		if len(lesson.Cards) == 0 {
			t.Fatal(level)
		}
		if level == 0 && len(lesson.Cards) != 6 {
			t.Fatal(lesson)
		}
	}
}

func TestReciprocalCards(t *testing.T) {
	cards := Decks()[5].Cards[:3]
	now := time.Now()
	rng := rand.New(rand.NewPCG(42, 42))
	var p Progress
	for i, q := range cards {
		r := Round{Question: q}
		if err := r.Submit(&p, q.Answer, now); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			next, _, ok := p.Draw(cards, rng, now)
			if !ok || next.Question != cards[2] {
				t.Fatal(next)
			}
		}
	}
	rounds := p.Plan([]Deck{{Cards: cards}}, Plan{Limit: 3}, rng, now.Add(11*time.Minute))
	if len(rounds) != 3 || rounds[1].Question != cards[2] {
		t.Fatal(rounds)
	}
}
