package theory

import "strconv"

func At(index int) Note           { return Note{Letter: Letter(index % 7), Octave: index / 7} }
func (n Note) Scientific() string { return n.Name() + strconv.Itoa(n.Octave) }

// Landmark returns the nearest familiar point on this clef and the signed
// number of diatonic steps to the written note.
func Landmark(c Clef, n Note) (Note, int) {
	anchors := [3]int{28, 32, 35} // middle C, treble G, upper C
	if c == Bass {
		anchors = [3]int{21, 24, 28}
	}
	best := anchors[0]
	for _, i := range anchors[1:] {
		if distance(n.Index(), i) < distance(n.Index(), best) {
			best = i
		}
	}
	return At(best), n.Index() - best
}

func distance(a, b int) int { return max(a, b) - min(a, b) }

// SignatureNotes lists the written accidentals from left to right.
func (s Signature) SignatureNotes(c Clef) []Note {
	positions := [7]int{8, 5, 9, 6, 3, 7, 4}
	if s < 0 {
		positions = [7]int{4, 7, 3, 6, 2, 5, 1}
	}
	order, alter := s.alterations()
	var notes []Note
	for i := range len(order) {
		pos := positions[i]
		if c == Bass {
			pos -= 2
		}
		n := At(c.Bottom() + pos)
		n.Alter = alter
		notes = append(notes, n)
	}
	return notes
}

// Written separates an omitted accidental from an explicit natural.
type Written struct {
	Index int
	Mark  string
}

func (s Signature) Resolve(notes []Written, bar int) []Note {
	var key [7]int
	for _, n := range s.SignatureNotes(Treble) {
		key[n.Letter] = n.Alter
	}
	local := map[int]int{}
	result := make([]Note, len(notes))
	for i, w := range notes {
		if i == bar {
			clear(local)
		}
		switch w.Mark {
		case "n":
			local[w.Index] = 0
		case "#":
			local[w.Index] = 1
		case "b":
			local[w.Index] = -1
		}
		n := At(w.Index)
		n.Alter = key[n.Letter]
		if v, ok := local[w.Index]; ok {
			n.Alter = v
		}
		result[i] = n
	}
	return result
}

func (n Note) Mark() string { return [...]string{"bb", "b", "", "#", "##"}[n.Alter+2] }

func PianoKey(firstOctave, key int) Note {
	letters := [12]Letter{0, 0, 1, 1, 2, 3, 3, 4, 4, 5, 5, 6}
	n := Note{Letter: letters[key%12], Octave: firstOctave + key/12}
	n.Alter = firstOctave*12 + key - n.Pitch()
	return n
}

type Interval struct {
	Number    int
	Quality   string
	Direction Direction
}

func Between(a, b Note) Interval {
	d := Up
	if b.Index() < a.Index() {
		d = Down
		a, b = b, a
	}
	steps := b.Index() - a.Index()
	offset := b.Pitch() - a.Pitch() - At(steps).Pitch()
	perfect := steps%7 == 0 || steps%7 == 3 || steps%7 == 4
	quality := "M"
	switch {
	case offset > 0:
		quality = "A"
	case offset == 0 && perfect:
		quality = "P"
	case offset < 0 && (perfect || offset < -1):
		quality = "d"
	case offset < 0:
		quality = "m"
	}
	return Interval{steps + 1, quality, d}
}

type Triad int

const (
	MajorTriad Triad = iota
	MinorTriad
	Diminished
	Augmented
)

func (kind Triad) Build(root Note) [3]Note {
	offsets := [4][3]int{{0, 4, 7}, {0, 3, 7}, {0, 3, 6}, {0, 4, 8}}
	var notes [3]Note
	for i, semitones := range offsets[kind] {
		n := At(root.Index() + 2*i)
		n.Alter = root.Pitch() + semitones - n.Pitch()
		notes[i] = n
	}
	return notes
}

// Durations are measured in eighth notes, including silence.
type Value string

func (v Value) Eighths() int {
	switch v {
	case "W":
		return 8
	case "H":
		return 4
	case "Q", "R":
		return 2
	case "E":
		return 1
	}
	return 0
}
