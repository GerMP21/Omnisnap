package bench

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

func TestCaptureBuildRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if cb, err := ReadCaptureBuild(dir); err != nil || cb != nil {
		t.Fatalf("no capture.json: cb=%+v err=%v", cb, err)
	}
	want := Build{Version: "v0.4.0", Commit: "abc123", Dirty: true}.CaptureBuild()
	if err := WriteCaptureBuild(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCaptureBuild(dir)
	if err != nil || got == nil || *got != want {
		t.Fatalf("got %+v err=%v, want %+v", got, err, want)
	}
	if (want != groundtruth.CaptureBuild{Version: "v0.4.0", Commit: "abc123", Dirty: true}) {
		t.Fatalf("CaptureBuild() = %+v", want)
	}
}

func writeSessionWith(t *testing.T, run, site string, cb *groundtruth.CaptureBuild) {
	t.Helper()
	dir := filepath.Join(run, site)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := groundtruth.SessionRecord{URL: "https://" + site + "/", Status: groundtruth.SessionDone, Date: "2026-12-18", Capture: cb}
	b, _ := json.Marshal(rec)
	if err := os.WriteFile(filepath.Join(dir, groundtruth.SessionFile), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func captureMutationFixture() (*Set, []CaseOutcome) {
	set := &Set{Name: "mutation", Source: "mutation", Cases: []Case{
		{ID: "t-a.com", Page: "t-a.com", Kind: KindClean},
		{ID: "t-a.com~firefox~0", Page: "t-a.com/t-a.com~firefox~0", Kind: KindBug},
		{ID: "t-b.com", Page: "t-b.com", Kind: KindClean},
	}}
	var outcomes []CaseOutcome
	for _, c := range set.Cases {
		outcomes = append(outcomes, CaseOutcome{Case: c, Missing: c.ID == "t-b.com"})
	}
	return set, outcomes
}

func TestCaptureEntriesNameEachCaptureBuild(t *testing.T) {
	bundles := t.TempDir()
	run1, run2 := filepath.Join(bundles, "run-1"), filepath.Join(bundles, "run-2")
	old := &groundtruth.CaptureBuild{Version: "v0.3.0-12-ge202b5f", Commit: "e202b5f", Stamped: true}
	writeSessionWith(t, run1, "t-a.com", old)
	writeSessionWith(t, run2, "t-a.com", nil) // captured before builds were recorded
	set, outcomes := captureMutationFixture()
	got, err := CaptureEntries(set, []string{run1, run2}, bundles, outcomes, Build{Version: "v0.4.0", Commit: "f00d"})
	if err != nil {
		t.Fatal(err)
	}
	want := []CaptureEntry{
		{CaseRuns: 2}, // run 2's clean page and mutant name no build
		{Version: "v0.3.0-12-ge202b5f", Commit: "e202b5f", Stamped: true, CaseRuns: 2},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v, want %+v (the missing t-b.com is not counted)", got, want)
	}
}

func TestCaptureEntriesAreLeftOutWhenTheScoringBuildCapturedEverything(t *testing.T) {
	bundles := t.TempDir()
	scoring := Build{Version: "v0.4.0", Commit: "f00d"}
	if err := WriteCaptureBuild(bundles, scoring.CaptureBuild()); err != nil {
		t.Fatal(err)
	}
	set := &Set{Name: "planted", Source: "planted", Cases: []Case{{ID: "p1", Page: "pages/p1.html", Kind: KindBug}}}
	outcomes := []CaseOutcome{{Case: set.Cases[0]}}
	got, err := CaptureEntries(set, []string{filepath.Join(bundles, "run-1"), filepath.Join(bundles, "run-2")}, bundles, outcomes, scoring)
	if err != nil || got != nil {
		t.Fatalf("got %+v err=%v, want none", got, err)
	}
	// The same commit from a modified tree is another build.
	dirty := scoring
	dirty.Dirty = true
	if err := WriteCaptureBuild(bundles, dirty.CaptureBuild()); err != nil {
		t.Fatal(err)
	}
	got, _ = CaptureEntries(set, []string{filepath.Join(bundles, "run-1")}, bundles, outcomes, scoring)
	if len(got) != 1 || !got[0].Dirty || got[0].CaseRuns != 1 {
		t.Fatalf("dirty capture: %+v", got)
	}
}

func TestReportNamesItsCaptureBuilds(t *testing.T) {
	r := fixtureReport(t, 1, false)
	r.Capture = []CaptureEntry{
		{CaseRuns: 3},
		{Version: "v0.3.0-12-ge202b5f", Commit: "e202b5fa54472efd0688d6040c6c6bbfd2b64484", Stamped: true, CaseRuns: 40},
	}
	js, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReport(t, js); err != nil {
		t.Fatalf("schema: %v", err)
	}
	md := string(r.Markdown())
	want := "- Captured with: no recorded build (3 case runs); v0.3.0-12-ge202b5f, commit `e202b5fa5447`, stamped (40 case runs)\n"
	if !strings.Contains(md, want) {
		t.Fatalf("report.md lacks %q:\n%s", want, md)
	}
	r.Capture = nil
	if md := string(r.Markdown()); strings.Contains(md, "Captured with") {
		t.Fatal("a report captured by its scoring build names no capture build")
	}
	js, _ = r.JSON()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(js, &top); err != nil {
		t.Fatal(err)
	}
	if _, ok := top["capture"]; ok {
		t.Fatal("report.json has a capture field although the scoring build captured everything")
	}
}

func TestCommittedReportsStillValidate(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "bench", "results", "*", "report.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no committed reports found: %v", err)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := validateReport(t, b); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestReportSaysWhenTimesWereMeasuredInParallel(t *testing.T) {
	r := fixtureReport(t, 1, false)
	if md := string(r.Markdown()); strings.Contains(md, "scored in parallel") {
		t.Fatal("a one-worker report mentions parallel scoring")
	}
	r.Workers = 4
	js, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReport(t, js); err != nil {
		t.Fatalf("schema: %v", err)
	}
	if md := string(r.Markdown()); !strings.Contains(md, "measured with 4 sites scored in parallel") {
		t.Fatalf("report.md does not say the times were measured in parallel:\n%s", md)
	}
}
