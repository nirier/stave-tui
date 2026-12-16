package theory

import "testing"

func TestScales(t *testing.T) {
	for _, tc := range []struct {
		s    Signature
		k    Kind
		d    Direction
		want string
	}{
		{-1, Major, Up, "FGABbCDE"}, {6, Major, Up, "F#G#A#BC#D#E#"},
		{0, Natural, Up, "ABCDEFG"}, {0, Harmonic, Down, "ABCDEFG#"},
		{0, Melodic, Up, "ABCDEF#G#"}, {0, Melodic, Down, "ABCDEFG"},
	} {
		var got string
		for _, n := range tc.s.Degrees(tc.k, tc.d) {
			got += n.Name()
		}
		if got != tc.want {
			t.Errorf("%v got %s", tc, got)
		}
	}
	if (Note{6, 1, 3}).Pitch() != (Note{0, 0, 4}).Pitch() {
		t.Error("B#3 != C4")
	}
}
