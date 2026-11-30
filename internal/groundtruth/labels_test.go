package groundtruth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

func TestWriteLabels(t *testing.T) {
	out := t.TempDir()
	m := Mutant{Slug: "page~firefox~0", Base: "page", Engine: "firefox"}
	if err := os.MkdirAll(filepath.Join(out, m.Slug), 0o755); err != nil {
		t.Fatal(err)
	}
	label := MutantLabel{
		Target: "body > main > p", Scope: 2, Effective: true, Changed: 4,
		Positives: []string{"body", "body > main > p"},
		PositiveUIDs: map[int]bool{
			7: true, 2: true, 5: true,
		},
	}
	if err := WriteLabels(out, m, &schema.Mutation{Op: "padding-left"}, label, []string{"p|padding|body"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, m.Slug, "labels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got LabelFile
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Op != "padding-left" || !got.Effective || got.Changed != 4 || got.Scope != 2 {
		t.Errorf("labels = %+v", got)
	}
	// The uids are sorted, so two runs of the same label write the same bytes.
	want := []int{2, 5, 7}
	if len(got.PositiveUIDs) != len(want) {
		t.Fatalf("uids = %v, want %v", got.PositiveUIDs, want)
	}
	for i := range want {
		if got.PositiveUIDs[i] != want[i] {
			t.Fatalf("uids = %v, want %v", got.PositiveUIDs, want)
		}
	}
	// The exact identity and the human form are both there.
	if len(got.Positives) != 2 {
		t.Errorf("positives = %v", got.Positives)
	}
	if got.Attempts != 0 {
		t.Errorf("attempts = %d, want it absent by default", got.Attempts)
	}
	if got.Causes == nil || len(*got.Causes) != 1 || (*got.Causes)[0] != "p|padding|body" {
		t.Errorf("causes = %v", got.Causes)
	}
	// A second run of the same label writes the same bytes.
	if err := WriteLabels(out, m, &schema.Mutation{Op: "padding-left"}, label, []string{"p|padding|body"}); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(filepath.Join(out, m.Slug, "labels.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(b) {
		t.Errorf("two runs wrote different bytes:\n%s\n%s", b, again)
	}
}

// An ineffective mutant still writes a complete file, and the dataset counts
// it. When the lab diffed it, the file says so with an empty causes list;
// when it could not, there is no causes key (SPEC-ground-truth.md § 2, B20).
func TestWriteLabelsIneffective(t *testing.T) {
	for _, tc := range []struct {
		name   string
		causes []string
		want   string // the raw causes value, "" for no key
	}{
		{"diffed", []string{}, "[]"},
		{"not diffed", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := t.TempDir()
			m := Mutant{Slug: "page~firefox~1", Base: "page", Engine: "firefox"}
			if err := os.MkdirAll(filepath.Join(out, m.Slug), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := WriteLabels(out, m, &schema.Mutation{Op: "border"}, MutantLabel{}, tc.causes); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(out, m.Slug, "labels.json"))
			if err != nil {
				t.Fatal(err)
			}
			var got LabelFile
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if got.Effective || len(got.Positives) != 0 || len(got.PositiveUIDs) != 0 || got.Op != "border" {
				t.Errorf("labels = %+v", got)
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(b, &raw); err != nil {
				t.Fatal(err)
			}
			if gotRaw := string(raw["causes"]); gotRaw != tc.want {
				t.Errorf("causes = %q, want %q in\n%s", gotRaw, tc.want, b)
			}
		})
	}
}
