//go:build e2e

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/bench/benchtest"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// capability benchmark-harness, "Scoring works on bundles already on disk":
// `bench score` on the golden planted captures must agree with the gate,
// case by case, on Report-tier recall per pair, budgets, controls and the
// knowledge-base pages. One scorer, with the gate's parity as its test
// (add-benchmark-harness, design decision 3).

const plantedSetDir = "../../bench/sets/planted"

func TestPlantedBenchParity(t *testing.T) {
	if testing.Short() {
		t.Skip("benchmark parity")
	}
	gate := gateResults(t)
	if diffs := parityDiffs(t, plantedSetDir, gate); len(diffs) > 0 {
		t.Errorf("bench score disagrees with TestPlantedGates:\n%s", strings.Join(diffs, "\n"))
	}

	// The test must notice a wrong answer key: change one expected element
	// in a copy of the manifest and the parity breaks.
	b, err := os.ReadFile(filepath.Join(plantedSetDir, "set.json"))
	if err != nil {
		t.Fatal(err)
	}
	const from = `"#target"`
	if !strings.Contains(string(b), from) {
		t.Fatalf("no %s in the planted manifest", from)
	}
	dir := t.TempDir()
	broken := strings.Replace(string(b), from, `"#not-the-target"`, 1)
	if err := os.WriteFile(filepath.Join(dir, "set.json"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if diffs := parityDiffs(t, dir, gate); len(diffs) == 0 {
		t.Error("a manifest with a wrong expected element still agrees with the gate")
	}
}

// gateOutcome is what the gate computes for one page and engine pair.
type gateOutcome struct {
	found, budgetBreak bool
	reports            int
}

// gateResults runs the gate's own comparison on every golden page.
func gateResults(t *testing.T) map[string]gateOutcome {
	t.Helper()
	pages, err := groundtruth.LoadPlanted("../../testdata/planted")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]gateOutcome{}
	for _, page := range pages {
		if _, err := os.Stat(filepath.Join(gateGoldenDir, page.Slug, "chrome-a.json")); err != nil {
			continue
		}
		for _, eng := range []string{"firefox", "webkit"} {
			pair := goldenPair(t, page.Slug, eng)
			var g gateOutcome
			for _, c := range pair.Causes {
				if c.Tier == schema.TierReport {
					g.reports++
				}
			}
			if page.Kind == groundtruth.KindPlanted {
				for _, group := range page.Expect {
					g.found = hit(pair.Causes, group.AnyOf)
				}
				g.budgetBreak = page.MaxFindings != nil && len(pair.Causes) > *page.MaxFindings
			}
			out[page.Slug+"/"+eng] = g
		}
	}
	return out
}

// parityDiffs scores the golden captures with the set at setDir and lists
// every case where the result differs from the gate's.
func parityDiffs(t *testing.T, setDir string, gate map[string]gateOutcome) []string {
	t.Helper()
	r, err := bench.Score(setDir, gateGoldenDir, "omnisnap-lab bench score (TestBenchParity)", "../..", time.Time{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	js, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := benchtest.Validate(t, js); err != nil {
		t.Errorf("the report does not match bench/report.schema.json: %v", err)
	}
	s := r.Sets[0]
	if len(s.Missing) > 0 {
		t.Fatalf("cases without golden captures: %v", s.Missing)
	}
	var diffs []string
	differ := func(format string, a ...any) { diffs = append(diffs, fmt.Sprintf(format, a...)) }
	for _, c := range s.Results {
		if len(c.Runs) != 1 {
			t.Fatalf("%s: %d runs; the golden captures are one run", c.ID, len(c.Runs))
		}
		for _, p := range c.Runs[0].Pairs {
			g, ok := gate[c.ID+"/"+p.Engine]
			if !ok {
				differ("%s/%s: the gate did not score it", c.ID, p.Engine)
				continue
			}
			switch {
			case c.Category == "native-controls":
				// The gate ignores the native page.
			case c.Kind == bench.KindBug && p.Relevant:
				if g.found != p.HitReport {
					differ("%s/%s: gate found %v, bench found %v", c.ID, p.Engine, g.found, p.HitReport)
				}
				if g.budgetBreak != p.BudgetBreak {
					differ("%s/%s: gate budget break %v, bench %v", c.ID, p.Engine, g.budgetBreak, p.BudgetBreak)
				}
			default:
				// Controls, knowledge-base pages, and the pairs a bug does
				// not live in: every Report cause is a false alarm.
				if g.reports != p.FalseAlarms {
					differ("%s/%s: gate %d Report cause(s), bench %d false alarm(s)", c.ID, p.Engine, g.reports, p.FalseAlarms)
				}
			}
		}
	}
	return diffs
}
