package schema

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Names is what `omnisnap version` prints: it must list exactly the schemas
// published in schema/, so a sixth schema cannot be forgotten.
func TestNamesMatchSchemaFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "schema", "*.schema.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no schema files: %v", err)
	}
	var onDisk []string
	for _, f := range files {
		onDisk = append(onDisk, strings.TrimSuffix(filepath.Base(f), ".schema.json"))
	}
	slices.Sort(onDisk)
	if !slices.Equal(onDisk, Names) {
		t.Errorf("schema.Names = %v; schema/ has %v (keep both sorted and equal)", Names, onDisk)
	}
}
