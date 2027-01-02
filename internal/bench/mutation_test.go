package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// mutationFixture is one run of `omnisnap-lab session` on two sites: a.com
// finished, with real clean captures (a golden planted page), an effective
// Firefox mutant with real captures and an ineffective WebKit mutant; b.com
// was left out. The mutant's labels.json lists a cause id no build produces,
// as an older build's triage would have, so a test can tell the scored
// causes from the stored ones.
func mutationFixture(t *testing.T) (run string, in MutationInputs) {
	t.Helper()
	root := t.TempDir()
	in = MutationInputs{
		Sites:    filepath.Join(root, "sites.json"),
		Training: filepath.Join(root, "training-sites.txt"),
		MutateJS: filepath.Join(root, "mutate.js"),
	}
	writeJSON(t, in.Sites, groundtruth.SiteList{
		Generated: "2026-12-16T12:54:27Z", Rejected: map[string]int{"training": 2},
		Sites: []groundtruth.Site{{Slug: "t-a.com", URL: "https://a.com/", Rank: 1}, {Slug: "t-b.com", URL: "https://b.com/", Rank: 2}},
	})
	for _, f := range []string{in.Training, in.MutateJS} {
		if err := os.WriteFile(f, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run = filepath.Join(root, "run-1")
	writeJSON(t, filepath.Join(run, "t-a.com", groundtruth.SessionFile), groundtruth.SessionRecord{URL: "https://a.com/", Status: groundtruth.SessionDone, Date: "2026-12-16"})
	writeJSON(t, filepath.Join(run, "t-b.com", groundtruth.SessionFile), groundtruth.SessionRecord{URL: "https://b.com/", Status: groundtruth.SessionExcluded, Reason: "engines disagree", Date: "2026-12-17"})

	writeCleanPage(t, filepath.Join(run, "t-a.com"))
	eff, _, label, _ := writeRealMutant(t, filepath.Join(run, "t-a.com"), "t-a.com")
	writeJSON(t, filepath.Join(eff, "labels.json"), labelFile(label, []string{"cause-of-an-older-build"}))
	inef := filepath.Join(run, "t-a.com", "t-a.com~webkitgtk~0")
	writeJSON(t, filepath.Join(inef, "labels.json"), map[string]any{
		"op": "gap", "effective": false, "positives": []string{}, "positiveUids": []int{}, "causes": []string{},
	})
	// A failed injection leaves no labels: not a mutant at all.
	if err := os.MkdirAll(filepath.Join(run, "t-a.com", "t-a.com~webkitgtk~1"), 0o755); err != nil {
		t.Fatal(err)
	}
	return run, in
}

func TestMutationSetFromARun(t *testing.T) {
	run, in := mutationFixture(t)
	s, err := MutationSet(run, in)
	if err != nil {
		t.Fatal(err)
	}
	var bugs, clean []Case
	for _, c := range s.Cases {
		switch c.Kind {
		case KindBug:
			bugs = append(bugs, c)
		case KindClean:
			clean = append(clean, c)
		default:
			t.Errorf("case %s: kind %s", c.ID, c.Kind)
		}
	}
	if len(bugs) != 1 || bugs[0].ID != "t-a.com~firefox~0" || bugs[0].Page != "t-a.com/t-a.com~firefox~0" ||
		bugs[0].Category != "padding" || bugs[0].Engine != schema.FamilyGecko || len(bugs[0].Expect) == 0 {
		t.Errorf("bug cases: %+v", bugs)
	}
	if len(clean) != 1 || clean[0].ID != "t-a.com" {
		t.Errorf("clean cases: %+v", clean)
	}
	mi := s.Mutation
	if mi.Ineffective["gap"]["webkitgtk"] != 1 || len(mi.Ineffective) != 1 {
		t.Errorf("ineffective: %v", mi.Ineffective)
	}
	if mi.Excluded["t-b.com"] != "engines disagree" {
		t.Errorf("excluded: %v", mi.Excluded)
	}
	if mi.FirstSession != "2026-12-16" || mi.LastSession != "2026-12-17" || mi.SitesRejected["training"] != 2 || len(mi.MutateJSSHA256) != 64 {
		t.Errorf("provenance: %+v", mi)
	}
	// The manifest round-trips through the strict loader.
	b, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b); err != nil {
		t.Fatalf("the written manifest does not load: %v", err)
	}
}

func TestMutantScoredByItsLabel(t *testing.T) {
	run, in := mutationFixture(t)
	s, err := MutationSet(run, in)
	if err != nil {
		t.Fatal(err)
	}
	// Only the mutant: the clean page needs real captures.
	var bugs []Case
	for _, c := range s.Cases {
		if c.Kind == KindBug {
			bugs = append(bugs, c)
		}
	}
	s.Cases = bugs
	outcomes, _, err := ScoreBundles(s, []string{run})
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || outcomes[0].Missing {
		t.Fatalf("outcomes: %+v", outcomes)
	}
	sc := outcomes[0].Runs[0]
	// The case is scored from this build's causes, not the stored ones.
	cr, _, err := scoreMutant(filepath.Join(run, "t-a.com", "t-a.com~firefox~0"), map[string]Engine{}, map[string]*MutantScorer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(cr.Positives) == 0 || cr.Positives["cause-of-an-older-build"] {
		t.Fatalf("positives: %v", cr.Positives)
	}
	report := false
	for _, c := range cr.Pairs[0].Causes {
		if cr.Positives[c.ID] && c.Tier == schema.TierReport {
			report = true
		}
	}
	if sc.Found != report || !sc.FoundAny {
		t.Errorf("found %v, foundAny %v; want %v, true", sc.Found, sc.FoundAny, report)
	}
	if sc.FalseAlarm != 0 {
		t.Errorf("a mutant counted %d false alarms", sc.FalseAlarm)
	}
	m := Aggregate(outcomes, 0, false)
	if m.Recall.Report.N != 1 || (m.Recall.Report.K == 1) != report || m.Recall.ReportOrInfo.K != 1 {
		t.Errorf("recall: %+v", m.Recall.RecallPair)
	}
	if r := m.Recall.ByCategoryEngine["padding"]["gecko"]; r.Report.N != 1 {
		t.Errorf("by operator and engine: %+v", m.Recall.ByCategoryEngine)
	}
	if m.FalseAlarms.Cases != 0 {
		t.Errorf("mutants counted as false-alarm cases: %+v", m.FalseAlarms)
	}
	// The ineffective mutant is not a case, so recall never includes it.
	if _, ok := m.Recall.ByCategory["gap"]; ok {
		t.Error("the ineffective mutant's operator is in recall")
	}
}

func TestCleanPagesAreCountedNotJudged(t *testing.T) {
	c := Case{ID: "t-a.com", Page: "t-a.com", Kind: KindClean, Provenance: Provenance{Source: "mutation", Origin: OriginExternal, Licence: "x"}}
	run := CaseRun{Baseline: "chrome", BaselineFamily: schema.FamilyBlink, Pairs: []PairRun{{Engine: "firefox", Family: schema.FamilyGecko,
		Causes: []pipeline.FindingsCause{{Cause: schema.Cause{ID: "x", Tier: schema.TierReport}}, {Cause: schema.Cause{ID: "y", Tier: schema.TierReport}}}}}}
	sc := ScoreCase(c, run, nil)
	if sc.FalseAlarm != 0 {
		t.Errorf("a clean page's Report causes were judged false alarms: %d", sc.FalseAlarm)
	}
	m := Aggregate([]CaseOutcome{{Case: c, Runs: []CaseScore{sc}}}, 0, false)
	if m.CleanReport == nil || m.CleanReport.Count != 2 || m.CleanReport.Cases != 1 || m.CleanReport.ByPair["firefox"].Count != 2 {
		t.Fatalf("clean report: %+v", m.CleanReport)
	}
	if m.FalseAlarms.Cases != 0 || m.Precision != nil {
		t.Errorf("a clean page fed false alarms or precision: %+v %+v", m.FalseAlarms, m.Precision)
	}
	rep := &Report{Sets: []SetReport{{Name: "mutation", Metrics: m, Results: []CaseResult{}}}}
	md := string(rep.Markdown())
	if !strings.Contains(md, "| Report causes per clean page (unlabelled) | 2 over 1 pages, 2.00 per page |") {
		t.Errorf("report.md lacks the clean-page row:\n%s", md)
	}
	if !strings.Contains(md, "| False alarms | not measured: no control pages |") || strings.Contains(md, "| Precision | 0") {
		t.Errorf("report.md presents the clean count as false alarms or precision:\n%s", md)
	}
}

func TestMutationReportMatchesTheSchema(t *testing.T) {
	run, in := mutationFixture(t)
	built, err := MutationSet(run, in)
	if err != nil {
		t.Fatal(err)
	}
	// Through the loader, as `bench score` reads it: that fills the hash.
	raw, err := Marshal(built)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	var bugs []Case
	for _, c := range s.Cases {
		if c.Kind == KindBug {
			bugs = append(bugs, c)
		}
	}
	s.Cases = bugs
	outcomes, engines, err := ScoreBundles(s, []string{run})
	if err != nil {
		t.Fatal(err)
	}
	sr := SetResult(s, outcomes, 1)
	sr.Mutation, sr.RunDates = s.Mutation, []string{"2026-12-16 to 2026-12-17"}
	// A clean page's count, as Aggregate writes it on a real run.
	sr.Metrics.CleanReport = &CleanReport{FalseAlarmCount: FalseAlarmCount{Count: 2, Cases: 1, PerPage: 2}, ByPair: map[string]FalseAlarmCount{"firefox": {Count: 2, Cases: 1, PerPage: 2}}}
	r := NewReport("omnisnap-lab bench score", Build{Version: "v0.0.0", Commit: "abc"}, Machine{OS: "linux", Arch: "amd64", CPU: "x", CPUs: 1, MemoryMB: 1}, engines, 1, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC))
	r.Sets = []SetReport{sr}
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReport(t, b); err != nil {
		t.Fatalf("a mutation report does not match bench/report.schema.json: %v", err)
	}
	md := string(r.Markdown())
	found := 0
	if outcomes[0].Runs[0].Found {
		found = 1
	}
	for _, want := range []string{"### Recall by operator and engine", fmt.Sprintf("| padding | %d/1", found), "under quota (1)", "| align-self | none, under quota (0)", "| gap | webkitgtk | 1 |", "`mutate.js` SHA-256", "Run 1 sessions: 2026-12-16 to 2026-12-17", "- `t-b.com`: engines disagree"} {
		if !strings.Contains(md, want) {
			t.Errorf("report.md lacks %q:\n%s", want, md)
		}
	}
}
