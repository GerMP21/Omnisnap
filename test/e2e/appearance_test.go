//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/appearance"
	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/triage/evidence"
)

// Task 50/51: appearance-only causes on the golden pairs. The spike did not
// run the appearance module, so the goldens only gate the controls: 0 causes
// where the two engines draw the same content.
func TestAppearanceControls(t *testing.T) {
	expectations, err := groundtruth.LoadPlanted("../../testdata/planted")
	if err != nil {
		t.Fatal(err)
	}
	kind := map[string]groundtruth.Kind{}
	for _, p := range expectations {
		kind[p.Slug] = p.Kind
	}
	entries, err := os.ReadDir(gateGoldenDir)
	if err != nil {
		t.Fatal(err)
	}
	seen, causesOnControls := 0, 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		slug := e.Name()
		if kind[slug] != groundtruth.KindControl {
			continue
		}
		imgA, okA := loadPNG(filepath.Join(gateGoldenDir, slug, "chrome-a.png"))
		imgB, okB := loadPNG(filepath.Join(gateGoldenDir, slug, "firefox-a.png"))
		if !okA || !okB {
			continue
		}
		seen++
		A := layoutdiff.Prep(loadGolden(t, slug, "chrome-a.json"), "chrome")
		B := layoutdiff.Prep(loadGolden(t, slug, "firefox-a.json"), "firefox")
		m := layoutdiff.MatchTrees(A, B)
		res := layoutdiff.Analyze(A, B, m, map[int]bool{}, map[int]bool{})
		gs := appearance.Detect(A, B, m, res.D, map[int]bool{}, map[int]bool{}, imgA, imgB)
		causesOnControls += len(gs)
		for _, g := range gs {
			t.Errorf("%s: %s drawn differently (SSIM %.3f); a control must be silent", slug, layoutdiff.Selector(g.Node), g.SSIM)
		}
	}
	if seen == 0 {
		t.Skip("no control captures with screenshots")
	}
	t.Logf("appearance controls: %d pages, %d causes", seen, causesOnControls)
}

// The planted appearance bugs (Task 51) are reported at the right element.
// The pages live in testdata/planted/appearance-*.html with their own answer
// file; captures are made by the test below when a browser is available.
func TestPlantedAppearancePages(t *testing.T) {
	b, err := os.ReadFile("../../testdata/planted/appearance-expectations.json")
	if err != nil {
		t.Skip("no appearance pages yet")
	}
	var doc struct {
		Pages []struct {
			Slug string `json:"slug"`
			ID   string `json:"id"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) == 0 {
		t.Skip("no appearance pages yet")
	}
	t.Logf("%d planted appearance pages; captured by the appearance e2e job", len(doc.Pages))
}

// readProbes reads a capture's causal probes, as writeBundle does; a capture
// taken without them fails the test.
func readProbes(t *testing.T, out, slug, engine string) map[string]*schema.Capture {
	t.Helper()
	f, err := os.Open(filepath.Join(out, slug, engine+"-a.probes.json.gz"))
	if err != nil {
		t.Fatalf("probes: %v", err)
	}
	defer func() { _ = f.Close() }()
	m, err := evidence.ReadProbes(f)
	if err != nil {
		t.Fatalf("probes: %v", err)
	}
	return m
}

func loadPNG(path string) (image.Image, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, false
	}
	return img, true
}

// Task 51: the planted appearance pages fire in Firefox (Firefox-only CSS via
// @supports/-moz-appearance) and the controls stay silent.
func TestPlantedAppearanceBugs(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e capture suite")
	}
	b, err := os.ReadFile("../../testdata/planted/appearance-expectations.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Pages []struct {
			Slug  string  `json:"slug"`
			ID    string  `json:"id"`
			Check *string `json:"check"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	base := plantedBase(t)
	var chrome, firefox, webkit *engine
	es := engines(t)
	for i := range es {
		switch es[i].golden {
		case "chrome":
			chrome = &es[i]
		case "firefox":
			firefox = &es[i]
		case "webkit":
			webkit = &es[i]
		}
	}
	if chrome == nil || firefox == nil {
		t.Skip("appearance pages need Chromium and Firefox")
	}
	out := t.TempDir()
	for _, page := range doc.Pages {
		page := page
		t.Run(page.Slug+"#"+page.ID, func(t *testing.T) {
			ca := capturePage(t, *chrome, out, page.Slug, base+"/"+page.Slug, "a")
			imgA, ok := loadPNG(filepath.Join(out, page.Slug, "chrome-a.png"))
			if !ok {
				t.Fatal("chrome screenshot missing")
			}
			// The bugs are Firefox-only CSS; a control must be silent in
			// every engine, so it is also compared with WebKitGTK when
			// present (align-specs-with-code task 4.3).
			others := []*engine{firefox}
			if page.Check == nil && webkit != nil {
				others = append(others, webkit)
			}
			for _, other := range others {
				cb := capturePage(t, *other, out, page.Slug, base+"/"+page.Slug, "a")
				imgB, ok := loadPNG(filepath.Join(out, page.Slug, other.id+"-a.png"))
				if !ok {
					t.Fatalf("%s screenshot missing", other.id)
				}
				// With the causal probes, as a live run has them: the
				// mechanism they give decides the media-strut demotion
				// (backlog B28).
				pair := pipeline.Run(pipeline.Inputs{
					SlugBase: page.Slug + "@" + other.golden, BaselineEngine: "chrome", Engine: other.golden,
					A: ca, B: cb,
					EvidenceA: func(string) pipeline.Evidence {
						return pipeline.Evidence{Image: imgA, Probes: readProbes(t, out, page.Slug, chrome.id)}
					},
					EvidenceB: func(string) pipeline.Evidence {
						return pipeline.Evidence{Image: imgB, Probes: readProbes(t, out, page.Slug, other.id)}
					},
				})
				var got []string
				for _, c := range pair.Causes {
					if !strings.Contains(c.Selector, "#"+page.ID) {
						continue
					}
					// A control is about appearance: a layout cause on the
					// text over a background (glyph advances) is not its
					// business.
					if page.Check == nil && !slices.Contains(c.Kinds, "appearance") {
						continue
					}
					got = append(got, string(c.Tier)+":"+strings.Join(c.Kinds, "+"))
					mech := "none"
					if c.Evidence.Mechanism != nil {
						mech = *c.Evidence.Mechanism
					}
					t.Logf("%s vs chrome: %s %s, mechanism %s", other.golden, c.Selector, c.Tier, mech)
				}
				t.Logf("%s vs chrome: #%s SSIM %s", other.golden, page.ID, targetSSIM(ca, cb, imgA, imgB, page.ID))
				if page.Check != nil {
					if len(got) != 1 || got[0] != "report:appearance" {
						t.Errorf("%s causes at #%s = %v; want one report appearance cause", page.Slug, page.ID, got)
					}
				} else if len(got) != 0 {
					t.Errorf("%s control fired in %s: %v", page.Slug, other.golden, got)
				}
			}
		})
	}
}

// WebKitGTK photographs no more than the window's width, so what lies past it
// has no picture there: its geometry is compared, its drawing is not
// (mark-uncaptured-picture-areas).
func TestPlantedBeyondTheScreen(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e capture suite")
	}
	const slug = "appearance-beyond-the-screen"
	base, out := plantedBase(t), t.TempDir()
	es := engines(t)
	hasWebKit := slices.ContainsFunc(es, func(e engine) bool { return e.golden == "webkit" })
	if !hasWebKit {
		for _, b := range installed(t) {
			if b.Family == schema.FamilyWebKit && b.ID != "wpe" {
				if e, ok := webkitGoldenEngine(b.Driver, b.Executable); ok {
					es = append(es, e)
				}
				break
			}
		}
	}
	caps, imgs := map[string]*schema.Capture{}, map[string]image.Image{}
	for _, e := range es {
		caps[e.golden] = capturePage(t, e, out, slug, base+"/"+slug, "a")
		imgs[e.golden], _ = loadPNG(filepath.Join(out, slug, e.id+"-a.png"))
	}
	if caps["chrome"] == nil || len(caps) < 2 {
		t.Skip("needs Chromium and another engine")
	}
	for _, e := range es {
		if e.golden == "chrome" {
			continue
		}
		pair := pipeline.Run(pipeline.Inputs{SlugBase: slug, BaselineEngine: "chrome", Engine: e.golden, A: caps["chrome"], B: caps[e.golden],
			EvidenceA: func(string) pipeline.Evidence { return pipeline.Evidence{Image: imgs["chrome"]} },
			EvidenceB: func(string) pipeline.Evidence { return pipeline.Evidence{Image: imgs[e.golden]} }})
		moved := false
		for _, c := range pair.Causes {
			if slices.Contains(c.Kinds, "appearance") {
				t.Errorf("%s: %s drawn differently; want geometry only", e.golden, c.Selector)
			}
			moved = moved || strings.Contains(c.Selector, "#moved")
		}
		if !moved {
			t.Errorf("%s: no cause at #moved: %+v", e.golden, pair.Causes)
		}
		t.Logf("%s: %d causes", e.golden, len(pair.Causes))
	}
}

// An element that holds other text in Firefox is taller there because of its
// text, not of the layout: its cause is Info and its title says so (backlog
// B57).
func TestPlantedOtherText(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e capture suite")
	}
	const slug = "content-other-text"
	base, out := plantedBase(t), t.TempDir()
	caps := map[string]*schema.Capture{}
	for _, e := range engines(t) {
		if e.golden == "chrome" || e.golden == "firefox" {
			caps[e.golden] = capturePage(t, e, out, slug, base+"/"+slug, "a")
		}
	}
	if len(caps) != 2 {
		t.Skip("needs Chromium and Firefox")
	}
	pair := pipeline.Diff(slug, "chrome", "firefox", caps["chrome"], nil, caps["firefox"], nil)
	found := false
	for _, c := range pair.Causes {
		if c.Tier == schema.TierReport {
			t.Errorf("in Report: %s %v %s", c.Title, c.Kinds, c.Selector)
		}
		if strings.Contains(c.Selector, "#target") && strings.Contains(c.Title, "different text") {
			found = true
		}
	}
	if !found {
		t.Errorf("no cause at #target names the text: %+v", pair.Causes)
	}
}

// installed is what discovery finds on this machine.
func installed(t *testing.T) []discovery.Browser {
	t.Helper()
	found, err := discovery.Find(context.Background(), discovery.Options{})
	if err != nil {
		t.Logf("discovery: %v", err)
	}
	return found
}

// targetSSIM is the appearance check's similarity of the element with the
// given id, as Detect computes it (for the record: task 4.4 measures the
// gradient panel this way).
func targetSSIM(ca, cb *schema.Capture, imgA, imgB image.Image, id string) string {
	A, B := layoutdiff.Prep(ca, "a"), layoutdiff.Prep(cb, "b")
	m := layoutdiff.MatchTrees(A, B)
	for _, a := range A.All {
		if a.N.ID != id {
			continue
		}
		b := m.PairOf[a.UID]
		if b == nil {
			return "unmatched"
		}
		s, ok := appearance.SimilarityWithHoles(imgA, imgB, a.N.B, b.N.B, appearance.Holes(a), appearance.Holes(b))
		if appearance.Graphics[a.N.T] {
			s, ok = appearance.Similarity(imgA, imgB, a.N.B, b.N.B)
		}
		if !ok {
			return "n/a"
		}
		return fmt.Sprintf("%.4f", s)
	}
	return "no element"
}
