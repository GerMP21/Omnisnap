//go:build e2e

package e2e

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Backlog B13 (change fix-selector-and-triage-noise): with several engines of
// one family in a job, design intent counted each one as an opinion, and an
// eight-engine job flooded 28-table-layout with intent-size causes (24 against
// a budget of 3). The eight engines are made from the goldens: Chrome's
// captures stand for Brave, Chromium and Edge, Firefox's for Firefox ESR, and
// WebKit's for WebKitGTK and WPE. Before the fix: 25 causes, 24 of them
// intent-size Report causes on the table's cells.
func TestIntentCountsEachFamilyOnce(t *testing.T) {
	const slug = "28-table-layout"
	third := func(engine, golden string) pipeline.ThirdCapture {
		return pipeline.ThirdCapture{Engine: engine, Family: discovery.FamilyOf(engine),
			A: loadGolden(t, slug, golden+"-a.json"), B: loadGolden(t, slug, golden+"-b.json")}
	}
	in := pipeline.Inputs{
		SlugBase: slug, BaselineEngine: "chrome", Engine: "firefox",
		BaselineFamily: schema.FamilyBlink, EngineFamily: schema.FamilyGecko,
		A:  loadGolden(t, slug, "chrome-a.json"),
		A2: loadGolden(t, slug, "chrome-b.json"),
		B:  loadGolden(t, slug, "firefox-a.json"),
		B2: loadGolden(t, slug, "firefox-b.json"),
		Thirds: []pipeline.ThirdCapture{
			third("brave", "chrome"), third("chromium", "chrome"), third("edge", "chrome"),
			third("firefox-esr", "firefox"),
			third("webkitgtk", "webkit"), third("wpe", "webkit"),
		},
		EvidenceA: goldenEvidence(t, slug, "chrome", false), EvidenceB: goldenEvidence(t, slug, "firefox", false),
	}
	pair := pipeline.Run(in)
	t.Logf("%d causes, %d intent violations: %v", len(pair.Causes), len(pair.Intent), selectors(pair.Causes))
	if len(pair.Causes) > 3 {
		t.Errorf("%s with eight engines: %d causes; budget 3", slug, len(pair.Causes))
	}
	if !hit(pair.Causes, []string{"target"}) {
		t.Errorf("no Report cause at #target: %v", selectors(pair.Causes))
	}
	for _, c := range pair.Causes {
		if c.Tier == schema.TierReport && len(c.Kinds) == 1 && c.Kinds[0] == "intent-size" {
			t.Logf("intent-size Report cause %s", c.Selector)
		}
	}
}
