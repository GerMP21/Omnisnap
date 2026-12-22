package bench

import (
	"math"
	"sort"
)

// CaseOutcome is everything measured on one case: its score in each run (in
// run order), the Report causes that changed between runs, and the times.
// Missing marks a case with no bundle: it is listed, never scored as missed.
type CaseOutcome struct {
	Case    Case
	Missing bool
	Runs    []CaseScore
	Changes []Change
	// Baseline and Pairs are the first run's, kept only on a labelled set:
	// its precision needs the causes themselves.
	Baseline string
	Pairs    []PairRun
	// CaptureMS and DiffMS are the times per engine, one entry per run.
	CaptureMS map[string][]int64
	DiffMS    map[string][]int64
}

// RecallPair is a recall in the Report tier and in Report or Info.
type RecallPair struct {
	Report       Proportion `json:"report"`
	ReportOrInfo Proportion `json:"reportOrInfo"`
}

// Recall is recall overall and broken down.
type Recall struct {
	RecallPair
	ByPair     map[string]RecallPair `json:"byPair"`
	ByCategory map[string]RecallPair `json:"byCategory"`
	BySource   map[string]RecallPair `json:"bySource"`
	// ByEngine is by the family the bug lives in, BySplit by half of the set.
	ByEngine map[string]RecallPair `json:"byEngine,omitempty"`
	BySplit  map[string]RecallPair `json:"bySplit,omitempty"`
	// ByCategoryEngine is by category and engine family, for mutation sets:
	// each operator's recall in each engine pair, with its count against the
	// quota.
	ByCategoryEngine map[string]map[string]RecallPair `json:"byCategoryEngine,omitempty"`
}

// FalseAlarmCount is a count of false alarms over the cases scored.
type FalseAlarmCount struct {
	Count   int     `json:"count"`
	Cases   int     `json:"cases"`
	PerPage float64 `json:"perPage"`
}

// FalseAlarms are false alarms overall and per engine pair.
type FalseAlarms struct {
	FalseAlarmCount
	ByPair  map[string]FalseAlarmCount `json:"byPair"`
	BySplit map[string]FalseAlarmCount `json:"bySplit,omitempty"`
}

// Precision is the share of labelled Report causes that are bugs; unclear
// and unlabelled causes are counted apart.
type Precision struct {
	Proportion
	Unclear    int `json:"unclear"`
	Unlabelled int `json:"unlabelled"`
}

// CleanReport counts the Report causes on clean real pages, overall and per
// engine pair. They are unlabelled: neither precision nor false alarms.
type CleanReport struct {
	FalseAlarmCount
	ByPair map[string]FalseAlarmCount `json:"byPair"`
}

// Metrics are one run's measurements on a set.
type Metrics struct {
	Recall      Recall      `json:"recall"`
	FalseAlarms FalseAlarms `json:"falseAlarms"`
	// CleanReport is "Report causes per clean page (unlabelled)", on sets
	// with clean real pages.
	CleanReport  *CleanReport `json:"cleanReport,omitempty"`
	BudgetBreaks int          `json:"budgetBreaks"`
	Intent       *Proportion  `json:"intent,omitempty"`
	Precision    *Precision   `json:"precision,omitempty"`
}

// Worst is the worst value of each headline metric over all runs.
type Worst struct {
	RecallRun      int             `json:"recallRun"`
	Recall         Proportion      `json:"recall"`
	FalseAlarmsRun int             `json:"falseAlarmsRun"`
	FalseAlarms    FalseAlarmCount `json:"falseAlarms"`
}

// Stability says how many cases had the same Report causes in every run.
type Stability struct {
	Measured bool          `json:"measured"`
	Stable   *Proportion   `json:"stable,omitempty"`
	Unstable []UnstableOne `json:"unstable,omitempty"`
	// On a mutation set (finish): the share of mutants with the same outcome
	// in every run, as Report and as Report or Info, and every changed cause
	// counted by kinds.
	Detection     *Proportion    `json:"detection,omitempty"`
	DetectionAny  *Proportion    `json:"detectionReportOrInfo,omitempty"`
	ChangesByKind map[string]int `json:"changesByKind,omitempty"`
}

// UnstableOne is a case whose Report causes changed between runs.
type UnstableOne struct {
	Case    string   `json:"case"`
	Changes []Change `json:"changes"`
	// Total is how many changes the case had, when Changes keeps only the
	// first ones.
	Total int `json:"total,omitempty"`
}

// Times are a median and a 95th percentile in milliseconds.
type Times struct {
	N      int   `json:"n"`
	Median int64 `json:"medianMs"`
	P95    int64 `json:"p95Ms"`
}

// Timing is capture and diff-and-triage time per engine and overall.
type Timing struct {
	Capture    map[string]Times `json:"capture"`
	CaptureAll Times            `json:"captureAll"`
	Diff       map[string]Times `json:"diff"`
	DiffAll    Times            `json:"diffAll"`
}

// Aggregate computes one run's metrics over a set's cases (run is 0-based).
// labelled says whether the set carries per-cause labels.
func Aggregate(outcomes []CaseOutcome, run int, labelled bool) Metrics {
	type tally struct{ k, kAny, n int }
	overall := tally{}
	byPair, byCat, bySrc := map[string]*tally{}, map[string]*tally{}, map[string]*tally{}
	byEngine, bySplit := map[string]*tally{}, map[string]*tally{}
	byCatEngine := map[string]map[string]*tally{}
	var clean *CleanReport
	add := func(m map[string]*tally, key string, found, foundAny bool) {
		t := m[key]
		if t == nil {
			t = &tally{}
			m[key] = t
		}
		t.n++
		if found {
			t.k++
		}
		if foundAny {
			t.kAny++
		}
	}
	fa := FalseAlarms{ByPair: map[string]FalseAlarmCount{}, BySplit: map[string]FalseAlarmCount{}}
	var m Metrics
	intentK, intentN := 0, 0
	var lc LabelCounts
	for _, o := range outcomes {
		if o.Missing || run >= len(o.Runs) {
			continue
		}
		s := o.Runs[run]
		if o.Case.Kind == KindClean {
			if clean == nil {
				clean = &CleanReport{ByPair: map[string]FalseAlarmCount{}}
			}
			clean.Cases++
			for _, p := range s.Pairs {
				clean.Count += p.Report
				c := clean.ByPair[p.Engine]
				c.Cases++
				c.Count += p.Report
				clean.ByPair[p.Engine] = c
			}
			continue
		}
		mutant := o.Case.Kind == KindBug && o.Case.Provenance.Source == "mutation"
		if mutant {
			if byCatEngine[o.Case.Category] == nil {
				byCatEngine[o.Case.Category] = map[string]*tally{}
			}
			add(byCatEngine[o.Case.Category], string(o.Case.Engine), s.Found, s.FoundAny)
		} else {
			// A mutant has no false alarms to count: its only pair is the
			// one its bug lives in, and it has no cause budget.
			fa.Cases++
		}
		fa.Count += s.FalseAlarm
		if o.Case.Split != "" {
			c := fa.BySplit[o.Case.Split]
			c.Cases++
			c.Count += s.FalseAlarm
			fa.BySplit[o.Case.Split] = c
		}
		for _, p := range s.Pairs {
			if !mutant {
				c := fa.ByPair[p.Engine]
				c.Cases++
				c.Count += p.FalseAlarms
				fa.ByPair[p.Engine] = c
			}
			if p.BudgetBreak {
				m.BudgetBreaks++
			}
			if p.Labelled != nil {
				lc.Bug += p.Labelled.Bug
				lc.NotBug += p.Labelled.NotBug
				lc.Unclear += p.Labelled.Unclear
				lc.Unlabelled += p.Labelled.Unlabelled
			}
		}
		if o.Case.Kind != KindBug {
			continue
		}
		overall.n++
		if s.Found {
			overall.k++
		}
		if s.FoundAny {
			overall.kAny++
		}
		add(byCat, o.Case.Category, s.Found, s.FoundAny)
		add(bySrc, o.Case.Provenance.Source, s.Found, s.FoundAny)
		add(byEngine, string(o.Case.Engine), s.Found, s.FoundAny)
		if o.Case.Split != "" {
			add(bySplit, o.Case.Split, s.Found, s.FoundAny)
		}
		for _, p := range s.Pairs {
			if p.Relevant {
				add(byPair, p.Engine, p.HitReport, p.HitAny)
			}
		}
		if o.Case.Intent {
			intentN++
			if s.IntentHit {
				intentK++
			}
		}
	}
	pair := func(t *tally) RecallPair {
		return RecallPair{Report: NewProportion(t.k, t.n), ReportOrInfo: NewProportion(t.kAny, t.n)}
	}
	breakdown := func(src map[string]*tally) map[string]RecallPair {
		out := map[string]RecallPair{}
		for k, t := range src {
			out[k] = pair(t)
		}
		return out
	}
	m.Recall = Recall{RecallPair: pair(&overall), ByPair: breakdown(byPair), ByCategory: breakdown(byCat),
		BySource: breakdown(bySrc), ByEngine: breakdown(byEngine), BySplit: breakdown(bySplit)}
	if len(byCatEngine) > 0 {
		m.Recall.ByCategoryEngine = map[string]map[string]RecallPair{}
		for cat, t := range byCatEngine {
			m.Recall.ByCategoryEngine[cat] = breakdown(t)
		}
	}
	if clean != nil {
		clean.PerPage = perPage(clean.Count, clean.Cases)
		for k, c := range clean.ByPair {
			c.PerPage = perPage(c.Count, c.Cases)
			clean.ByPair[k] = c
		}
		m.CleanReport = clean
	}
	if len(m.Recall.BySplit) == 0 {
		m.Recall.BySplit = nil
	}
	fa.PerPage = perPage(fa.Count, fa.Cases)
	for _, by := range []map[string]FalseAlarmCount{fa.ByPair, fa.BySplit} {
		for k, c := range by {
			c.PerPage = perPage(c.Count, c.Cases)
			by[k] = c
		}
	}
	if len(fa.BySplit) == 0 {
		fa.BySplit = nil
	}
	m.FalseAlarms = fa
	if intentN > 0 {
		p := NewProportion(intentK, intentN)
		m.Intent = &p
	}
	if labelled {
		m.Precision = &Precision{Proportion: NewProportion(lc.Bug, lc.Bug+lc.NotBug), Unclear: lc.Unclear, Unlabelled: lc.Unlabelled}
	}
	return m
}

func perPage(count, cases int) float64 {
	if cases == 0 {
		return 0
	}
	return round4(float64(count) / float64(cases))
}

// WorstOf picks the lowest Report-tier recall and the most false alarms over
// the runs (1-based run numbers; the first run wins ties).
func WorstOf(runs []Metrics) *Worst {
	if len(runs) < 2 {
		return nil
	}
	w := &Worst{RecallRun: 1, Recall: runs[0].Recall.Report, FalseAlarmsRun: 1, FalseAlarms: runs[0].FalseAlarms.FalseAlarmCount}
	for i, m := range runs[1:] {
		if less(m.Recall.Report, w.Recall) {
			w.RecallRun, w.Recall = i+2, m.Recall.Report
		}
		if m.FalseAlarms.Count > w.FalseAlarms.Count {
			w.FalseAlarmsRun, w.FalseAlarms = i+2, m.FalseAlarms.FalseAlarmCount
		}
	}
	return w
}

// less compares two proportions by rate; an empty one is never worse.
func less(a, b Proportion) bool {
	if a.N == 0 || b.N == 0 {
		return false
	}
	return a.K*b.N < b.K*a.N
}

// StabilityOf summarises the runs' changes; with one run it is not measured.
func StabilityOf(outcomes []CaseOutcome, runs int) Stability {
	if runs < 2 {
		return Stability{}
	}
	st := Stability{Measured: true}
	stable, n := 0, 0
	for _, o := range outcomes {
		if o.Missing || len(o.Runs) < 2 {
			continue
		}
		n++
		if len(o.Changes) == 0 {
			stable++
			continue
		}
		st.Unstable = append(st.Unstable, UnstableOne{Case: o.Case.ID, Changes: o.Changes})
	}
	p := NewProportion(stable, n)
	st.Stable = &p
	return st
}

// TimingOf collects the times of every scored case.
func TimingOf(outcomes []CaseOutcome) Timing {
	capture, diff := map[string][]int64{}, map[string][]int64{}
	var allCapture, allDiff []int64
	for _, o := range outcomes {
		if o.Missing {
			continue
		}
		for e, ms := range o.CaptureMS {
			capture[e] = append(capture[e], ms...)
			allCapture = append(allCapture, ms...)
		}
		for e, ms := range o.DiffMS {
			diff[e] = append(diff[e], ms...)
			allDiff = append(allDiff, ms...)
		}
	}
	t := Timing{Capture: map[string]Times{}, Diff: map[string]Times{}, CaptureAll: times(allCapture), DiffAll: times(allDiff)}
	for e, ms := range capture {
		t.Capture[e] = times(ms)
	}
	for e, ms := range diff {
		t.Diff[e] = times(ms)
	}
	return t
}

// times is the nearest-rank median and 95th percentile.
func times(ms []int64) Times {
	if len(ms) == 0 {
		return Times{}
	}
	s := append([]int64(nil), ms...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	rank := func(q float64) int64 { return s[int(math.Ceil(q*float64(len(s))))-1] }
	return Times{N: len(s), Median: rank(0.5), P95: rank(0.95)}
}
