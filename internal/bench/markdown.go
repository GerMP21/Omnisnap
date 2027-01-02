package bench

import (
	"fmt"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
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
	if len(r.Capture) > 0 {
		var builds []string
		for _, c := range r.Capture {
			switch {
			case c.Commit == "":
				builds = append(builds, fmt.Sprintf("no recorded build (%d case runs)", c.CaseRuns))
				continue
			case c.Stamped && c.Dirty:
				builds = append(builds, fmt.Sprintf("%s, commit `%s`, modified tree, stamped (%d case runs)", c.Version, short(c.Commit), c.CaseRuns))
			case c.Stamped:
				builds = append(builds, fmt.Sprintf("%s, commit `%s`, stamped (%d case runs)", c.Version, short(c.Commit), c.CaseRuns))
			case c.Dirty:
				builds = append(builds, fmt.Sprintf("%s, commit `%s`, modified tree (%d case runs)", c.Version, short(c.Commit), c.CaseRuns))
			default:
				builds = append(builds, fmt.Sprintf("%s, commit `%s` (%d case runs)", c.Version, short(c.Commit), c.CaseRuns))
			}
		}
		w("- Captured with: %s\n", strings.Join(builds, "; "))
	}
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
		setMarkdown(&b, s, r.Workers)
	}
	return []byte(b.String())
}

// workers is how many sites were scored at once (0 or 1: one at a time).
func setMarkdown(b *strings.Builder, s SetReport, workers int) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	m := s.Metrics
	w("\n## Set `%s` (version %s)\n\n", s.Name, s.Version)
	w("Manifest SHA-256 `%s`. %d cases, %d missing", s.Manifest, s.Cases, len(s.Missing))
	if len(s.Missing) > 0 {
		if s.Mutation != nil && len(s.Missing) > markdownListMax {
			w(" (listed in `report.json`)")
		} else {
			w(" (%s)", strings.Join(s.Missing, ", "))
		}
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
	if m.FalseAlarms.Cases > 0 {
		w("| False alarms | %d over %d cases, %.2f per page | %s |\n", m.FalseAlarms.Count, m.FalseAlarms.Cases, m.FalseAlarms.PerPage, worstFA)
	} else {
		w("| False alarms | not measured: no control pages | |\n")
	}
	if m.CleanReport != nil && s.Precision != nil {
		w("| Report causes per page | %d over %d pages, %.2f per page | |\n", m.CleanReport.Count, m.CleanReport.Cases, m.CleanReport.PerPage)
	} else if m.CleanReport != nil {
		w("| Report causes per clean page (unlabelled) | %d over %d pages, %.2f per page | |\n", m.CleanReport.Count, m.CleanReport.Cases, m.CleanReport.PerPage)
	}
	w("| Budget breaks | %d | |\n", m.BudgetBreaks)
	if m.Intent != nil {
		w("| Intent violations found | %s | |\n", prop(*m.Intent))
	}
	if s.Precision != nil {
		w("| Precision | per pair and half, below | |\n")
	} else if m.Precision != nil {
		w("| Precision | %s, %d unclear, %d unlabelled | |\n", prop(m.Precision.Proportion), m.Precision.Unclear, m.Precision.Unlabelled)
	} else {
		w("| Precision | not measured: no labels | |\n")
	}
	if s.Stability.Measured && s.Stability.Stable != nil {
		w("| Stable cases | %s | |\n", prop(*s.Stability.Stable))
	} else {
		w("| Stable cases | not measured: one run | |\n")
	}
	if s.Stability.Detection != nil && s.Stability.DetectionAny != nil {
		w("| Same detection in every run, Report tier | %s | |\n", prop(*s.Stability.Detection))
		w("| Same detection in every run, Report or Info | %s | |\n", prop(*s.Stability.DetectionAny))
		w("\nA case is stable when no Report cause anywhere on its page changed between runs. The sites are live and each run captured them again, so a page that changed counts as unstable too. Same detection only asks whether the mutant was found, or missed, in every run.\n")
	}
	if s.Precision != nil {
		precisionMarkdown(b, s.Precision)
	}
	breakdown(b, "Recall by engine pair", m.Recall.ByPair)
	breakdown(b, "Recall by category", m.Recall.ByCategory)
	breakdown(b, "Recall by source", m.Recall.BySource)
	breakdown(b, "Recall by the engine the bug lives in", m.Recall.ByEngine)
	breakdown(b, "Recall by half", m.Recall.BySplit)
	if len(m.Recall.ByCategoryEngine) > 0 {
		operatorRecall(b, m.Recall.ByCategoryEngine)
	}
	if m.FalseAlarms.Cases > 0 {
		falseAlarms(b, "False alarms by engine pair", "Pair", m.FalseAlarms.ByPair)
	}
	if m.CleanReport != nil && s.Precision == nil {
		w("\n### Report causes per clean page (unlabelled), by engine pair\n\nNatural engine differences on real pages are not labelled, so these counts are neither false alarms nor a precision.\n\n| Pair | Report causes | Per page |\n|---|---|---|\n")
		for _, k := range sortedKeys(m.CleanReport.ByPair) {
			c := m.CleanReport.ByPair[k]
			w("| %s | %d over %d pages | %.2f |\n", k, c.Count, c.Cases, c.PerPage)
		}
	}
	if s.Mutation != nil {
		mutationMarkdown(b, s)
	}
	if len(m.FalseAlarms.BySplit) > 0 {
		falseAlarms(b, "False alarms by half", "Half", m.FalseAlarms.BySplit)
	}
	if s.Mutation != nil && len(s.Stability.Unstable) > markdownListMax {
		unstableSummary(b, s.Stability)
	} else if len(s.Stability.Unstable) > 0 {
		w("\n### Unstable cases\n\n")
		for _, u := range s.Stability.Unstable {
			for _, c := range u.Changes {
				w("- `%s`, %s, run %d: %s %s\n", u.Case, c.Engine, c.Run, c.Cause, c.Change)
			}
		}
	}
	w("\n### Time per page\n\nThe diff-and-triage time includes reading the bundle from disk.")
	if workers > 1 {
		w(" These times were measured with %d sites scored in parallel, so they are higher than one site at a time would give.", workers)
	}
	w("\n\n| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |\n|---|---|---|---|---|\n")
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
	if s.Mutation != nil && len(missed) > markdownListMax {
		w("\n### Bugs missed in the first run\n\n%d, listed in `report.json`: the `bug` results whose first run has no `found`.\n", len(missed))
	} else if len(missed) > 0 {
		w("\n### Bugs missed in the first run\n\n%s\n", strings.Join(missed, ", "))
	}
}

// unstableSummary counts the changed causes by kinds, most frequent first,
// where listing every unstable case would bury the report.
func unstableSummary(b *strings.Builder, st Stability) {
	kinds, total := sortedKeys(st.ChangesByKind), 0
	for _, n := range st.ChangesByKind {
		total += n
	}
	sort.SliceStable(kinds, func(i, j int) bool { return st.ChangesByKind[kinds[i]] > st.ChangesByKind[kinds[j]] })
	fmt.Fprintf(b, "\n### Unstable cases\n\n%d cases, %d Report causes that appeared or disappeared. `report.json` lists the cases, each with its first %d changes.\n\n| Kinds | Changes |\n|---|---|\n", len(st.Unstable), total, unstableChangesKept)
	rest := 0
	for i, k := range kinds {
		if i < markdownListMax {
			fmt.Fprintf(b, "| %s | %d |\n", k, st.ChangesByKind[k])
		} else {
			rest += st.ChangesByKind[k]
		}
	}
	if rest > 0 {
		fmt.Fprintf(b, "| other | %d |\n", rest)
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

// operatorRecall is each operator's Report-tier recall per engine family,
// marked when its effective mutants fall short of the quota.
func operatorRecall(b *strings.Builder, m map[string]map[string]RecallPair) {
	families := map[string]bool{}
	for _, by := range m {
		for f := range by {
			families[f] = true
		}
	}
	cols := sortedKeys(families)
	fmt.Fprintf(b, "\n### Recall by operator and engine, Report tier\n\nAn operator with fewer than %d effective mutants in an engine is marked under quota.\n\n| Operator |", MutationQuota)
	for _, f := range cols {
		fmt.Fprintf(b, " %s |", f)
	}
	b.WriteString("\n|---|")
	for range cols {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	// Every operator is listed, so one that no mutant exercised shows as
	// under quota instead of disappearing from the table.
	ops := map[string]bool{}
	for _, op := range groundtruth.MutateOps {
		ops[op] = true
	}
	for op := range m {
		ops[op] = true
	}
	for _, op := range sortedKeys(ops) {
		fmt.Fprintf(b, "| %s |", op)
		for _, f := range cols {
			r, ok := m[op][f]
			switch {
			case !ok:
				b.WriteString(" none, under quota (0) |")
			case r.Report.N < MutationQuota:
				fmt.Fprintf(b, " %s, under quota (%d) |", prop(r.Report), r.Report.N)
			default:
				fmt.Fprintf(b, " %s |", prop(r.Report))
			}
		}
		b.WriteString("\n")
	}
}

// mutationMarkdown traces a mutation set to its inputs.
func mutationMarkdown(b *strings.Builder, s SetReport) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	mi := s.Mutation
	w("\n### Inputs\n\n")
	w("- Site list: `%s`, SHA-256 `%s`, written %s; rejected:", mi.Sites, mi.SitesSHA256, mi.SitesGenerated)
	for _, k := range sortedKeys(mi.SitesRejected) {
		w(" %s %d,", k, mi.SitesRejected[k])
	}
	w("\n- Training site list SHA-256 `%s` (`assets/model/training-sites.txt`)\n", mi.TrainingSHA256)
	w("- `mutate.js` SHA-256 `%s`\n", mi.MutateJSSHA256)
	for i, d := range s.RunDates {
		w("- Run %d sessions: %s\n", i+1, d)
	}
	w("- Sites left out of the set: %d\n", len(mi.Excluded))
	if len(mi.Ineffective) > 0 {
		w("\n### Ineffective mutants\n\nMutants that moved nothing: counted, and left out of recall.\n\n| Operator | Engine | Ineffective |\n|---|---|---|\n")
		for _, op := range sortedKeys(mi.Ineffective) {
			for _, e := range sortedKeys(mi.Ineffective[op]) {
				w("| %s | %s | %d |\n", op, e, mi.Ineffective[op][e])
			}
		}
	}
	if len(mi.Excluded) > 0 {
		w("\n### Sites left out\n\n")
		for _, slug := range sortedKeys(mi.Excluded) {
			w("- `%s`: %s\n", slug, mi.Excluded[slug])
		}
	}
}
