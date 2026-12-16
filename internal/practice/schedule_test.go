package practice

import (
	"math/rand/v2"
	"testing"
	"time"
)

func TestReviewPriority(t *testing.T) {
	decks := Decks()
	cards := decks[1].Cards[:2]
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewPCG(1, 2))
	for _, tc := range []struct {
		name      string
		stability float64
		delay     time.Duration
		want      int
	}{
		{"older memory", 1, -time.Hour, 1},
		{"weaker memory", 4, -time.Hour, 0},
		{"not due", 0.1, time.Hour, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p Progress
			for i, q := range cards {
				r := Round{Question: q}
				if err := r.Submit(&p, q.Answer, now.Add(-48*time.Hour)); err != nil {
					t.Fatal(err)
				}
				c := p.Schedule[q.id()]
				c.Stability = 1
				if i == 1 {
					c.Stability = tc.stability
					c.Due = now.Add(tc.delay)
					p.FirstSeen[q.id()] = now.Add(-100 * time.Hour)
				}
				p.Schedule[q.id()] = c
			}
			r, _, ok := p.Draw(cards, rng, now)
			if !ok || r.Question != cards[tc.want] || !r.Review {
				t.Fatal(r)
			}
			row := p.Dashboard(decks, now)[0]
			if row.Deck != 1 || row.Seen != 2 || row.review != r.Question || row.Recall >= p.Dashboard(decks, now.Add(-24*time.Hour))[0].Recall {
				t.Fatal(row)
			}
			if !p.Valid(decks) {
				t.Fatal(p)
			}
			p.FirstSeen[cards[0].id()] = now
			if p.Valid(decks) {
				t.Fatal("future first review")
			}
		})
	}
}
