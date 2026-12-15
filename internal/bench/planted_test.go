package bench

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// The committed planted set is what `omnisnap-lab bench planted-set` writes
// from the expectations today: regenerate it when they change.
func TestPlantedSetIsCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	pages, err := groundtruth.LoadPlanted(filepath.Join(root, PlantedDir))
	if err != nil {
		t.Fatal(err)
	}
	s, err := PlantedSet(pages)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "bench", "sets", "planted", "set.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("bench/sets/planted/set.json is out of date: run `go run ./cmd/omnisnap-lab bench planted-set`")
	}
	loaded, err := Load(filepath.Join(root, "bench", "sets", "planted"))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[Kind]int{}
	for _, c := range loaded.Cases {
		counts[c.Kind]++
	}
	if len(loaded.Cases) != 31 || counts[KindBug] != 24 || counts[KindControl] != 4 || counts[KindExpectedDifference] != 3 {
		t.Fatalf("cases %d, by kind %v; want 31: 24 bug, 4 control, 3 expected-difference", len(loaded.Cases), counts)
	}
}
