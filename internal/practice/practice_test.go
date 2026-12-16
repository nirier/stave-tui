package practice

import (
	"math/rand/v2"
	"path/filepath"
	"stave-tui/internal/storage"
	"testing"
	"time"
)

func TestReview(t *testing.T) {
	decks := Decks()
	ids := map[string]bool{}
	for _, d := range decks {
		for _, q := range d.Cards {
			if ids[q.id()] {
				t.Fatal(q)
			}
			ids[q.id()] = true
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cards := decks[0].Cards
	for _, tc := range []struct {
		wrong bool
		delay time.Duration
	}{{true, time.Minute}, {false, 10 * time.Minute}} {
		var p Progress
		if _, _, ok := p.Draw(nil, rng, now); ok {
			t.Fatal("empty")
		}
		r, _, _ := p.Draw(cards, rng, now)
		answer := r.Answer
		if tc.wrong {
			answer = "Z"
		}
		if err := r.Submit(&p, answer, now); err != nil {
			t.Fatal(err)
		}
		r.Submit(&p, r.Answer, now)
		path := filepath.Join(t.TempDir(), "progress.json")
		if err := storage.Save(path, p); err != nil {
			t.Fatal(err)
		}
		var saved Progress
		if err := storage.Load(path, &saved); err != nil {
			t.Fatal(err)
		}
		p = saved
		c := p.Schedule[r.id()]
		if !p.Valid(decks) || c.Reps != 1 || !c.Due.Equal(now.Add(tc.delay)) || p.Scores[r.Skill].Attempts != 1 {
			t.Fatal(p)
		}
		if next, _, ok := p.Draw(cards, rng, now); !ok || next.Question == r.Question {
			t.Fatal(next)
		}
		next, _, ok := p.Draw(cards, rng, c.Due)
		if !ok || next.Question != r.Question || !next.Review {
			t.Fatal(next)
		}
		if err := next.Submit(&p, next.Answer, c.Due); err != nil || len(p.Missed) != 0 || p.Scores["Review"] != (Score{1, 1}) || !p.Valid(decks) {
			t.Fatal(err, p)
		}
		if !tc.wrong {
			mature := p.Schedule[r.id()]
			if mature.Due.Sub(c.Due) < 24*time.Hour {
				t.Fatal(mature)
			}
			lapse, _, ok := p.Draw(cards, rng, mature.Due)
			if !ok || lapse.Submit(&p, "Z", mature.Due) != nil || p.Schedule[r.id()].Lapses != 1 || !p.Valid(decks) {
				t.Fatal(p)
			}
		}
		p.Schedule["bad"] = c
		if p.Valid(decks) {
			t.Fatal("unknown card")
		}
	}
	legacy := Progress{Missed: cards[:1]}
	if r, _, ok := legacy.Draw(cards, rng, now); !ok || !r.Review || r.Question != cards[0] {
		t.Fatal(r)
	}
}
