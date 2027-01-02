package bench

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// goldenPage is a planted page captured in Chrome and Firefox
// (testdata/golden/planted), used as a real site's clean captures.
const goldenPage = "../../testdata/golden/planted/01-card-width"

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// writeCleanPage copies the golden page's Chrome and Firefox captures into
// pageDir, as a session's clean captures.
func writeCleanPage(t *testing.T, pageDir string) {
	t.Helper()
	for _, e := range []string{"chrome", "firefox"} {
		for _, f := range []string{"-a.json", "-a.png", "-a.probes.json.gz", "-b.json", "-b.probes.json.gz"} {
			copyFile(t, filepath.Join(goldenPage, e+f), filepath.Join(pageDir, e+f))
		}
	}
}

// writeRealMutant writes a Firefox mutant of pageDir's clean page: one
// element shrunk and marked as the mutation's target, labelled by
// groundtruth.LabelMutant as the lab labels it. It returns the mutant's
// directory, its capture and its answer key, choosing the first element whose
// change gives the scorer at least one positive cause.
func writeRealMutant(t *testing.T, pageDir, slug string) (string, *schema.Capture, groundtruth.MutantLabel, MutantVerdict) {
	t.Helper()
	clean, err := ReadCapture(filepath.Join(pageDir, "firefox-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	clean2, err := ReadCapture(filepath.Join(pageDir, "firefox-b.json"))
	if err != nil {
		t.Fatal(err)
	}
	mask := layoutdiff.DynamicMask(layoutdiff.Prep(clean, ""), layoutdiff.Prep(clean2, ""))
	scorer, err := NewMutantScorer(pageDir, slug)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(pageDir, slug+"~firefox~0")
	copyFile(t, filepath.Join(pageDir, "firefox-a.png"), filepath.Join(dir, "firefox-a.png"))
	copyFile(t, filepath.Join(pageDir, "firefox-a.probes.json.gz"), filepath.Join(dir, "firefox-a.probes.json.gz"))
	var paths [][]int
	var walk func(n *schema.Node, path []int)
	walk = func(n *schema.Node, path []int) {
		if n.B[2] > 120 && n.B[3] > 20 && len(path) > 1 {
			paths = append(paths, append([]int(nil), path...))
		}
		for i := range n.K {
			walk(&n.K[i], append(path, i))
		}
	}
	walk(&clean.Root, nil)
	for _, p := range paths {
		mutated, _ := ReadCapture(filepath.Join(pageDir, "firefox-a.json"))
		n := &mutated.Root
		for _, i := range p {
			n = &n.K[i]
		}
		n.B[2] -= 80
		n.Mut = true
		mutated.Meta.Mutation = &schema.Mutation{Op: "padding", Seed: 1, Engine: "firefox"}
		label, err := groundtruth.LabelMutant(clean, mutated, mask)
		if err != nil || !label.Effective {
			continue
		}
		v, err := scorer.Score("firefox", dir, mutated, label)
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Positives) == 0 {
			continue
		}
		writeJSON(t, filepath.Join(dir, "firefox-a.json"), mutated)
		return dir, mutated, label, v
	}
	t.Fatal("no element of the golden page gives a mutant with a positive cause")
	return "", nil, groundtruth.MutantLabel{}, MutantVerdict{}
}

// labelFile is the labels.json the lab writes for label, with the capture
// build's positive causes.
func labelFile(label groundtruth.MutantLabel, causes []string) map[string]any {
	uids := []int{}
	for uid := range label.PositiveUIDs {
		uids = append(uids, uid)
	}
	return map[string]any{"op": label.Op, "target": label.Target, "scope": label.Scope, "effective": label.Effective,
		"changed": label.Changed, "positives": label.Positives, "positiveUids": uids, "causes": causes}
}

func TestBenchScoreRecomputesAMutantsPositiveCauses(t *testing.T) {
	page := filepath.Join(t.TempDir(), "run-1", "t-a.com")
	writeCleanPage(t, page)
	dir, _, label, want := writeRealMutant(t, page, "t-a.com")

	// Stored by the capture build exactly as the lab writes them: scoring
	// gives the same positives.
	writeJSON(t, filepath.Join(dir, "labels.json"), labelFile(label, want.Positives))
	cr, _, err := scoreMutant(dir, map[string]Engine{}, map[string]*MutantScorer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(cr.Positives) != len(want.Positives) {
		t.Fatalf("positives %v, want %v", cr.Positives, want.Positives)
	}
	for _, id := range want.Positives {
		if !cr.Positives[id] {
			t.Fatalf("positives %v, want %v", cr.Positives, want.Positives)
		}
	}

	// A capture build with other triage wrote other causes: the report uses
	// this build's, never the stored ones.
	writeJSON(t, filepath.Join(dir, "labels.json"), labelFile(label, []string{"cause-of-an-older-build"}))
	cr, _, err = scoreMutant(dir, map[string]Engine{}, map[string]*MutantScorer{})
	if err != nil {
		t.Fatal(err)
	}
	if cr.Positives["cause-of-an-older-build"] || len(cr.Positives) != len(want.Positives) {
		t.Fatalf("scored the stored causes: %v", cr.Positives)
	}
	if len(cr.Pairs) != 1 || cr.Pairs[0].Engine != "firefox" || cr.Baseline != "chrome" {
		t.Fatalf("pair: %+v baseline %s", cr.Pairs, cr.Baseline)
	}
}

func TestAnIneffectiveAnswerKeyHasNoPositives(t *testing.T) {
	page := filepath.Join(t.TempDir(), "run-1", "t-a.com")
	writeCleanPage(t, page)
	dir, _, label, want := writeRealMutant(t, page, "t-a.com")
	label.Effective = false
	writeJSON(t, filepath.Join(dir, "labels.json"), labelFile(label, want.Positives))
	cr, _, err := scoreMutant(dir, map[string]Engine{}, map[string]*MutantScorer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(cr.Positives) != 0 {
		t.Fatalf("an ineffective mutant scored positives: %v", cr.Positives)
	}
}

func TestScoringInParallelGivesTheSameResult(t *testing.T) {
	run := filepath.Join(t.TempDir(), "run-1")
	set := &Set{Name: "mutation", Version: "1", Source: "mutation"}
	for _, slug := range []string{"t-a.com", "t-b.com", "t-c.com", "t-d.com"} {
		page := filepath.Join(run, slug)
		writeCleanPage(t, page)
		dir, _, label, v := writeRealMutant(t, page, slug)
		writeJSON(t, filepath.Join(dir, "labels.json"), labelFile(label, v.Positives))
		set.Cases = append(set.Cases,
			Case{ID: slug, Page: slug, Kind: KindClean},
			Case{ID: filepath.Base(dir), Page: slug + "/" + filepath.Base(dir), Kind: KindBug, Engine: "gecko", Category: "padding", Expect: label.Positives})
	}
	result := func(workers int) []byte {
		outcomes, engines, err := ScoreBundlesParallel(set, []string{run}, workers)
		if err != nil {
			t.Fatal(err)
		}
		for i := range outcomes {
			outcomes[i].CaptureMS, outcomes[i].DiffMS = nil, nil // times differ run to run
		}
		sr := SetResult(set, outcomes, 1)
		sr.Timing = Timing{}
		b, err := json.Marshal(struct {
			Set     SetReport
			Engines []Engine
		}{sr, engines})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	one, four := result(1), result(4)
	if string(one) != string(four) {
		t.Fatalf("one worker and four workers disagree:\n%s\n%s", one, four)
	}
}
