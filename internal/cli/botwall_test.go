package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// settle-public-surface-questions group 7 (backlog B7 row 7): a small page is
// a bot wall only under an empty or challenge title. Any other small page is
// compared and each of its results says how small it is, unless
// --allow-small-pages.

// smallPage is what extract.js returns for a page of n elements titled title.
func smallPage(n int, title string) string {
	b, _ := json.Marshal(map[string]any{
		"meta": map[string]any{"url": "u", "title": title, "ua": "UA", "vw": 1280, "vh": 800, "cw": 1280, "dpr": 1,
			"docW": 1280, "docH": 900, "nodes": n, "truncated": false, "fonts": map[string]any{"loaded": []string{}, "failed": []string{}}},
		"root": map[string]any{"t": "html", "b": []float64{0, 0, 1280, 900}, "d": "block"},
	})
	return string(b)
}

func TestSmallPageIsComparedWithAWarning(t *testing.T) {
	for _, allow := range []bool{false, true} {
		m := &fakeMachine{browsers: fiveEngines(), extract: map[string]string{"chrome": smallPage(23, "Fast.com")}}
		out := filepath.Join(t.TempDir(), "out")
		args := []string{"https://example.com/", "--out", out, "--quiet", "--runs", "1", "--baseline", "chrome"}
		if allow {
			args = append(args, "--allow-small-pages")
		}
		if code, _, stderr := run(t, m, args...); code != ExitOK {
			t.Fatalf("allow=%v: exit %d; stderr %s", allow, code, stderr)
		}
		s := readSummary(t, out)
		if len(s.Results) == 0 {
			t.Fatalf("allow=%v: no results", allow)
		}
		const want = "small page: 23 elements on the baseline"
		for _, r := range s.Results {
			if r.Status != "ok" {
				t.Errorf("allow=%v: %s is %s; want compared", allow, r.Engine.Engine, r.Status)
			}
			if got := slices.Contains(r.Warnings, want); got == allow {
				t.Errorf("allow=%v: %s warnings %q", allow, r.Engine.Engine, r.Warnings)
			}
		}
	}
}

func TestChallengeTitleIsABotWall(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines(), extract: map[string]string{"chrome": smallPage(12, "Just a moment...")}}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out, "--json", "--runs", "1", "--baseline", "chrome")
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	// backlog B29: the results and the page-done event say unreachable, with
	// the reason failed.json gives.
	const why = `baseline rendered 12 elements titled "Just a moment...": a bot wall or an error page`
	assertUnreachable(t, out, stdout, why)
	b, err := os.ReadFile(filepath.Join(out, "example.com", "failed.json"))
	if err != nil {
		entries, _ := os.ReadDir(out)
		t.Fatalf("no failed.json: %v (bundle holds %v)", err, entries)
	}
	if !strings.Contains(string(b), `12 elements titled \"Just a moment...\"`) {
		t.Errorf("failed.json %s; want the count and the title", b)
	}
}

// assertUnreachable checks that every result of example.com is unreachable
// with the warning want (a prefix when it ends in "…"), that summary.json
// validates, and that the page-done progress event says unreachable.
func assertUnreachable(t *testing.T, out, progress, want string) {
	t.Helper()
	s := readSummary(t, out)
	if len(s.Results) == 0 {
		t.Fatal("no results")
	}
	prefix, isPrefix := strings.CutSuffix(want, "…")
	for _, r := range s.Results {
		ok := len(r.Warnings) == 1 && (r.Warnings[0] == want || isPrefix && strings.HasPrefix(r.Warnings[0], prefix))
		if r.Page.Slug != "example.com" || r.Status != schema.StatusUnreachable || !ok {
			t.Errorf("%s/%s: status %s, warnings %q; want unreachable with %q", r.Page.Slug, r.Engine.Engine, r.Status, r.Warnings, want)
		}
	}
	done := 0
	for _, l := range lines(progress) {
		var ev struct{ Type, Page, Status string }
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatalf("progress line %q: %v", l, err)
		}
		if ev.Type == string(schema.EventPageDone) {
			done++
			if ev.Page != "example.com" || ev.Status != string(schema.StatusUnreachable) {
				t.Errorf("page-done %s; want example.com unreachable", l)
			}
		}
	}
	if done != 1 {
		t.Errorf("%d page-done events; want 1", done)
	}
}

// backlog B29: a baseline that times out makes the page unreachable, with
// the timeout as the reason.
func TestBaselineTimeoutIsUnreachable(t *testing.T) {
	m := &fakeMachine{browsers: []discovery.Browser{blink("chrome"), gecko("firefox")}, timeoutNav: map[string]bool{"chrome": true}}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out, "--json", "--runs", "1", "--baseline", "chrome")
	if code != ExitAllFailed {
		t.Fatalf("exit %d; want %d (no page compared); stderr %s", code, ExitAllFailed, stderr)
	}
	assertUnreachable(t, out, stdout, "baseline timed out: …")
}

// A reachable page whose engine capture fails stays failed: unreachable is
// only for the pages failed.json marks.
func TestMissingEngineCaptureStaysFailed(t *testing.T) {
	m := &fakeMachine{browsers: []discovery.Browser{blink("chrome"), gecko("firefox"), blink("edge")}, failNav: map[string]bool{"firefox": true}}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out, "--json", "--runs", "1", "--baseline", "chrome")
	if code == ExitInternal || code == ExitUsage {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	s := readSummary(t, out)
	var firefox *schema.Result
	for i := range s.Results {
		if s.Results[i].Engine.Engine == "firefox" {
			firefox = &s.Results[i]
		}
	}
	if firefox == nil || firefox.Status != schema.StatusFailed || len(firefox.Warnings) == 0 || !strings.HasPrefix(firefox.Warnings[0], "firefox capture missing: ") {
		t.Errorf("firefox result %+v; want failed with \"firefox capture missing: …\"", firefox)
	}
	if _, err := os.Stat(filepath.Join(out, "example.com", "failed.json")); err == nil {
		t.Error("failed.json written for a page the baseline loaded")
	}
	done := 0
	for _, l := range lines(stdout) {
		if strings.Contains(l, `"page-done"`) {
			done++
			if !strings.Contains(l, `"status":"failed"`) {
				t.Errorf("page-done %s; want failed", l)
			}
		}
	}
	if done != 1 {
		t.Errorf("%d page-done events; want 1", done)
	}
}
