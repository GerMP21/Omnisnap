package bench

import (
	"strings"
	"testing"
)

func TestCheckThresholds(t *testing.T) {
	rate := func(v float64) *float64 { return &v }
	r := &Report{Sets: []SetReport{{
		Name: "planted-engines",
		Metrics: Metrics{Recall: Recall{ByPair: map[string]RecallPair{
			"firefox":   {Report: NewProportion(9, 10)},
			"webkitgtk": {Report: NewProportion(6, 10)},
		}}},
		Results: []CaseResult{
			{Kind: KindBug, Runs: []CaseScore{{FalseAlarm: 5}}},
			{Kind: KindControl, Runs: []CaseScore{{FalseAlarm: 1}}},
			{Kind: KindExpectedDifference, Runs: []CaseScore{{FalseAlarm: 0}}},
			{Kind: KindControl, Missing: true},
		},
	}}}
	measured, failures := Check(r, Thresholds{})
	if len(failures) != 0 || len(measured) != 3 {
		t.Fatalf("no thresholds: measured %q, failures %q", measured, failures)
	}
	if !strings.Contains(measured[2], "2 control and expected-difference cases: 0.500") {
		t.Errorf("false alarms line %q; bug cases and missing cases must be left out", measured[2])
	}
	_, failures = Check(r, Thresholds{MinRecall: rate(0.7), MaxFalseAlarms: rate(0.4)})
	if len(failures) != 2 || !strings.Contains(failures[0], "webkitgtk") || !strings.Contains(failures[1], "0.500") {
		t.Errorf("failures %q; want the webkitgtk pair and the false alarms", failures)
	}
	if _, failures = Check(r, Thresholds{MinRecall: rate(0.6), MaxFalseAlarms: rate(0.5)}); len(failures) != 0 {
		t.Errorf("at the thresholds: %q; a value equal to its mark passes", failures)
	}
}
