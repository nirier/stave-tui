package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	var n int
	if Load(path, &n) != nil || Save(path, 42) != nil || Load(path, &n) != nil || n != 42 {
		t.Fatal(n)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if Load(path, &n) == nil {
		t.Fatal("accepted broken file")
	}
}
