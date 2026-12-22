package bench

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// liveReport is a two-run mutation report: 12 mutants, all found in run 1 and
// the first 3 missed in run 2, each with 7 changed causes.
func liveReport(t *testing.T) *Report {
	t.Helper()
	r := fixtureReport(t, 2, false)
	s := &r.Sets[0]
	hash := strings.Repeat("ab", 32)
	s.Mutation = &MutationInfo{Sites: "sites.json", SitesSHA256: hash, SitesGenerated: "2026-12-16T00:00:00Z", SitesRejected: map[string]int{},
		TrainingSHA256: hash, MutateJSSHA256: hash, Excluded: map[string]string{}, Ineffective: map[string]map[string]int{},
		FirstSession: "2026-12-16", LastSession: "2026-12-17"}
	s.Results, s.Missing, s.Stability.Unstable = nil, nil, nil
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("t-x.com~firefox~%d", i)
		stable := false
		s.Results = append(s.Results, CaseResult{ID: id, Kind: KindBug, Stable: &stable, Source: "mutation", Origin: "external",
			Expect: []string{"p.expected"}, Runs: []CaseScore{{Found: true, FoundAny: true, Pairs: []PairScore{}}, {Found: i >= 3, FoundAny: true}}})
		u := UnstableOne{Case: id}
		for j := 0; j < 7; j++ {
			u.Changes = append(u.Changes, Change{Run: 2, Engine: "firefox", Cause: fmt.Sprintf("width@p.n%d (side B)", j), Change: "appeared"})
		}
		s.Stability.Unstable = append(s.Stability.Unstable, u)
		s.Missing = append(s.Missing, "missing-"+id)
	}
	return r
}

func TestAMutationReportIsCompactAndRendersAgain(t *testing.T) {
	dir := t.TempDir()
	if err := WriteReport(dir, liveReport(t)); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	js, md := read("report.json"), read("report.md")
	if err := validateReport(t, []byte(js)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(js, "p.expected") || strings.Contains(js, "p.n5") || !strings.Contains(js, `"total": 7`) {
		t.Error("report.json keeps the expected elements or every change")
	}
	for _, want := range []string{"Same detection in every run, Report tier | 9/12", "Report or Info | 12/12", "| width | 84 |", "12 missing (listed in `report.json`)"} {
		if !strings.Contains(md, want) {
			t.Errorf("report.md lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "t-x.com~firefox~") {
		t.Error("report.md lists the cases one by one")
	}
	if err := os.Remove(filepath.Join(dir, "report.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Render(dir); err != nil {
		t.Fatal(err)
	}
	if read("report.json") != js || read("report.md") != md {
		t.Error("rendering a finished report changed it")
	}
}

func TestRenderRefusesAFieldItDoesNotKnow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	if err := os.WriteFile(path, []byte(`{"schema":"bench-report/1","later":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Render(dir); err == nil {
		t.Fatal("rendered a report with an unknown field")
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "later") {
		t.Error("the report was overwritten")
	}
}

// Other sets keep listing every unstable case with every cause.
func TestOtherReportsAreNotCompacted(t *testing.T) {
	r := liveReport(t)
	r.Sets[0].Mutation = nil
	r.finish()
	s := r.Sets[0]
	if len(s.Stability.Unstable[0].Changes) != 7 || s.Results[0].Expect == nil || s.Stability.Detection != nil {
		t.Errorf("a set without mutants was compacted: %+v", s.Stability.Unstable[0])
	}
}
