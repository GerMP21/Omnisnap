package bench

import "fmt"

// Thresholds are the scheduled run's pass marks (expand-planted-suite task
// 4.3). A nil field is not checked: the marks stay unset until the owner
// picks them from measured reports.
type Thresholds struct {
	// MinRecall is the lowest Report-tier recall allowed in any engine pair.
	MinRecall *float64
	// MaxFalseAlarms is the most false alarms per page allowed on the
	// control and expected-difference cases together.
	MaxFalseAlarms *float64
}

// ControlFalseAlarms is the first run's false alarms per page over a set's
// control and expected-difference cases (missing cases left out), and the
// number of those cases.
func ControlFalseAlarms(s SetReport) (rate float64, cases int) {
	count := 0
	for _, c := range s.Results {
		if c.Kind == KindBug || c.Missing || len(c.Runs) == 0 {
			continue
		}
		cases++
		count += c.Runs[0].FalseAlarm
	}
	return perPage(count, cases), cases
}

// Check compares every set of a report with th. It returns one line per
// measured value, and the failures (empty when the report passes).
func Check(r *Report, th Thresholds) (measured, failures []string) {
	for _, s := range r.Sets {
		name := s.Name
		for _, pair := range sortedKeys(s.Metrics.Recall.ByPair) {
			p := s.Metrics.Recall.ByPair[pair].Report
			if p.Rate == nil {
				continue
			}
			measured = append(measured, fmt.Sprintf("%s: Report recall, %s pair: %d/%d = %.3f", name, pair, p.K, p.N, *p.Rate))
			if th.MinRecall != nil && *p.Rate < *th.MinRecall {
				failures = append(failures, fmt.Sprintf("%s: Report recall in the %s pair is %.3f, below %.3f", name, pair, *p.Rate, *th.MinRecall))
			}
		}
		fa, n := ControlFalseAlarms(s)
		if n == 0 {
			continue
		}
		measured = append(measured, fmt.Sprintf("%s: false alarms per page on %d control and expected-difference cases: %.3f", name, n, fa))
		if th.MaxFalseAlarms != nil && fa > *th.MaxFalseAlarms {
			failures = append(failures, fmt.Sprintf("%s: %.3f false alarms per page on controls and expected differences, above %.3f", name, fa, *th.MaxFalseAlarms))
		}
	}
	return measured, failures
}
