package bench

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// A three-case fixture: a Firefox bug found in Report, a WebKit bug found
// only in Info, and a control with one Report cause in the WebKit pair.
func fixtureOutcomes() []CaseOutcome {
	ff := bugCase(schema.FamilyGecko, 2)
	ff.ID, ff.Category, ff.Intent = "ff-bug", "sizing", true
	wk := bugCase(schema.FamilyWebKit, 2)
	wk.ID, wk.Category = "wk-bug", "grid"
	ctl := Case{ID: "ctl", Page: "ctl.html", Kind: KindControl, Provenance: Provenance{Source: "planted", Origin: OriginProject}}
	return []CaseOutcome{
		{Case: ff, Runs: []CaseScore{{Found: true, FoundAny: true, IntentHit: true, Pairs: []PairScore{
			{Engine: "firefox", Relevant: true, HitReport: true, HitAny: true},
			{Engine: "webkit"},
		}}}, CaptureMS: map[string][]int64{"chrome": {100}, "firefox": {300}}, DiffMS: map[string][]int64{"firefox": {10}}},
		{Case: wk, Runs: []CaseScore{{Found: false, FoundAny: true, Pairs: []PairScore{
			{Engine: "firefox"},
			{Engine: "webkit", Relevant: true, HitAny: true},
		}}}, CaptureMS: map[string][]int64{"chrome": {200}, "firefox": {500}}, DiffMS: map[string][]int64{"firefox": {30}}},
		{Case: ctl, Runs: []CaseScore{{FalseAlarm: 1, Pairs: []PairScore{
			{Engine: "firefox"},
			{Engine: "webkit", Report: 1, FalseAlarms: 1},
		}}}, CaptureMS: map[string][]int64{"chrome": {400}}, DiffMS: map[string][]int64{"firefox": {20}}},
		{Case: Case{ID: "gone", Kind: KindBug, Category: "flex", Provenance: Provenance{Source: "planted", Origin: OriginProject}}, Missing: true},
	}
}

func TestAggregateBreakdowns(t *testing.T) {
	m := Aggregate(fixtureOutcomes(), 0, false)
	check := func(name string, p Proportion, k, n int) {
		t.Helper()
		if p.K != k || p.N != n {
			t.Errorf("%s: %d/%d; want %d/%d", name, p.K, p.N, k, n)
		}
	}
	check("recall", m.Recall.Report, 1, 2)
	check("recall report or info", m.Recall.ReportOrInfo, 2, 2)
	check("firefox pair", m.Recall.ByPair["firefox"].Report, 1, 1)
	check("webkit pair", m.Recall.ByPair["webkit"].Report, 0, 1)
	check("webkit pair, report or info", m.Recall.ByPair["webkit"].ReportOrInfo, 1, 1)
	check("sizing", m.Recall.ByCategory["sizing"].Report, 1, 1)
	check("grid", m.Recall.ByCategory["grid"].Report, 0, 1)
	check("planted source", m.Recall.BySource["planted"].Report, 1, 2)
	if _, ok := m.Recall.ByCategory["flex"]; ok {
		t.Error("the missing case's category was scored")
	}
	if m.Intent == nil {
		t.Fatal("no intent figure")
	}
	check("intent", *m.Intent, 1, 1)
	if m.FalseAlarms.Count != 1 || m.FalseAlarms.Cases != 3 || m.FalseAlarms.PerPage != 0.3333 {
		t.Errorf("false alarms %+v; want 1 over 3 cases", m.FalseAlarms.FalseAlarmCount)
	}
	if wk := m.FalseAlarms.ByPair["webkit"]; wk.Count != 1 || wk.Cases != 3 {
		t.Errorf("webkit false alarms %+v", wk)
	}
	if m.Precision != nil {
		t.Error("a set without labels has a precision")
	}
	if lo, hi := *m.Recall.Report.Low, *m.Recall.Report.High; lo != 0.0945 || hi != 0.9055 {
		t.Errorf("1/2 interval [%v, %v]; want [0.0945, 0.9055]", lo, hi)
	}
}

func TestAggregatePrecisionWithLabels(t *testing.T) {
	out := []CaseOutcome{{Case: Case{ID: "r", Kind: KindControl}, Runs: []CaseScore{{Pairs: []PairScore{
		{Engine: "firefox", Labelled: &LabelCounts{Bug: 90, NotBug: 8, Unclear: 2}},
	}}}}}
	m := Aggregate(out, 0, true)
	if m.Precision == nil || m.Precision.K != 90 || m.Precision.N != 98 || m.Precision.Unclear != 2 {
		t.Fatalf("precision %+v; want 90/98 with 2 unclear", m.Precision)
	}
}

func TestWorstOfAndStability(t *testing.T) {
	o := fixtureOutcomes()
	// Run 2: the control is quiet and the Firefox bug is missed.
	second := []CaseScore{
		{Pairs: []PairScore{{Engine: "firefox", Relevant: true}}},
		{FoundAny: true, Pairs: []PairScore{{Engine: "webkit", Relevant: true, HitAny: true}}},
		{Pairs: []PairScore{{Engine: "webkit"}}},
	}
	for i := range second {
		o[i].Runs = append(o[i].Runs, second[i])
	}
	o[0].Changes = []Change{{Run: 2, Engine: "firefox", Cause: "size@#target (side B)", Change: "disappeared"}}
	o[2].Changes = []Change{{Run: 2, Engine: "webkit", Cause: "size@p (side B)", Change: "disappeared"}}
	w := WorstOf([]Metrics{Aggregate(o, 0, false), Aggregate(o, 1, false)})
	if w.RecallRun != 2 || w.Recall.K != 0 || w.FalseAlarmsRun != 1 || w.FalseAlarms.Count != 1 {
		t.Fatalf("worst %+v; want recall 0/2 in run 2 and 1 false alarm in run 1", w)
	}
	st := StabilityOf(o, 2)
	if !st.Measured || st.Stable.K != 1 || st.Stable.N != 3 || len(st.Unstable) != 2 {
		t.Fatalf("stability %+v", st)
	}
	if one := StabilityOf(o, 1); one.Measured || one.Stable != nil {
		t.Fatalf("one run: %+v; want not measured", one)
	}
}

func TestTiming(t *testing.T) {
	tm := TimingOf(fixtureOutcomes())
	if c := tm.Capture["chrome"]; c.N != 3 || c.Median != 200 || c.P95 != 400 {
		t.Errorf("chrome capture %+v", c)
	}
	if tm.CaptureAll.N != 5 || tm.DiffAll.Median != 20 {
		t.Errorf("all %+v / %+v", tm.CaptureAll, tm.DiffAll)
	}
}

func TestAggregateBySplitAndEngine(t *testing.T) {
	o := fixtureOutcomes()
	o[0].Case.Split, o[1].Case.Split, o[2].Case.Split = SplitDevelopment, SplitHeldOut, SplitHeldOut
	m := Aggregate(o, 0, false)
	if d := m.Recall.BySplit[SplitDevelopment].Report; d.K != 1 || d.N != 1 {
		t.Errorf("development recall %d/%d; want 1/1", d.K, d.N)
	}
	if h := m.Recall.BySplit[SplitHeldOut].Report; h.K != 0 || h.N != 1 {
		t.Errorf("held-out recall %d/%d; want 0/1", h.K, h.N)
	}
	if h := m.FalseAlarms.BySplit[SplitHeldOut]; h.Count != 1 || h.Cases != 2 || h.PerPage != 0.5 {
		t.Errorf("held-out false alarms %+v; want 1 over 2 cases", h)
	}
	if g := m.Recall.ByEngine["gecko"].Report; g.K != 1 || g.N != 1 {
		t.Errorf("gecko recall %d/%d", g.K, g.N)
	}
	if w := m.Recall.ByEngine["webkit"].Report; w.K != 0 || w.N != 1 {
		t.Errorf("webkit recall %d/%d", w.K, w.N)
	}
	if none := Aggregate(fixtureOutcomes(), 0, false); none.Recall.BySplit != nil || none.FalseAlarms.BySplit != nil {
		t.Error("a set without halves reports halves")
	}
}
