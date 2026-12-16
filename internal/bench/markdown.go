package bench

import (
	"fmt"
	"sort"
	"strings"
)

// Markdown renders a report for people: report.md, next to report.json.
func (r *Report) Markdown() []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# Omnisnap benchmark report\n\n")
	if r.Omnisnap.Dirty {
		w("> **Modified tree.** These numbers come from a build with uncommitted changes to commit `%s`; no commit holds the code that produced them.\n\n", short(r.Omnisnap.Commit))
	}
	w("- Omnisnap: %s, commit `%s`\n", r.Omnisnap.Version, r.Omnisnap.Commit)
	w("- Date: %s\n", r.Date)
	w("- Command: `%s`\n", r.Command)
	ci := "no"
	if r.Machine.CI {
		ci = "yes"
	}
	w("- Machine: %s/%s, %s, %d logical CPUs, %d MB, CI: %s\n", r.Machine.OS, r.Machine.Arch, r.Machine.CPU, r.Machine.CPUs, r.Machine.MemoryMB, ci)
	var engines []string
	for _, e := range r.Engines {
		v := e.Version
		if v == "" {
			v = "version not recorded"
		}
		engines = append(engines, fmt.Sprintf("%s (%s, %s)", e.ID, e.Family, v))
	}
	w("- Engines: %s\n", strings.Join(engines, ", "))
	w("- Runs per case: %d\n", r.Runs)
	for _, s := range r.Sets {
		setMarkdown(&b, s)
	}
	return []byte(b.String())
}

func setMarkdown(b *strings.Builder, s SetReport) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	m := s.Metrics
	w("\n## Set `%s` (version %s)\n\n", s.Name, s.Version)
	w("Manifest SHA-256 `%s`. %d cases, %d missing", s.Manifest, s.Cases, len(s.Missing))
	if len(s.Missing) > 0 {
		w(" (%s)", strings.Join(s.Missing, ", "))
	}
	w(".\n\n")
	w("| Metric | First run | Worst run |\n|---|---|---|\n")
	worstRecall, worstFA := "-", "-"
	if s.Worst != nil {
		worstRecall = fmt.Sprintf("%s (run %d)", prop(s.Worst.Recall), s.Worst.RecallRun)
		worstFA = fmt.Sprintf("%d over %d cases, %.2f per page (run %d)", s.Worst.FalseAlarms.Count, s.Worst.FalseAlarms.Cases, s.Worst.FalseAlarms.PerPage, s.Worst.FalseAlarmsRun)
	}
	w("| Recall, Report tier | %s | %s |\n", prop(m.Recall.Report), worstRecall)
	w("| Recall, Report or Info | %s | |\n", prop(m.Recall.ReportOrInfo))
	w("| False alarms | %d over %d cases, %.2f per page | %s |\n", m.FalseAlarms.Count, m.FalseAlarms.Cases, m.FalseAlarms.PerPage, worstFA)
	w("| Budget breaks | %d | |\n", m.BudgetBreaks)
	if m.Intent != nil {
		w("| Intent violations found | %s | |\n", prop(*m.Intent))
	}
	if m.Precision != nil {
		w("| Precision | %s, %d unclear, %d unlabelled | |\n", prop(m.Precision.Proportion), m.Precision.Unclear, m.Precision.Unlabelled)
	} else {
		w("| Precision | not measured: no labels | |\n")
	}
	if s.Stability.Measured && s.Stability.Stable != nil {
		w("| Stable cases | %s | |\n", prop(*s.Stability.Stable))
	} else {
		w("| Stable cases | not measured: one run | |\n")
	}
	breakdown(b, "Recall by engine pair", m.Recall.ByPair)
	breakdown(b, "Recall by category", m.Recall.ByCategory)
	breakdown(b, "Recall by source", m.Recall.BySource)
	breakdown(b, "Recall by the engine the bug lives in", m.Recall.ByEngine)
	breakdown(b, "Recall by half", m.Recall.BySplit)
	falseAlarms(b, "False alarms by engine pair", "Pair", m.FalseAlarms.ByPair)
	if len(m.FalseAlarms.BySplit) > 0 {
		falseAlarms(b, "False alarms by half", "Half", m.FalseAlarms.BySplit)
	}
	if len(s.Stability.Unstable) > 0 {
		w("\n### Unstable cases\n\n")
		for _, u := range s.Stability.Unstable {
			for _, c := range u.Changes {
				w("- `%s`, %s, run %d: %s %s\n", u.Case, c.Engine, c.Run, c.Cause, c.Change)
			}
		}
	}
	w("\n### Time per page\n\nThe diff-and-triage time includes reading the bundle from disk.\n\n| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |\n|---|---|---|---|---|\n")
	engines := map[string]bool{}
	for e := range s.Timing.Capture {
		engines[e] = true
	}
	for e := range s.Timing.Diff {
		engines[e] = true
	}
	for _, e := range sortedKeys(engines) {
		c, d := s.Timing.Capture[e], s.Timing.Diff[e]
		w("| %s | %s | %s | %s | %s |\n", e, ms(c.N, c.Median), ms(c.N, c.P95), ms(d.N, d.Median), ms(d.N, d.P95))
	}
	w("| all | %s | %s | %s | %s |\n", ms(s.Timing.CaptureAll.N, s.Timing.CaptureAll.Median), ms(s.Timing.CaptureAll.N, s.Timing.CaptureAll.P95),
		ms(s.Timing.DiffAll.N, s.Timing.DiffAll.Median), ms(s.Timing.DiffAll.N, s.Timing.DiffAll.P95))
	var missed []string
	for _, c := range s.Results {
		if c.Kind == KindBug && !c.Missing && len(c.Runs) > 0 && !c.Runs[0].Found {
			missed = append(missed, "`"+c.ID+"`")
		}
	}
	if len(missed) > 0 {
		w("\n### Bugs missed in the first run\n\n%s\n", strings.Join(missed, ", "))
	}
}

func breakdown(b *strings.Builder, title string, m map[string]RecallPair) {
	if len(m) == 0 {
		return
	}
	fmt.Fprintf(b, "\n### %s\n\n| | Report tier | Report or Info |\n|---|---|---|\n", title)
	for _, k := range sortedKeys(m) {
		fmt.Fprintf(b, "| %s | %s | %s |\n", k, prop(m[k].Report), prop(m[k].ReportOrInfo))
	}
}

func falseAlarms(b *strings.Builder, title, column string, m map[string]FalseAlarmCount) {
	fmt.Fprintf(b, "\n### %s\n\n| %s | False alarms | Per page |\n|---|---|---|\n", title, column)
	for _, k := range sortedKeys(m) {
		c := m[k]
		fmt.Fprintf(b, "| %s | %d over %d cases | %.2f |\n", k, c.Count, c.Cases, c.PerPage)
	}
}

// prop writes k/n with the rate and its 95% Wilson interval.
func prop(p Proportion) string {
	if p.N == 0 || p.Rate == nil {
		return "0/0"
	}
	return fmt.Sprintf("%d/%d (%.1f%%, 95%% CI %.1f–%.1f%%)", p.K, p.N, *p.Rate*100, *p.Low*100, *p.High*100)
}

func ms(n int, v int64) string {
	if n == 0 {
		return "-"
	}
	return fmt.Sprintf("%d ms", v)
}

func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
