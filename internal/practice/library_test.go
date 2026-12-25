package practice

import (
	"path/filepath"
	"slices"
	"stave-tui/internal/storage"
	"testing"
	"time"
)

func TestLibrary(t *testing.T) {
	decks := append(Decks(), Library()...)
	count := 0
	var p Progress
	now := time.Now()
	for _, d := range decks {
		if len(d.Cards) == 0 {
			t.Fatal(d.Name)
		}
		count += len(d.Cards)
		r := Round{Question: d.Cards[0], Elapsed: 1250 * time.Millisecond}
		if err := r.Timeout(&p, now); err != nil {
			t.Fatal(err)
		}
	}
	if len(Index(decks)) != count {
		t.Fatal("duplicate ID")
	}
	t.Logf("%d cards", count)
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := storage.Save(path, p); err != nil {
		t.Fatal(err)
	}
	var loaded Progress
	if err := storage.Load(path, &loaded); err != nil || !loaded.Valid(decks) || loaded.History[0].Elapsed != 1250*time.Millisecond {
		t.Fatal(err, loaded)
	}
	for _, q := range slices.Clone(loaded.Missed) {
		r := Round{Question: q, Review: true}
		if err := r.Submit(&loaded, q.Answer, now.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if len(loaded.Missed) != 0 || !loaded.Valid(decks) {
		t.Fatal("review did not clear")
	}
}
