package layoutdiff

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Change dedupe-shadow-tree-output (backlog B15): elements inside one open
// shadow tree share their host's selector, so a list of selectors names it
// once.

// inShadow marks v as a child of an open shadow root.
func inShadow(v schema.Node) schema.Node {
	v.SR = true
	return v
}

// cardPage is <main><my-card id=card>#shadow-root <div><p/></div> <div><p/></div></my-card></main>
// with the paragraphs pw wide and the divs' horizontal overflow ox.
func cardPage(pw float64, ox *[2]float64, engine string) *Tree {
	box := func(y float64) schema.Node {
		d := inShadow(n("div", 0, y, 300, 40, n("p", 0, y, pw, 20)))
		d.O = ox
		return d
	}
	return Prep(capTree(n("html", 0, 0, 1280, 800, n("body", 0, 0, 1280, 800,
		n("main", 0, 0, 1280, 200, nid("my-card", "card", 0, 0, 300, 100, box(0), box(50))))), 1280, 800), engine)
}

func TestTopMaskedNamesASharedSelectorOnce(t *testing.T) {
	tr := cardPage(200, nil, "chrome")
	mask := map[int]bool{}
	for _, x := range tr.All {
		if x.N.T == "div" {
			mask[x.UID] = true
		}
	}
	sels, boxes := topMasked(tr, mask)
	if len(sels) != 1 || sels[0] != "my-card#card" {
		t.Errorf("selectors %q; want [\"my-card#card\"] once", sels)
	}
	if len(boxes) != 2 {
		t.Errorf("%d boxes; want one per masked element (2)", len(boxes))
	}
}

func TestSymptomsOncePerSelectorAndKind(t *testing.T) {
	a := cardPage(200, nil, "chrome")
	b := cardPage(260, &[2]float64{60, 0}, "firefox")
	res := Analyze(a, b, MatchTrees(a, b), nil, nil)
	got := 0
	for _, s := range res.Symptoms {
		if s.Kind == "overflow-x" {
			got++
			if s.Selector != "my-card#card" {
				t.Errorf("overflow-x symptom at %q; want the host my-card#card", s.Selector)
			}
		}
	}
	if got != 1 {
		t.Errorf("%d overflow-x symptoms (%+v); want 1", got, res.Symptoms)
	}
}

func TestAddSymptomKeepsDistinctPairs(t *testing.T) {
	var a Analysis
	for _, s := range []Symptom{{"x", "overflow-x"}, {"x", "overflow-x"}, {"x", "overflow-y"}, {"y", "overflow-x"}} {
		a.addSymptom(s)
	}
	if len(a.Symptoms) != 3 {
		t.Errorf("symptoms %+v; want 3 distinct (selector, kind) pairs", a.Symptoms)
	}
}
