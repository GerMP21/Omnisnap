package bench

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/bench/benchtest"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// validateReport checks a report.json against bench/report.schema.json.
func validateReport(t *testing.T, data []byte) error { return benchtest.Validate(t, data) }

func fixtureReport(t *testing.T, runs int, dirty bool) *Report {
	t.Helper()
	set := &Set{Name: "fixture", Version: "1", Source: "planted", Hash: strings.Repeat("ab", 32)}
	outcomes := fixtureOutcomes()
	family := map[string]schema.Family{"firefox": schema.FamilyGecko, "webkit": schema.FamilyWebKit}
	for _, o := range outcomes {
		set.Cases = append(set.Cases, o.Case)
		for _, r := range o.Runs {
			for i := range r.Pairs {
				r.Pairs[i].Family = family[r.Pairs[i].Engine]
			}
		}
	}
	if runs > 1 {
		for i := range outcomes {
			if !outcomes[i].Missing {
				outcomes[i].Runs = append(outcomes[i].Runs, outcomes[i].Runs[0])
			}
		}
		outcomes[2].Changes = []Change{{Run: 2, Engine: "webkit", Cause: "size@p (side B)", Change: "disappeared"}}
	}
	r := NewReport("omnisnap-lab bench score --set x --bundles y --out z",
		Build{Version: "v0.3.0", Commit: strings.Repeat("c", 40), Dirty: dirty},
		Machine{OS: "linux", Arch: "amd64", CPU: "Test CPU", CPUs: 8, MemoryMB: 16000},
		[]Engine{{ID: "chrome", Family: "blink"}, {ID: "firefox", Family: "gecko", Version: "140.0"}},
		runs, time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	r.Sets = []SetReport{SetResult(set, outcomes, runs)}
	return r
}

func TestReportMatchesItsSchema(t *testing.T) {
	for _, runs := range []int{1, 2} {
		b, err := fixtureReport(t, runs, false).JSON()
		if err != nil {
			t.Fatal(err)
		}
		if err := validateReport(t, b); err != nil {
			t.Errorf("%d runs: %v", runs, err)
		}
	}
}

func TestReportSchemaRejectsAMissingMachine(t *testing.T) {
	b, _ := fixtureReport(t, 1, false).JSON()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "machine")
	b, _ = json.Marshal(m)
	if err := validateReport(t, b); err == nil {
		t.Fatal("a report without machine passed the schema")
	}
}

func TestReportContents(t *testing.T) {
	one := fixtureReport(t, 1, false)
	s := one.Sets[0]
	if len(s.Missing) != 1 || s.Missing[0] != "gone" || s.Stability.Measured || s.Worst != nil {
		t.Fatalf("one run: missing %v, stability %+v, worst %+v", s.Missing, s.Stability, s.Worst)
	}
	md := string(one.Markdown())
	for _, want := range []string{"not measured: no labels", "not measured: one run", "1/2 (50.0%", "version not recorded"} {
		if !strings.Contains(md, want) {
			t.Errorf("report.md lacks %q", want)
		}
	}
	if strings.Contains(md, "Modified tree") {
		t.Error("a clean build is flagged as modified")
	}
	two := fixtureReport(t, 2, true)
	md = string(two.Markdown())
	if lines := strings.SplitN(md, "\n", 4); !strings.Contains(lines[2], "Modified tree") {
		t.Errorf("a dirty build is not flagged in the first lines:\n%s", strings.Join(lines[:3], "\n"))
	}
	st := two.Sets[0].Stability
	if !st.Measured || st.Stable.K != 2 || st.Stable.N != 3 || !strings.Contains(md, "`ctl`, webkit, run 2") {
		t.Errorf("two runs: stability %+v", st)
	}
}
