package theory

import "strings"

type Letter int
type Note struct {
	Letter        Letter
	Alter, Octave int
}

func (n Note) Name() string {
	return string("CDEFGAB"[n.Letter]) + [...]string{"bb", "b", "", "#", "##"}[n.Alter+2]
}
func (n Note) Pitch() int { return 12*n.Octave + [...]int{0, 2, 4, 5, 7, 9, 11}[n.Letter] + n.Alter }
func (n Note) Index() int { return 7*n.Octave + int(n.Letter) }

type Clef string

const (
	Treble Clef = "Treble"
	Bass   Clef = "Bass"
)

func (c Clef) Bottom() int {
	if c == Bass {
		return 18
	}
	return 30
} // G2 and E4

type Kind string

const (
	Major    Kind = "Major"
	Natural  Kind = "Natural minor"
	Harmonic Kind = "Harmonic minor"
	Melodic  Kind = "Melodic minor"
)

type Direction string

const (
	Up   Direction = "ascending"
	Down Direction = "descending"
)

type Signature int

func (s Signature) alterations() (string, int) {
	if s < 0 {
		return "BEADGCF"[:-s], -1
	}
	return "FCGDAEB"[:s], 1
}

func (s Signature) String() string {
	if s == 0 {
		return "no sharps or flats"
	}
	order, alter := s.alterations()
	mark := "#"
	if alter < 0 {
		mark = "b"
	}
	var notes []string
	for _, l := range order {
		notes = append(notes, string(l)+mark)
	}
	return strings.Join(notes, " ")
}

// Degrees returns tonic-first degree order even for descending exercises.
func (s Signature) Degrees(k Kind, d Direction) [7]Note {
	root := int(s) * 4
	if k != Major {
		root += 5
	}
	root = (root + 35) % 7
	order, alter := s.alterations()
	var notes [7]Note
	for i := range notes {
		n := Note{Letter: Letter((root + i) % 7), Octave: 4 + (root+i)/7}
		if strings.IndexByte(order, "CDEFGAB"[n.Letter]) >= 0 {
			n.Alter = alter
		}
		if k == Harmonic && i == 6 || k == Melodic && d == Up && i >= 5 {
			n.Alter++
		}
		notes[i] = n
	}
	return notes
}
