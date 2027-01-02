package internals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The README's "Measured results" cite committed benchmark reports
// (capability benchmark-harness, "Published numbers come from a committed
// report"). A row whose value comes from one names the metric in a code span,
// a dot path into report.json where `sets.<name>` picks a set by name; the
// first number in the row's value cell must be that metric (design decision
// 7 of add-benchmark-harness). Rows without a path are not checked.

var (
	citedReport = regexp.MustCompile(`\(?(bench/results/[^/\s)]+)/report\.(?:md|json)\)?`)
	metricPath  = regexp.MustCompile("`((?:sets|machine|omnisnap)\\.[A-Za-z0-9_.-]+)`")
	firstNumber = regexp.MustCompile(`\d[\d,]*(?:\.\d+)?(?:/\d[\d,]*)?`)
)

// measuredResults returns the README's "## Measured results" section.
func measuredResults(readme string) string {
	_, rest, ok := strings.Cut(readme, "\n## Measured results\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// checkMeasuredResults compares the section's report rows with the cited
// reports and returns every difference, naming the row and both values.
func checkMeasuredResults(t *testing.T, repo, section string) []string {
	t.Helper()
	cited := citedReport.FindAllStringSubmatch(section, -1)
	if cited == nil {
		return []string{`"Measured results" cites no report under bench/results/`}
	}
	// Each published report measures one set; the rows pick theirs by name,
	// so the cited reports' sets are read as one list. Paths outside sets
	// (machine, omnisnap) read the first cited report.
	var report map[string]any
	var sets []any
	seen := map[string]bool{}
	for _, m := range cited {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		b, err := os.ReadFile(filepath.Join(repo, m[1], "report.json"))
		if err != nil {
			return []string{fmt.Sprintf("the cited report %s: %v", m[1], err)}
		}
		var r map[string]any
		if err := json.Unmarshal(b, &r); err != nil {
			return []string{fmt.Sprintf("the cited report %s: %v", m[1], err)}
		}
		if report == nil {
			report = r
		}
		s, _ := r["sets"].([]any)
		sets = append(sets, s...)
	}
	report["sets"] = sets
	var problems []string
	rows := 0
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if !strings.HasPrefix(strings.TrimSpace(line), "|") || len(cells) < 2 {
			continue
		}
		paths := metricPath.FindAllStringSubmatch(cells[0], -1)
		if len(paths) == 0 {
			continue
		}
		rows++
		name := strings.TrimSpace(metricPath.ReplaceAllString(cells[0], ""))
		value := strings.ReplaceAll(cells[1], "*", "")
		got := firstNumber.FindString(value)
		want, err := metricValue(report, paths[0][1])
		switch {
		case err != nil:
			problems = append(problems, fmt.Sprintf("row %q: %v", name, err))
		case strings.ReplaceAll(got, ",", "") != want:
			problems = append(problems, fmt.Sprintf("row %q: the README says %q, %s in the report is %q", name, got, paths[0][1], want))
		}
	}
	if rows == 0 {
		problems = append(problems, `"Measured results" has no row that names a report metric`)
	}
	return problems
}

// metricValue reads a dot path in a report and formats it as the README
// writes it: a proportion as k/n, a count as an integer, a rate with two
// decimals.
func metricValue(report map[string]any, path string) (string, error) {
	var cur any = report
	parts := strings.Split(path, ".")
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if p == "sets" && i+1 < len(parts) {
			sets, _ := report["sets"].([]any)
			var found any
			for _, s := range sets {
				if sm, ok := s.(map[string]any); ok && sm["name"] == parts[i+1] {
					found = sm
				}
			}
			if found == nil {
				return "", fmt.Errorf("no set %q in the report", parts[i+1])
			}
			cur, i = found, i+1
			continue
		}
		obj, ok := cur.(map[string]any)
		if !ok {
			return "", fmt.Errorf("%s: %q is not an object", path, p)
		}
		if cur, ok = obj[p]; !ok {
			return "", fmt.Errorf("%s: no %q in the report", path, p)
		}
		// Labelled precision is a list: groups.<half>.<engine>.<tier>.
		if groups, isList := cur.([]any); isList && p == "groups" && i+3 < len(parts) {
			var found any
			for _, g := range groups {
				if gm, ok := g.(map[string]any); ok && gm["split"] == parts[i+1] && gm["engine"] == parts[i+2] && gm["tier"] == parts[i+3] {
					found = gm
				}
			}
			if found == nil {
				return "", fmt.Errorf("%s: no such group in the report", path)
			}
			cur, i = found, i+3
		}
	}
	switch v := cur.(type) {
	case map[string]any:
		k, kok := v["k"].(float64)
		n, nok := v["n"].(float64)
		if !kok || !nok {
			return "", fmt.Errorf("%s is an object, not a proportion", path)
		}
		return fmt.Sprintf("%d/%d", int(k), int(n)), nil
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v)), nil
		}
		return fmt.Sprintf("%.2f", v), nil
	}
	return "", fmt.Errorf("%s is not a number or a proportion", path)
}

func TestReadmeMatchesTheCitedReport(t *testing.T) {
	repo := root(t)
	b, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	section := measuredResults(string(b))
	if problems := checkMeasuredResults(t, repo, section); len(problems) > 0 {
		t.Errorf("README.md, \"Measured results\":\n%s", strings.Join(problems, "\n"))
	}

	// A changed value must be caught: bump the first checked row's number.
	for _, line := range strings.Split(section, "\n") {
		if !metricPath.MatchString(line) {
			continue
		}
		cells := strings.SplitN(line, "|", 4)
		if len(cells) < 4 {
			continue
		}
		n := firstNumber.FindString(cells[2])
		changed := strings.Replace(section, line, cells[0]+"|"+cells[1]+"|"+strings.Replace(cells[2], n, "9"+n, 1)+"|"+cells[3], 1)
		if len(checkMeasuredResults(t, repo, changed)) == 0 {
			t.Errorf("changing %q to %q in a copy of the README went unnoticed", n, "9"+n)
		}
		break
	}
}

func TestMetricValue(t *testing.T) {
	report := map[string]any{"sets": []any{map[string]any{"name": "planted", "metrics": map[string]any{
		"recall":       map[string]any{"report": map[string]any{"k": 24.0, "n": 24.0, "rate": 1.0}},
		"falseAlarms":  map[string]any{"count": 1.0, "perPage": 0.0323},
		"budgetBreaks": 0.0,
	}}}}
	for path, want := range map[string]string{
		"sets.planted.metrics.recall.report":       "24/24",
		"sets.planted.metrics.falseAlarms.count":   "1",
		"sets.planted.metrics.falseAlarms.perPage": "0.03",
		"sets.planted.metrics.budgetBreaks":        "0",
	} {
		if got, err := metricValue(report, path); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", path, got, err, want)
		}
	}
	for _, path := range []string{"sets.other.metrics", "sets.planted.metrics.recall", "sets.planted.metrics.nope"} {
		if _, err := metricValue(report, path); err == nil {
			t.Errorf("%s: no error", path)
		}
	}
}
