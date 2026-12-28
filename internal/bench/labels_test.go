package bench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

var labelDay = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// fakeCauses makes n causes of one group, ten per site.
func fakeCauses(engine, split string, tier schema.Tier, n int) []SetCause {
	var out []SetCause
	for i := 0; i < n; i++ {
		node := i
		site := fmt.Sprintf("t-%s-%d.example", split, i/10)
		out = append(out, SetCause{Case: Case{ID: site, Page: "https://" + site + "/", Kind: KindClean, Split: split}, Engine: engine, Baseline: "chrome",
			Cause: pipeline.FindingsCause{Side: "A", Node: &node, Cause: schema.Cause{ID: fmt.Sprintf("%s@%s|%s|%d", site, engine, tier, i), Tier: tier, Kinds: []string{"width"}, Selector: "div"}}})
	}
	return out
}

func sampleIDs(t *testing.T, causes []SetCause, seed string, sizes SampleSizes) []string {
	t.Helper()
	s, _, err := drawSample(causes, seed, sizes)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, d := range s {
		ids = append(ids, d.id)
	}
	sort.Strings(ids)
	return ids
}

func TestTheSampleCanBeDrawnAgain(t *testing.T) {
	causes := fakeCauses("firefox", SplitHeldOut, schema.TierReport, 500)
	first := sampleIDs(t, causes, "s", SampleSizes{HeldOut: 240})
	if len(first) != 240 {
		t.Fatalf("drew %d", len(first))
	}
	reversed := append([]SetCause(nil), causes...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	if got := sampleIDs(t, reversed, "s", SampleSizes{HeldOut: 240}); strings.Join(got, " ") != strings.Join(first, " ") {
		t.Error("the sample depends on the order of the causes")
	}
	if got := sampleIDs(t, causes, "other", SampleSizes{HeldOut: 240}); strings.Join(got, " ") == strings.Join(first, " ") {
		t.Error("the seed does not change the sample")
	}
	in := func(ids []string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	bigger := in(sampleIDs(t, causes, "s", SampleSizes{HeldOut: 400}))
	for _, id := range first {
		if !bigger[id] {
			t.Fatalf("a larger sample lost %s", id)
		}
	}
	for _, drop := range []int{0, 123, 499} {
		less := in(sampleIDs(t, append(append([]SetCause(nil), causes[:drop]...), causes[drop+1:]...), "s", SampleSizes{HeldOut: 240}))
		lost := 0
		for _, id := range first {
			if !less[id] {
				lost++
			}
		}
		if lost > 1 {
			t.Errorf("removing cause %d changed %d places in the sample", drop, lost)
		}
	}
}

func TestASmallGroupIsLabelledWhole(t *testing.T) {
	causes := append(fakeCauses("firefox", SplitDevelopment, schema.TierReport, 45), fakeCauses("firefox", SplitDevelopment, schema.TierInfo, 9)...)
	s, groups, err := drawSample(causes, "s", DefaultSampleSizes)
	if err != nil {
		t.Fatal(err)
	}
	// Info causes are drawn from the held-out half only.
	if len(s) != 45 || len(groups) != 1 || groups[0].Population != 45 || groups[0].Sample != 45 {
		t.Errorf("drew %d, groups %+v", len(s), groups)
	}
}

func newFile(t *testing.T, causes []SetCause, sizes SampleSizes) *LabelsFile {
	t.Helper()
	f := &LabelsFile{Seed: "s", Round: 1, Sizes: sizes}
	if _, err := f.Update(causes); err != nil {
		t.Fatal(err)
	}
	return f
}

// label gives every sampled cause both labels.
func label(f *LabelsFile, of func(i int) string) {
	n := 0
	for i := range f.Labels {
		if l := &f.Labels[i]; l.Sampled && !l.done() {
			l.Model = &ModelLabel{Label: of(n), Reason: "r", Model: "m", PromptSHA256: "p", Date: "2026-12-22"}
			l.Owner = &OwnerLabel{Label: of(n), Date: "2026-12-22"}
			if l.Blind {
				l.OwnerBlind = l.Owner
			}
			n++
		}
	}
}

func asOutcomes(causes []SetCause, pages int, engine, split string) []CaseOutcome {
	var out []CaseOutcome
	at := map[string]int{}
	for _, c := range causes {
		i, ok := at[c.Case.ID]
		if !ok {
			i = len(out)
			at[c.Case.ID] = i
			out = append(out, CaseOutcome{Case: c.Case, Baseline: c.Baseline, Pairs: []PairRun{{Engine: c.Engine}}, Runs: []CaseScore{{}}})
		}
		out[i].Pairs[0].Causes = append(out[i].Pairs[0].Causes, c.Cause)
	}
	for i := len(out); i < pages; i++ {
		out = append(out, CaseOutcome{Case: Case{ID: fmt.Sprintf("t-empty-%d", i), Kind: KindClean, Split: split}, Baseline: "chrome", Pairs: []PairRun{{Engine: engine}}, Runs: []CaseScore{{}}})
	}
	return out
}

func TestLabelsCarryOver(t *testing.T) {
	causes := fakeCauses("firefox", SplitHeldOut, schema.TierReport, 100)
	f := newFile(t, causes, SampleSizes{HeldOut: 100})
	label(f, func(int) string { return LabelBug })
	blind := 0
	for _, l := range f.Labels {
		if l.Blind {
			blind++
		}
	}
	if blind != blindMin {
		t.Errorf("%d blind causes, want %d", blind, blindMin)
	}

	next := append([]SetCause(nil), causes[1:]...) // the first cause is gone
	next[0].Cause.Kinds = []string{"height"}       // the second has other kinds
	next[1].Cause.ID = "renamed by the release"    // the third has another finding id
	f.Round++
	todo, err := f.Update(next)
	if err != nil {
		t.Fatal(err)
	}
	if len(todo) != 1 || todo[0].Cause.Kinds[0] != "height" {
		t.Fatalf("to label: %d causes", len(todo))
	}
	if len(f.Labels) != 101 {
		t.Errorf("%d labels kept, want 101", len(f.Labels))
	}
	label(f, func(int) string { return LabelCapture })
	p, err := f.Precision(asOutcomes(next, 10, "firefox", SplitHeldOut))
	if err != nil {
		t.Fatal(err)
	}
	if p.CarriedOver != 98 || p.New != 1 {
		t.Errorf("carried %d, new %d; want 98 and 1", p.CarriedOver, p.New)
	}
	if c := p.Groups[0].Counts; c.Bug != 98 || c.Capture != 1 {
		t.Errorf("counts %+v: a gone cause must not count", c)
	}
	if p.Agreement == nil || p.Agreement.N != blindMin {
		t.Errorf("the blind sample was not carried over: %+v", p.Agreement)
	}
}

// use-compared-run-evidence, design decision 4: a label stays only when its
// crops show the captures that are compared.
func TestALabelFromOtherCapturesIsMadeAgain(t *testing.T) {
	causes := fakeCauses("firefox", SplitHeldOut, schema.TierReport, 4)
	f := newFile(t, causes, SampleSizes{HeldOut: 4})
	label(f, func(int) string { return LabelBug })
	byNode := func(n int) *CauseLabel {
		for i := range f.Labels {
			if *f.Labels[i].Node == n {
				return &f.Labels[i]
			}
		}
		t.Fatalf("no label for node %d", n)
		return nil
	}
	byNode(0).Runs, byNode(1).Runs = nil, nil // made before runs were recorded
	byNode(2).Runs = &LabelRuns{Baseline: "a", Engine: "b"}
	next := append([]SetCause(nil), causes...)
	next[1].Runs = LabelRuns{Baseline: "a", Engine: "b"}
	next[2].Runs = LabelRuns{Baseline: "a", Engine: "b"}
	next[3].Runs = LabelRuns{Baseline: "b", Engine: "a"}

	var outcomes []CaseOutcome
	for _, c := range next {
		outcomes = append(outcomes, CaseOutcome{Case: c.Case, Baseline: c.Baseline, Runs: []CaseScore{{}},
			Pairs: []PairRun{{Engine: c.Engine, Runs: c.Runs, Causes: []pipeline.FindingsCause{c.Cause}}}})
	}
	p, err := f.Precision(outcomes)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Unlabelled) != 2 {
		t.Errorf("unlabelled %v; want nodes 1 and 3", p.Unlabelled)
	}
	todo, err := f.Update(next)
	if err != nil {
		t.Fatal(err)
	}
	var again []int
	for _, c := range todo {
		again = append(again, *c.Cause.Node)
	}
	sort.Ints(again)
	if fmt.Sprint(again) != "[1 3]" {
		t.Errorf("labelled again: nodes %v; want 1 and 3", again)
	}
	if l := byNode(0); !l.done() || *l.Runs != (LabelRuns{Baseline: "a", Engine: "a"}) {
		t.Errorf("node 0: %+v; its label must stay and name run a", l)
	}
	if l := byNode(1); l.Model != nil || l.Owner != nil || *l.Runs != next[1].Runs {
		t.Errorf("node 1: %+v; its label must go and name the new runs", l)
	}
}

func TestPrecisionCountsCategories(t *testing.T) {
	causes := fakeCauses("firefox", SplitHeldOut, schema.TierReport, 100)
	f := newFile(t, causes, SampleSizes{HeldOut: 100})
	label(f, func(i int) string {
		switch {
		case i < 40:
			return LabelBug
		case i < 70:
			return LabelAcceptable
		case i < 95:
			return LabelCapture
		}
		return LabelUnclear
	})
	out := asOutcomes(causes, 10, "firefox", SplitHeldOut)
	p, err := f.Precision(out)
	if err != nil {
		t.Fatal(err)
	}
	g := p.Groups[0]
	if g.Precision == nil || g.Precision.K != 40 || g.Precision.N != 95 || g.Counts != (CategoryCounts{40, 30, 25, 5}) {
		t.Fatalf("group %+v, precision %+v", g, g.Precision)
	}
	if g.Sites != 10 || g.MostPerSite != 10 {
		t.Errorf("sites %d, most %d", g.Sites, g.MostPerSite)
	}

	for i := range f.Labels {
		if f.Labels[i].ID == causeID(causes[7]) {
			f.Labels[i].Owner = nil
		}
	}
	p, err = f.Precision(out)
	if err != nil {
		t.Fatal(err)
	}
	if p.Groups[0].Precision != nil || len(p.Unlabelled) != 1 || !strings.Contains(p.Unlabelled[0], causes[7].Cause.ID) {
		t.Errorf("a cause without a final label: precision %v, unlabelled %v", p.Groups[0].Precision, p.Unlabelled)
	}
	var b strings.Builder
	precisionMarkdown(&b, p)
	if !strings.Contains(b.String(), "No precision: 1 sampled causes") {
		t.Error("report.md does not say why there is no precision")
	}
}

func TestEstimatedFalseAlarmsPerPage(t *testing.T) {
	causes := fakeCauses("webkitgtk", SplitHeldOut, schema.TierReport, 1000) // 100 pages of 10
	extra := fakeCauses("webkitgtk", SplitHeldOut, schema.TierReport, 1200)[1000:]
	for i := range extra { // 200 more on those same pages
		extra[i].Case = causes[i*5].Case
	}
	causes = append(causes, extra...)
	f := newFile(t, causes, SampleSizes{HeldOut: 240})
	label(f, func(i int) string {
		switch {
		case i < 60:
			return LabelAcceptable
		case i < 96:
			return LabelCapture
		}
		return LabelBug
	})
	p, err := f.Precision(asOutcomes(causes, 100, "webkitgtk", SplitHeldOut))
	if err != nil {
		t.Fatal(err)
	}
	g := p.Groups[0]
	if g.Population != 1200 || g.Pages != 100 || g.Sample != 240 {
		t.Fatalf("group %+v", g)
	}
	if *g.AcceptablePerPage != 3 || *g.CapturePerPage != 1.8 {
		t.Errorf("per page %v and %v, want 3.0 and 1.8", *g.AcceptablePerPage, *g.CapturePerPage)
	}
}

func TestCohenKappa(t *testing.T) {
	near := func(got *float64, want float64) bool { return got != nil && math.Abs(*got-want) < 1e-4 }
	// 2x2: po = 35/50 = 0.7; pe = (25*30 + 25*20)/2500 = 0.5; kappa = 0.4.
	if k := CohenKappa([][]int{{20, 5}, {10, 15}}); !near(k, 0.4) {
		t.Errorf("2x2: %v", k)
	}
	// 3x3: n = 100, po = 0.69; rows 40,30,30, columns 40,35,25;
	// pe = (1600+1050+750)/10000 = 0.34; kappa = 0.35/0.66 = 0.5303.
	if k := CohenKappa([][]int{{30, 5, 5}, {5, 22, 3}, {5, 8, 17}}); !near(k, (0.69-0.34)/0.66) {
		t.Errorf("3x3: %v", *k)
	}
	if CohenKappa([][]int{{10, 0}, {0, 0}}) != nil || CohenKappa([][]int{{0, 0}, {0, 0}}) != nil {
		t.Error("kappa must be undefined when chance agrees on everything, and on an empty table")
	}
}

func TestAgreementNeedsTheWholeBlindSample(t *testing.T) {
	causes := fakeCauses("firefox", SplitHeldOut, schema.TierReport, 100)
	f := newFile(t, causes, SampleSizes{HeldOut: 100})
	label(f, func(i int) string { return LabelCategories[i%2] })
	for i := range f.Labels {
		if f.Labels[i].Blind {
			f.Labels[i].OwnerBlind = nil
			break
		}
	}
	p, err := f.Precision(asOutcomes(causes, 10, "firefox", SplitHeldOut))
	if err != nil {
		t.Fatal(err)
	}
	if p.Agreement != nil || p.Groups[0].Precision == nil {
		t.Errorf("agreement %+v, precision %v: want none and a figure", p.Agreement, p.Groups[0].Precision)
	}
	var b strings.Builder
	precisionMarkdown(&b, p)
	if !strings.Contains(b.String(), "Agreement: not measured") || strings.Contains(b.String(), "kappa") {
		t.Error("report.md must say that the agreement was not measured and give no kappa")
	}
}

// promptExample is the answer line shown in bench/labelling/prompt.md, filled
// in as the prompt says.
func promptExample(t *testing.T, id, hash string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(PromptPath)))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?m)^\\{\"id\".*\\}$").FindString(string(b))
	if m == "" {
		t.Fatal("the prompt shows no answer line")
	}
	return strings.NewReplacer("<the packet's id>", id, "<your model id>", "some-model", "<the packet's promptSha256>", hash).Replace(m)
}

func TestImportModelLabels(t *testing.T) {
	f := newFile(t, fakeCauses("firefox", SplitHeldOut, schema.TierReport, 5), SampleSizes{HeldOut: 5})
	hash, err := PromptHash(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	line := func(id, label, model, hash string) string {
		b, _ := json.Marshal(ModelLine{ID: id, Label: label, Reason: "seen", Model: model, PromptSHA256: hash})
		return string(b)
	}
	f.Labels[4].Owner = &OwnerLabel{Label: LabelBug, Date: "2026-12-22"}
	in := strings.Join([]string{
		promptExample(t, f.Labels[0].ID, hash),
		line("nope", LabelBug, "m", hash),
		line(f.Labels[1].ID, "false-alarm", "m", hash),
		line(f.Labels[1].ID, LabelBug, "", hash),
		line(f.Labels[1].ID, LabelBug, "m", "old"),
		line(f.Labels[4].ID, LabelBug, "m", hash),
		line(f.Labels[2].ID, LabelCapture, "m", hash),
	}, "\n")
	merged, rejected := f.Import(strings.NewReader(in), hash, labelDay)
	if merged != 2 || f.Labels[0].Model == nil || f.Labels[2].Model == nil || f.Labels[1].Model != nil {
		t.Errorf("merged %d", merged)
	}
	for i, want := range []string{"line 2: unknown cause", "line 3: unknown category", "line 4: missing model", "line 5: prompt hash", "line 6: cause"} {
		if i >= len(rejected) || !strings.HasPrefix(rejected[i].Error(), want) {
			t.Errorf("rejection %d: %v, want %q", i, rejected, want)
		}
	}
}

// writeLabelledSet makes a labelled set and captures with one difference: a
// block that is 40 px wider in the compared engine.
func writeLabelledSet(t *testing.T) (set, run string) {
	t.Helper()
	root := t.TempDir()
	set, run = filepath.Join(root, "set"), filepath.Join(root, "run-1")
	s := &Set{Name: "real-sites", Version: "1", Source: "labelled"}
	for i := 0; i < 2; i++ {
		id := fmt.Sprintf("t-%d.example", i)
		s.Cases = append(s.Cases, Case{ID: id, Page: "https://" + id[2:] + "/", Kind: KindClean, Split: []string{SplitDevelopment, SplitHeldOut}[i],
			Provenance: Provenance{Source: "labelled", Origin: OriginExternal, Licence: "x"}})
		dir := filepath.Join(run, id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for engine, w := range map[string]float64{"chrome": 300, "firefox": 340} {
			c := schema.Capture{Meta: schema.Meta{URL: s.Cases[i].Page, VW: 1280, VH: 800, CW: 1280, DPR: 1, DocW: 1280, DocH: 800, Engine: engine, Shot: schema.Shot{W: 1280, H: 800}},
				Root: schema.Node{T: "body", D: "block", B: [4]float64{0, 0, 1280, 800}, K: []schema.Node{
					{T: "div", C: "card", D: "block", B: [4]float64{100, 100, w, 200}},
					{T: "div", C: "foot", D: "block", B: [4]float64{100, 400, 500, 100}}}}}
			b, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rect(0, 0, 1280, 800))
			for y := 100; y < 300; y++ {
				for x := 100; x < 100+int(w); x++ {
					img.Set(x, y, color.RGBA{B: 200, A: 255})
				}
			}
			var p bytes.Buffer
			if err := png.Encode(&p, img); err != nil {
				t.Fatal(err)
			}
			for name, data := range map[string][]byte{engine + "-a.json": b, engine + "-b.json": b, engine + "-a.png": p.Bytes()} {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	b, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(set, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(set, "set.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return set, run
}

func exportFixture(t *testing.T) (set, run, out string, res *ExportResult) {
	t.Helper()
	set, run = writeLabelledSet(t)
	out = filepath.Join(filepath.Dir(set), "packets")
	res, err := ExportPackets(ExportOptions{SetDir: set, Bundles: run, Out: out, Repo: filepath.Join("..", ".."),
		Labels: filepath.Join(set, LabelsFileName), Seed: "s", Sizes: DefaultSampleSizes, Workers: 1})
	if err != nil {
		t.Fatal(err)
	}
	return set, run, out, res
}

func TestExportWritesPacketsWithoutTheTier(t *testing.T) {
	set, run, out, res := exportFixture(t)
	if res.Packets == 0 {
		t.Fatal("the fixture gives no cause")
	}
	raw, err := os.ReadFile(filepath.Join(out, PacketsFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"tier", "score", "label", "model", "consequences", "split", "blind"} {
			if _, ok := m[k]; ok {
				t.Errorf("a packet tells the labeller %q", k)
			}
		}
		for _, k := range []string{"baselineCrop", "engineCrop"} {
			img := decodePNG(t, filepath.Join(out, CropsDir, m[k].(string)))
			if img.Bounds().Dx() > 1280 || img.Bounds().Dy() > cropMaxImageH {
				t.Errorf("crop %v is %v", m[k], img.Bounds())
			}
		}
	}

	// The labels feed the report, and an unchanged finished cause is not
	// exported again.
	path := filepath.Join(set, LabelsFileName)
	f, err := LoadLabels(path)
	if err != nil {
		t.Fatal(err)
	}
	label(f, func(int) string { return LabelBug })
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	r, err := Score(set, run, "test", filepath.Join("..", ".."), labelDay, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := r.Sets[0].Precision
	if p == nil || len(p.Unlabelled) != 0 || p.LabelsSHA256 == "" || p.New != res.Packets {
		t.Fatalf("precision %+v", p)
	}
	dir := t.TempDir()
	if err := WriteReport(dir, r); err != nil {
		t.Fatal(err)
	}
	js, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReport(t, js); err != nil {
		t.Error(err)
	}
	again, err := ExportPackets(ExportOptions{SetDir: set, Bundles: run, Out: out + "-2", Repo: filepath.Join("..", ".."),
		Labels: path, Sizes: DefaultSampleSizes, Workers: 1, NewRound: true})
	if err != nil {
		t.Fatal(err)
	}
	if again.Packets != 0 || len(again.Carried) != res.Packets {
		t.Errorf("exported %d again, carried %d", again.Packets, len(again.Carried))
	}
}

func decodePNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestCropElement(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 9000))
	box := func(x, y, w, h float64) *[4]float64 { return &[4]float64{x, y, w, h} }
	for _, c := range []struct {
		name       string
		own, other *[4]float64
		note       string
	}{
		{"inside", box(100, 5000, 200, 50), nil, ""},
		{"missing here", nil, box(100, 100, 200, 50), "does not exist here"},
		{"missing everywhere", nil, nil, "does not exist here"},
		{"off the right edge", box(1280, 260, 420, 540), nil, "outside the screenshot"},
		{"above the page", box(-500, -900, 10, 10), nil, "outside the screenshot"},
		{"no area", box(10, 10, 0, 0), nil, "no area"},
		{"very tall", box(0, 0, 1280, 8000), nil, "taller than the crop"},
	} {
		out, notes := cropElement(img, c.own, c.other)
		if b := out.Bounds(); b.Dx() < 1 || b.Dy() < 1 || b.Dx() > 1280 || b.Dy() > cropMaxImageH {
			t.Errorf("%s: crop %v", c.name, b)
		}
		if got := strings.Join(notes, "; "); (c.note == "") != (got == "") || !strings.Contains(got, c.note) {
			t.Errorf("%s: notes %q, want %q", c.name, got, c.note)
		}
	}
	// Both crops show the same columns, with the element's top at one height.
	mark := func(x, y int) image.Image {
		m := image.NewRGBA(image.Rect(0, 0, 1280, 9000))
		m.Set(x, y, color.RGBA{G: 255, A: 255})
		return m
	}
	one, two := box(700, 5000, 300, 200), box(100, 5600, 500, 400)
	find := func(m image.Image) image.Point {
		for y := 0; y < m.Bounds().Dy(); y++ {
			for x := 0; x < m.Bounds().Dx(); x++ {
				if _, g, _, _ := m.At(x, y).RGBA(); g == 0xffff {
					return image.Pt(x, y)
				}
			}
		}
		return image.Pt(-1, -1)
	}
	left, _ := cropElement(mark(650, 5010), one, two)
	right, _ := cropElement(mark(650, 5610), two, one)
	if left.Bounds() != right.Bounds() || find(left) != find(right) || find(left).X < 0 {
		t.Errorf("crops not aligned: %v %v, %v %v", left.Bounds(), right.Bounds(), find(left), find(right))
	}

	// The outline surrounds the element and leaves its pixels alone.
	out, _ := cropElement(img, box(100, 5000, 200, 50), nil)
	r, _, _, a := out.At(100, out.Bounds().Dy()/2-26).RGBA()
	if r == 0 || a == 0 {
		t.Error("no outline above the element")
	}
	if r, _, _, _ := out.At(200, out.Bounds().Dy()/2).RGBA(); r != 0 {
		t.Error("the outline covers the element")
	}
}

func TestReviewIsLocalAndWritesAtOnce(t *testing.T) {
	ln, err := ListenReview(0)
	if err != nil {
		t.Fatal(err)
	}
	if host := ln.Addr().String(); !strings.HasPrefix(host, "127.0.0.1:") {
		t.Errorf("listens on %s", host)
	}
	_ = ln.Close()

	set, _, out, _ := exportFixture(t)
	path := filepath.Join(set, LabelsFileName)
	if _, err := NewReview(path, out, false, false); err == nil || !strings.Contains(err.Error(), "no model label") {
		t.Errorf("a review without model labels: %v", err)
	}
	f, err := LoadLabels(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := range f.Labels {
		f.Labels[i].Model = &ModelLabel{Label: LabelCapture, Reason: "SECRET-REASON", Model: "SECRET-MODEL", PromptSHA256: "p", Date: "2026-12-22"}
	}
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := NewReview(path, out, false, false); err == nil || !strings.Contains(err.Error(), "--blind first") {
		t.Errorf("the normal review started before the blind sample: %v", err)
	}

	do := func(h http.Handler, method, target, host, ctype, body string) *httptest.ResponseRecorder {
		q := httptest.NewRequest(method, target, strings.NewReader(body))
		q.Host = host
		if ctype != "" {
			q.Header.Set("Content-Type", ctype)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		return w
	}
	const host = "127.0.0.1:8790"
	r, err := NewReview(path, out, true, false)
	if err != nil {
		t.Fatal(err)
	}
	h := r.Handler()
	if w := do(h, "GET", "/items", "evil.example:80", "", ""); w.Code != http.StatusForbidden {
		t.Errorf("another host got %d", w.Code)
	}
	id := f.Labels[0].ID
	body := `{"id":"` + id + `","label":"bug"}`
	if w := do(h, "POST", "/decision", host, "text/plain", body); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("a form post got %d", w.Code)
	}
	if w := do(h, "POST", "/decision", host, "application/json", `{"id":"`+id+`","label":"maybe"}`); w.Code != http.StatusConflict {
		t.Errorf("an unknown category got %d", w.Code)
	}
	for i, l := range f.Labels {
		if w := do(h, "POST", "/decision", host, "application/json", `{"id":"`+l.ID+`","label":"bug"}`); w.Code != http.StatusNoContent {
			t.Fatalf("decision: %d %s", w.Code, w.Body)
		}
		saved, err := LoadLabels(path)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Labels[i].OwnerBlind == nil || saved.Labels[i].Owner != nil {
			t.Fatal("the blind decision is not on disk after the answer")
		}
	}
	for _, target := range []string{"/", "/items"} {
		w := do(h, "GET", target, host, "", "")
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "SECRET") || strings.Contains(w.Body.String(), `"model":`) {
			t.Errorf("blind %s: %d, or it shows the model's label", target, w.Code)
		}
	}
	crop := "/crops/" + r.byID[id].BaselineCrop
	if w := do(h, "GET", crop, host, "", ""); w.Code != http.StatusOK {
		t.Errorf("crop: %d", w.Code)
	}
	if w := do(h, "GET", "/crops/..%2Fpackets.jsonl", host, "", ""); w.Code != http.StatusNotFound {
		t.Errorf("a path outside the crops: %d", w.Code)
	}

	// A restart goes on where it stopped, and the normal review shows the
	// model's label and the owner's blind one.
	r, err = NewReview(path, out, false, false)
	if err != nil {
		t.Fatal(err)
	}
	h = r.Handler()
	if left, total := r.Left(); left != len(f.Labels) || total != len(f.Labels) {
		t.Errorf("%d of %d left", left, total)
	}
	if s := do(h, "GET", "/items", host, "", "").Body.String(); !strings.Contains(s, "SECRET-REASON") || !strings.Contains(s, `"ownerBlind":"bug"`) {
		t.Error("the normal review hides a label")
	}
	if w := do(h, "POST", "/decision", host, "application/json", body); w.Code != http.StatusNoContent {
		t.Fatalf("decision: %d", w.Code)
	}
	if r, err = NewReview(path, out, false, false); err != nil {
		t.Fatal(err)
	}
	if left, _ := r.Left(); left != len(f.Labels)-1 {
		t.Errorf("after a restart %d left", left)
	}
	if err := func() error { b, _ := NewReview(path, out, true, false); return b.decide(id, LabelBug) }(); err != errDecided {
		t.Errorf("a finished cause was labelled blind: %v", err)
	}
}

func TestReviewStartsWithTheDevelopmentHalf(t *testing.T) {
	set, _, out, _ := exportFixture(t)
	r, err := NewReview(filepath.Join(set, LabelsFileName), out, true, false)
	if err != nil {
		t.Fatal(err)
	}
	last := ""
	for _, id := range r.order {
		half := r.item(id).Half
		if last == SplitHeldOut && half == SplitDevelopment {
			t.Error("a development cause comes after a held-out one")
		}
		last = half
	}
}
