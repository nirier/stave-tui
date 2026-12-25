package practice

import (
	"fmt"
	"stave-tui/internal/theory"
	"strconv"
	"strings"
)

// Figure is a bounded, comparable score fragment. The barline precedes
// Notes[Bar]. Zero means that the entire prompt occupies one measure.
type Figure struct {
	Signature  theory.Signature
	Notes      [6]theory.Written
	Count, Bar int
}

func (q Question) Written() []theory.Written { return q.Figure.Notes[:q.Figure.Count] }
func (q Question) Resolved() []theory.Note {
	return q.Figure.Signature.Resolve(q.Written(), q.Figure.Bar)
}

func (q Question) KeyboardStart() int {
	if q.Clef == theory.Bass {
		return 2
	}
	return 4
}

func (q Question) Extended() bool { return q.Rule >= Keyboard }

func Library() []Deck {
	var result []Deck
	specs := []struct {
		rule Rule
		name string
	}{
		{Keyboard, "Keyboard"}, {Octave, "Octaves"}, {Place, "Place note"},
		{Signature, "Staff signatures"}, {Context, "Accidental scope"},
		{Distance, "Intervals"}, {Chord, "Triads"}, {Rhythm, "Rhythm"}, {Read, "Reading runs"},
	}
	for _, spec := range specs {
		d := Deck{Name: spec.name}
		add := func(q Question) {
			q.Skill, q.Rule = spec.name, spec.rule
			if q.Figure.Count > 0 {
				q.Note = theory.At(q.Figure.Notes[0].Index)
			}
			d.Cards = append(d.Cards, q)
		}
		if spec.rule == Rhythm {
			for _, pattern := range []string{"Q", "R", "E E", "H", "Q R", "E Q E", "Q E E", "H Q", "Q H", "R E E Q", "E E H", "H R", "Q Q Q", "W", "H H", "E E Q H", "Q R Q Q", "E Q E H"} {
				total := 0
				for v := range strings.FieldsSeq(pattern) {
					total += theory.Value(v).Eighths()
				}
				add(Question{Prompt: pattern, Answer: strconv.Itoa(total / 2)})
			}
		}
		for _, c := range []theory.Clef{theory.Treble, theory.Bass} {
			base := c.Bottom()
			switch spec.rule {
			case Keyboard:
				for key := range 24 {
					q := Question{Clef: c}
					n := theory.PianoKey(q.KeyboardStart(), key)
					if n.Index() < base-4 || n.Index() > base+12 {
						continue
					}
					q.Note = n
					q.Mark = n.Mark()
					q.Prompt = n.Scientific()
					q.Answer = q.Prompt
					add(q)
				}
			case Octave, Place:
				for i := -2; i <= 10; i++ {
					n := theory.At(base + i)
					add(Question{Clef: c, Note: n, Prompt: n.Scientific(), Answer: n.Scientific()})
				}
			case Signature:
				for sig := theory.Signature(-7); sig <= 7; sig++ {
					for _, kind := range []theory.Kind{theory.Major, theory.Natural} {
						add(Question{Clef: c, Prompt: fmt.Sprintf("%s/%d", kind, sig), Answer: sig.Degrees(kind, theory.Up)[0].Name(), Figure: Figure{Signature: sig}})
					}
				}
			case Context:
				for _, sig := range []theory.Signature{-3, -2, -1, 1, 2, 3} {
					for _, n := range sig.SignatureNotes(c) {
						for variant := range 4 {
							i := n.Index()
							f := Figure{Signature: sig, Count: 3, Notes: [6]theory.Written{{Index: i, Mark: "n"}, {Index: i - 1}, {Index: i}}}
							switch variant {
							case 1:
								f.Bar = 2
							case 2:
								if i-base >= 4 {
									f.Notes[2].Index -= 7
								} else {
									f.Notes[2].Index += 7
								}
							case 3:
								if n.Alter > 0 {
									f.Notes[0].Mark = "b"
								} else {
									f.Notes[0].Mark = "#"
								}
							}
							q := Question{Clef: c, Figure: f, Prompt: fmt.Sprintf("%d/%d/%d", sig, i, variant)}
							q.Answer = q.Resolved()[2].Name()
							add(q)
						}
					}
				}
			case Distance:
				for i := range 9 {
					for j := range 9 {
						if i-j > 7 || j-i > 7 {
							continue
						}
						a, b := theory.At(base+i), theory.At(base+j)
						span := theory.Between(a, b)
						add(Question{Clef: c, Prompt: a.Scientific() + "/" + b.Scientific(), Answer: strconv.Itoa(span.Number), Figure: Figure{Count: 2, Notes: [6]theory.Written{{Index: base + i}, {Index: base + j}}}})
					}
				}
			case Chord:
				for i := -1; i <= 5; i++ {
					for kind := theory.MajorTriad; kind <= theory.Augmented; kind++ {
						notes := kind.Build(theory.At(base + i))
						f := Figure{Count: 3}
						for j, n := range notes {
							f.Notes[j] = theory.Written{Index: n.Index(), Mark: n.Mark()}
						}
						// Double accidentals need a wider column than this beginner set.
						if len(notes[2].Mark()) > 1 {
							continue
						}
						add(Question{Clef: c, Prompt: fmt.Sprintf("%d/%d", i, kind), Answer: strconv.Itoa(int(kind) + 1), Figure: f})
					}
				}
			case Read:
				for _, steps := range [][]int{{0, 1, 2}, {0, 2, 1}, {0, -1, -2}, {0, 0, 2, 1}, {0, 1, 3, 2}, {0, -2, -1, 0}, {0, 2, 1, 3, 1, 0}, {0, -1, 1, 0, -2, -1}, {0, 1, 2, 0, 1, 3}} {
					for start := range 9 {
						f := Figure{Count: len(steps)}
						answer := ""
						for i, step := range steps {
							pos := start + step
							if pos < -1 || pos > 9 {
								break
							}
							f.Notes[i].Index = base + pos
							answer += theory.At(base + pos).Name()
						}
						if len(answer) == len(steps) {
							add(Question{Clef: c, Prompt: fmt.Sprintf("%d/%s", start, answer), Answer: answer, Figure: f})
						}
					}
				}
			}
		}
		result = append(result, d)
	}
	return result
}
