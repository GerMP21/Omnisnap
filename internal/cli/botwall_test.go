package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// settle-public-surface-questions group 7 (backlog B7 row 7): a small page is
// a bot wall only under an empty or challenge title. Any other small page is
// compared and each of its results says how small it is, unless
// --allow-small-pages.

// smallPage is what extract.js returns for a page of n elements titled title.
func smallPage(n int, title string) string {
	b, _ := json.Marshal(map[string]any{
		"meta": map[string]any{"url": "u", "title": title, "ua": "UA", "vw": 1280, "vh": 800, "cw": 1280, "dpr": 1,
			"docW": 1280, "docH": 900, "nodes": n, "truncated": false, "fonts": map[string]any{"loaded": []string{}, "failed": []string{}}},
		"root": map[string]any{"t": "html", "b": []float64{0, 0, 1280, 900}, "d": "block"},
	})
	return string(b)
}

func TestSmallPageIsComparedWithAWarning(t *testing.T) {
	for _, allow := range []bool{false, true} {
		m := &fakeMachine{browsers: fiveEngines(), extract: map[string]string{"chrome": smallPage(23, "Fast.com")}}
		out := filepath.Join(t.TempDir(), "out")
		args := []string{"https://example.com/", "--out", out, "--quiet", "--runs", "1", "--baseline", "chrome"}
		if allow {
			args = append(args, "--allow-small-pages")
		}
		if code, _, stderr := run(t, m, args...); code != ExitOK {
			t.Fatalf("allow=%v: exit %d; stderr %s", allow, code, stderr)
		}
		s := readSummary(t, out)
		if len(s.Results) == 0 {
			t.Fatalf("allow=%v: no results", allow)
		}
		const want = "small page: 23 elements on the baseline"
		for _, r := range s.Results {
			if r.Status != "ok" {
				t.Errorf("allow=%v: %s is %s; want compared", allow, r.Engine.Engine, r.Status)
			}
			if got := slices.Contains(r.Warnings, want); got == allow {
				t.Errorf("allow=%v: %s warnings %q", allow, r.Engine.Engine, r.Warnings)
			}
		}
	}
}

func TestChallengeTitleIsABotWall(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines(), extract: map[string]string{"chrome": smallPage(12, "Just a moment...")}}
	out := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := run(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1", "--baseline", "chrome"); code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	b, err := os.ReadFile(filepath.Join(out, "example.com", "failed.json"))
	if err != nil {
		entries, _ := os.ReadDir(out)
		t.Fatalf("no failed.json: %v (bundle holds %v)", err, entries)
	}
	if !strings.Contains(string(b), `12 elements titled \"Just a moment...\"`) {
		t.Errorf("failed.json %s; want the count and the title", b)
	}
}
