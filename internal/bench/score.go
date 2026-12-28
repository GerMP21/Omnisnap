package bench

import (
	"strings"

	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// PairRun is one engine pair's outcome for a case in one run: what the
// pipeline produced, and how long the capture and the comparison took.
type PairRun struct {
	Engine string        `json:"engine"`
	Family schema.Family `json:"family"`
	Causes []pipeline.FindingsCause
	// Runs are the captures that were compared.
	Runs   LabelRuns
	Intent []schema.IntentViolation
	// DiffMS is the pipeline's own time for the comparison and the triage.
	DiffMS int64
}

// CaseRun is one case's outcome in one run.
type CaseRun struct {
	Baseline       string
	BaselineFamily schema.Family
	Pairs          []PairRun
	// CaptureMS is each engine's capture time (the compared run's own ms).
	CaptureMS map[string]int64
	// Positives, on a mutant, are the cause ids its label marks positive: a
	// cause hits when it is one of them, not when its selector matches.
	Positives map[string]bool
}

// PairScore is how one engine pair scored on a case in one run.
type PairScore struct {
	Engine string        `json:"engine"`
	Family schema.Family `json:"family"`
	Report int           `json:"report"`
	Info   int           `json:"info"`
	// Relevant marks a pair that includes the bug's engine: recall is
	// counted there, and every Report cause elsewhere is a false alarm.
	Relevant    bool `json:"relevant,omitempty"`
	HitReport   bool `json:"hitReport,omitempty"`
	HitAny      bool `json:"hitAny,omitempty"`
	FalseAlarms int  `json:"falseAlarms"`
	// BudgetBreak is the gate's rule: more causes, of any tier, than the
	// case's budget, on a pair where the bug lives.
	BudgetBreak bool `json:"budgetBreak,omitempty"`
	IntentHit   bool `json:"intentHit,omitempty"`
	// Label counts of the pair's Report causes, on labelled sets.
	Labelled *LabelCounts `json:"labelled,omitempty"`
}

// LabelCounts are a pair's Report causes by label.
type LabelCounts struct {
	Bug        int `json:"bug"`
	NotBug     int `json:"notBug"`
	Unclear    int `json:"unclear"`
	Unlabelled int `json:"unlabelled"`
}

// CaseScore is a case's outcome in one run.
type CaseScore struct {
	Found      bool        `json:"found,omitempty"`
	FoundAny   bool        `json:"foundAny,omitempty"`
	IntentHit  bool        `json:"intentHit,omitempty"`
	Pairs      []PairScore `json:"pairs"`
	FalseAlarm int         `json:"falseAlarms"`
}

// ScoreCase scores one run of a case (capability benchmark-harness:
// recall, false alarms and budgets have fixed definitions). labels gives the
// labels of an engine's Report causes by cause id, or nil.
func ScoreCase(c Case, run CaseRun, labels func(engine string) map[string]string) CaseScore {
	out := CaseScore{Pairs: []PairScore{}} // no pair compared is an empty list, not null
	relevantPairs, hitPairs, hitAnyPairs := 0, 0, 0
	for _, p := range run.Pairs {
		ps := PairScore{Engine: p.Engine, Family: p.Family}
		for _, cause := range p.Causes {
			if cause.Tier == schema.TierReport {
				ps.Report++
			} else {
				ps.Info++
			}
		}
		if c.Kind == KindBug && (p.Family == c.Engine || c.Engine == run.BaselineFamily) {
			ps.Relevant = true
			for _, cause := range p.Causes {
				if run.Positives != nil {
					if !run.Positives[cause.ID] {
						continue
					}
				} else if !hits(cause.Cause, c.Expect) {
					continue
				}
				ps.HitAny = true
				if cause.Tier == schema.TierReport {
					ps.HitReport = true
				}
			}
			if c.Budget != nil {
				ps.BudgetBreak = len(p.Causes) > *c.Budget
				ps.FalseAlarms = max(0, ps.Report-*c.Budget)
			}
			if c.Intent {
				for _, v := range p.Intent {
					if hitsSelector(v.Selector, c.Expect) {
						ps.IntentHit = true
					}
				}
			}
		} else if c.Kind != KindClean {
			// A control, an expected difference, or a pair the bug does not
			// live in: nothing may be a Report cause. A clean real page's
			// causes are counted, unlabelled, and never judged.
			ps.FalseAlarms = ps.Report
		}
		if labels != nil {
			if l := labels(p.Engine); l != nil {
				ps.Labelled = countLabels(p.Causes, l)
				// On a labelled pair the labels decide what is a false alarm.
				ps.FalseAlarms = ps.Labelled.NotBug
			}
		}
		if ps.Relevant {
			relevantPairs++
			if ps.HitReport {
				hitPairs++
			}
			if ps.HitAny {
				hitAnyPairs++
			}
		}
		out.IntentHit = out.IntentHit || ps.IntentHit
		out.FalseAlarm += ps.FalseAlarms
		out.Pairs = append(out.Pairs, ps)
	}
	if relevantPairs > 0 {
		if c.Engine == run.BaselineFamily {
			// A bug in the baseline's engine shows against every compared
			// engine: found only when every pair finds it (design decision 5).
			out.Found, out.FoundAny = hitPairs == relevantPairs, hitAnyPairs == relevantPairs
		} else {
			out.Found, out.FoundAny = hitPairs > 0, hitAnyPairs > 0
		}
	}
	return out
}

func countLabels(causes []pipeline.FindingsCause, labels map[string]string) *LabelCounts {
	lc := &LabelCounts{}
	for _, cause := range causes {
		if cause.Tier != schema.TierReport {
			continue
		}
		switch l, ok := labels[cause.ID]; {
		case !ok:
			lc.Unlabelled++
		case l == LabelBug:
			lc.Bug++
		case l == LabelUnclear:
			lc.Unclear++
		default:
			lc.NotBug++
		}
	}
	return lc
}

// hits reports a cause at an expected element: its selector or one of its
// instances contains one of them, the planted gate's rule.
func hits(c schema.Cause, expect []string) bool {
	if hitsSelector(c.Selector, expect) {
		return true
	}
	for _, inst := range c.Instances {
		if hitsSelector(inst, expect) {
			return true
		}
	}
	return false
}

func hitsSelector(sel string, expect []string) bool {
	for _, e := range expect {
		if strings.Contains(sel, e) {
			return true
		}
	}
	return false
}
