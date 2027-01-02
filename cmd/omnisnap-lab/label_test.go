package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/triage"
)

// TestDatasetIgnoresRealSiteLabels: labelled real-site causes measure
// precision and are never training data (capability real-site-precision). The
// export of the very pages the labels are about must be the same whether the
// labels exist, say something else, or cannot be read; and the exporter's code
// must not name their directory.
func TestDatasetIgnoresRealSiteLabels(t *testing.T) {
	for _, src := range []string{"main.go", filepath.Join("..", "..", "internal", "groundtruth", "dataset.go")} {
		b, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		code := string(b)
		if src == "main.go" {
			_, code, _ = strings.Cut(code, "func datasetExport(")
			code, _, _ = strings.Cut(code, "\nfunc ")
		}
		if strings.Contains(code, "real-sites") || strings.Contains(code, "RealSites") {
			t.Errorf("%s: the dataset export names the labelled corpus", src)
		}
	}

	root := t.TempDir()
	t.Chdir(root)
	const site = "t-a.example"
	const id = site + "@firefox|width|div"
	features := make([]float64, len(triage.FeatureNames))
	findings, err := json.Marshal(map[string]any{"slug": site, "pairs": []any{map[string]any{
		"engine": "firefox", "causes": []any{map[string]any{"id": id}}, "features": map[string]any{id: features}}}})
	if err != nil {
		t.Fatal(err)
	}
	labels := filepath.Join("bench", "sets", "real-sites", "labels.json")
	for _, d := range []string{filepath.Join("bundles", site), filepath.Dir(labels)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join("bundles", site, "findings.json"), findings, 0o644); err != nil {
		t.Fatal(err)
	}
	export := func() string {
		t.Helper()
		if err := datasetExport([]string{"--bundles", "bundles"}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile("dataset.csv")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	without := export()
	if !strings.Contains(without, id+",0,") {
		t.Fatalf("the fixture exports no natural row:\n%s", without)
	}
	for _, label := range []string{"bug", "capture"} {
		b := `{"schema":"real-site-labels/1","seed":"s","round":1,"labels":[{"id":"x","case":"` + site + `","engine":"firefox","finding":"` + id + `","sampled":true,"owner":{"label":"` + label + `","date":"2026-12-22"}}]}`
		if err := os.WriteFile(labels, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := export(); got != without {
			t.Errorf("a %q label changed the dataset", label)
		}
	}
	if err := os.WriteFile(labels, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := export(); got != without {
		t.Error("an unreadable labels.json changed the dataset")
	}
}
