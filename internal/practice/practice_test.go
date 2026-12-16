package practice

import (
	"math/rand/v2"
	"testing"
)

func TestReview(t *testing.T) {
	var p Progress
	decks := Decks()
	rng := rand.New(rand.NewPCG(1, 2))
	if _, ok := Draw(nil, rng, true); ok {
		t.Fatal("empty draw")
	}
	r, _ := Draw(decks[0].Cards, rng, false)
	r.Submit(&p, "Z")
	r.Submit(&p, r.Answer)
	if !p.Valid(decks) || len(p.Missed) != 1 || p.Scores[r.Skill] != (Score{0, 1}) {
		t.Fatal(p)
	}
	r, _ = Draw(p.Missed, rng, true)
	r.Submit(&p, r.Answer)
	if len(p.Missed) != 0 || p.Scores["Review"] != (Score{1, 1}) {
		t.Fatal(p)
	}
}
