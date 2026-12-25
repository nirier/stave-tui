package practice

import (
	"fmt"
	"github.com/open-spaced-repetition/go-fsrs/v4"
	"slices"
	"stave-tui/internal/theory"
	"time"
)

type Rule int

const (
	Letter Rule = iota
	Spell
	Degree
	Keyboard
	Octave
	Place
	Signature
	Context
	Distance
	Chord
	Rhythm
	Read
)

type Question struct {
	Skill, Prompt, Answer string
	Rule                  Rule
	Clef                  theory.Clef
	Note                  theory.Note
	Mark                  string
	Grand                 bool
	Figure                Figure
}
type Deck struct {
	Name  string
	Cards []Question
}

func Decks() []Deck {
	var decks []Deck
	for _, name := range []string{"Treble", "Bass", "Grand staff", "Ledger lines", "Accidentals"} {
		deck := Deck{Name: name}
		if name == "Grand staff" {
			deck.Cards = append(deck.Cards, Question{Skill: name, Prompt: "Name the letter", Clef: theory.Treble, Grand: true, Note: theory.Note{Octave: 4}, Answer: "C"})
		}
		for _, c := range []theory.Clef{theory.Treble, theory.Bass} {
			if name == "Treble" && c != theory.Treble || name == "Bass" && c != theory.Bass {
				continue
			}
			for pos := -4; pos <= 12; pos++ {
				ledger := pos < -1 || pos > 9
				if (name == "Ledger lines") != ledger {
					continue
				}
				index := c.Bottom() + pos
				if name == "Grand staff" && (index < 18 || index > 38) {
					continue
				}
				n := theory.Note{Letter: theory.Letter(index % 7), Octave: index / 7}
				q := Question{Skill: name, Prompt: "Name the letter", Clef: c, Grand: name == "Grand staff", Note: n, Answer: n.Name()}
				if name == "Accidentals" {
					q.Rule = Spell
					q.Prompt = "Spell the note"
					for a, mark := range []string{"b", "n", "#"} {
						q.Mark = mark
						q.Note.Alter = a - 1
						q.Answer = q.Note.Name()
						deck.Cards = append(deck.Cards, q)
					}
				} else {
					deck.Cards = append(deck.Cards, q)
				}
			}
		}
		decks = append(decks, deck)
	}
	for _, k := range []theory.Kind{theory.Major, theory.Natural, theory.Harmonic, theory.Melodic} {
		deck := Deck{Name: string(k)}
		for sig := theory.Signature(-4); sig <= 4; sig++ {
			for _, dir := range []theory.Direction{theory.Up, theory.Down} {
				if k != theory.Melodic && dir == theory.Down {
					continue
				}
				notes := sig.Degrees(k, dir)
				label := notes[0].Name() + " " + string(k)
				if k == theory.Melodic {
					label += " " + string(dir)
				}
				for i, n := range notes {
					deck.Cards = append(deck.Cards, Question{Skill: deck.Name, Rule: Spell, Prompt: fmt.Sprintf("%s / degree %d = ?", label, i+1), Answer: n.Name()},
						Question{Skill: deck.Name, Rule: Degree, Prompt: label + " / degree of " + n.Name() + "?", Answer: fmt.Sprint(i + 1)})
				}
			}
		}
		decks = append(decks, deck)
	}
	keys := Deck{Name: "Key signatures"}
	for sig := theory.Signature(-7); sig <= 7; sig++ {
		for _, k := range []theory.Kind{theory.Major, theory.Natural} {
			keys.Cards = append(keys.Cards, Question{Skill: keys.Name, Rule: Spell, Prompt: fmt.Sprintf("%s / %s / tonic?", k, sig), Answer: sig.Degrees(k, theory.Up)[0].Name()})
		}
	}
	return append(decks, keys)
}

type Score struct{ Correct, Attempts uint64 }
type Progress struct {
	History   []Attempt
	Scores    map[string]Score
	Missed    []Question
	Schedule  map[string]fsrs.Card
	FirstSeen map[string]time.Time
}

func (p Progress) Valid(decks []Deck) bool {
	for _, s := range p.Scores {
		if s.Correct > s.Attempts {
			return false
		}
	}
	for _, q := range p.Missed {
		if !slices.ContainsFunc(decks, func(d Deck) bool { return slices.Contains(d.Cards, q) }) {
			return false
		}
	}
	return p.validSchedule(decks)
}

type Round struct {
	Question
	Elapsed   time.Duration
	Drill     bool
	Review    bool
	Submitted string
	TimedOut  bool
}

func (r Round) Done() bool { return r.TimedOut || r.Submitted != "" }

func (r *Round) Timeout(p *Progress, now time.Time) error {
	return r.grade(p, "", now)
}

func (r *Round) Submit(p *Progress, answer string, now time.Time) error {
	if answer == "" {
		return nil
	}
	return r.grade(p, answer, now)
}

func (r *Round) grade(p *Progress, answer string, now time.Time) error {
	if r.Done() {
		return nil
	}
	if !r.Drill {
		if err := r.schedule(p, answer, now); err != nil {
			return err
		}
	}
	r.Submitted = answer
	r.TimedOut = answer == ""
	p.History = append(p.History, Attempt{Card: r.id(), When: now, Elapsed: r.Elapsed, Submitted: answer, Review: r.Review, Drill: r.Drill})
	return nil
}

func (r Round) schedule(p *Progress, answer string, now time.Time) error {
	id := r.id()
	card, ok := p.Schedule[id]
	if !ok {
		card = fsrs.NewCard(now)
	}
	rating := fsrs.Again
	if answer != "" && answer == r.Answer {
		rating = fsrs.Good
	}
	info, err := fsrs.NewFSRS(fsrs.DefaultParam()).Next(card, now, rating)
	if err != nil {
		return err
	}
	if p.Schedule == nil {
		p.Schedule = make(map[string]fsrs.Card)
	}
	if p.FirstSeen == nil {
		p.FirstSeen = make(map[string]time.Time)
	}
	if p.FirstSeen[id].IsZero() {
		p.FirstSeen[id] = now
		if ok {
			p.FirstSeen[id] = card.LastReview
		}
	}
	p.Schedule[id] = info.Card
	key := r.Skill
	if r.Review {
		key = "Review"
	}
	if p.Scores == nil {
		p.Scores = make(map[string]Score)
	}
	score := p.Scores[key]
	score.Attempts++
	i := slices.Index(p.Missed, r.Question)
	if answer != "" && answer == r.Answer {
		score.Correct++
		if r.Review && i >= 0 {
			p.Missed = slices.Delete(p.Missed, i, i+1)
		}
	} else if i < 0 {
		p.Missed = append(p.Missed, r.Question)
	}
	p.Scores[key] = score
	return nil
}
