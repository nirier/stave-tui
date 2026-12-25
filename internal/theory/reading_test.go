package theory

import (
	"slices"
	"testing"
)

func TestWritten(t *testing.T) {
	for _, tc := range []struct {
		sig  Signature
		clef Clef
		want []string
	}{
		{7, Treble, []string{"F#5", "C#5", "G#5", "D#5", "A#4", "E#5", "B#4"}},
		{-7, Bass, []string{"Bb2", "Eb3", "Ab2", "Db3", "Gb2", "Cb3", "Fb2"}},
	} {
		var got []string
		for _, n := range tc.sig.SignatureNotes(tc.clef) {
			got = append(got, n.Scientific())
		}
		if !slices.Equal(got, tc.want) {
			t.Fatal(got)
		}
	}
	for _, tc := range []struct {
		bar  int
		want []string
	}{
		{0, []string{"F#4", "F4", "F#5", "F4"}},
		{3, []string{"F#4", "F4", "F#5", "F#4"}},
	} {
		var got []string
		for _, n := range Signature(1).Resolve([]Written{{31, ""}, {31, "n"}, {38, ""}, {31, ""}}, tc.bar) {
			got = append(got, n.Scientific())
		}
		if !slices.Equal(got, tc.want) {
			t.Fatal(got)
		}
	}
}

func TestReading(t *testing.T) {
	for _, tc := range []struct {
		a, b Note
		want Interval
	}{
		{At(31), At(34), Interval{4, "A", Up}},
		{At(34), At(38), Interval{5, "d", Up}},
		{At(30), At(28), Interval{3, "M", Down}},
		{At(28), At(35), Interval{8, "P", Up}},
	} {
		if got := Between(tc.a, tc.b); got != tc.want {
			t.Fatal(got)
		}
	}
	for i, want := range []string{"CEG", "CEbG", "CEbGb", "CEG#"} {
		ns := Triad(i).Build(At(28))
		if got := ns[0].Name() + ns[1].Name() + ns[2].Name(); got != want {
			t.Fatal(got)
		}
	}
	for key, want := range map[int]string{0: "C4", 1: "C#4", 11: "B4", 12: "C5", 23: "B5"} {
		if got := PianoKey(4, key).Scientific(); got != want {
			t.Fatal(got)
		}
	}
	for _, tc := range []struct {
		c     Clef
		idx   int
		want  string
		delta int
	}{{Treble, 33, "G4", 1}, {Bass, 23, "F3", -1}, {Treble, 28, "C4", 0}} {
		n, d := Landmark(tc.c, At(tc.idx))
		if n.Scientific() != tc.want || d != tc.delta {
			t.Fatal(n, d)
		}
	}
}
