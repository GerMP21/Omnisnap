package triage

import (
	"slices"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Task 53: one case per consequence.

func causeNode(uid int, box [4]float64, mut func(*schema.Node)) *layoutdiff.Node {
	n := &schema.Node{T: "div", D: "block", B: box}
	if mut != nil {
		mut(n)
	}
	return &layoutdiff.Node{N: n, UID: uid}
}

func overflowNode(uid int, dx, dy float64, mode string) *layoutdiff.Node {
	o := [2]float64{dx, dy}
	return causeNode(uid, [4]float64{0, 0, 100, 20}, func(n *schema.Node) {
		n.O = &o
		n.OF = "visible/" + mode
	})
}

// overflowNodeOF sets both axes' overflow modes ("hidden/visible").
func overflowNodeOF(uid int, dx, dy float64, of string) *layoutdiff.Node {
	o := [2]float64{dx, dy}
	return causeNode(uid, [4]float64{0, 0, 100, 20}, func(n *schema.Node) {
		n.O = &o
		n.OF = of
	})
}

func TestConsequences(t *testing.T) {
	inside := causeNode(1, [4]float64{0, 0, 100, 20}, nil)
	beyond := causeNode(2, [4]float64{1250, 0, 100, 20}, nil) // 1350 > vw 1280
	truncated := causeNode(3, [4]float64{0, 0, 100, 20}, func(n *schema.Node) { n.TR = true })
	interactive := causeNode(4, [4]float64{0, 0, 100, 20}, func(n *schema.Node) { n.IA = true })

	cases := []struct {
		name string
		c    layoutdiff.Cause
		ctx  Context
		want []string
	}{
		{"presence", layoutdiff.Cause{Kinds: []string{"children-differ"}}, Context{}, []string{"presence"}},
		{"presence only-in", layoutdiff.Cause{Kinds: []string{"only-in-B"}}, Context{}, []string{"presence"}},
		{"visibility", layoutdiff.Cause{Kinds: []string{"hidden-in-B"}}, Context{}, []string{"visibility"}},
		{"structural columns", layoutdiff.Cause{Kinds: []string{"columns"}}, Context{}, []string{"structural"}},
		{"content moved", layoutdiff.Cause{Kinds: []string{"text-shifted"}}, Context{}, []string{"content-moved"}},
		{"appearance", layoutdiff.Cause{Kinds: []string{"appearance"}}, Context{}, []string{"appearance"}},
		{"intent", layoutdiff.Cause{Kinds: []string{"intent-broken"}}, Context{}, []string{"intent-broken"}},
		{"clipped", layoutdiff.Cause{Side: "B", Node: overflowNode(10, 0, 200, "hidden"), Kinds: []string{"overflow-y"}},
			Context{VWA: 1280, VWB: 1280}, []string{"clipped"}},
		{"scrollbar", layoutdiff.Cause{Side: "B", Node: overflowNode(11, 0, 200, "auto"), Kinds: []string{"overflow-y"}},
			Context{VWA: 1280, VWB: 1280}, []string{"scrollbar"}},
		{"visible overflow is soft", layoutdiff.Cause{Side: "B", Node: overflowNode(12, 0, 200, "visible"), Kinds: []string{"overflow-y"}},
			Context{VWA: 1280, VWB: 1280}, []string{"overflow"}},
		{"protrusion", layoutdiff.Cause{Side: "A", Node: inside, Other: beyond}, Context{VWA: 1280, VWB: 1280}, []string{"protrusion"}},
		{"truncation", layoutdiff.Cause{Side: "A", Node: inside, Other: truncated}, Context{VWA: 1280, VWB: 1280}, []string{"truncation"}},
		{"line count", layoutdiff.Cause{Side: "B", Node: inside, D: &layoutdiff.Delta{DLN: 2}}, Context{}, []string{"line-count"}},
		{"interactive moved", layoutdiff.Cause{Side: "A", Node: interactive, Other: inside},
			Context{D: map[int]layoutdiff.Delta{4: {DX: 5}}}, []string{"interactive-moved"}},
	}
	for _, tc := range cases {
		if tc.c.Side == "" {
			tc.c.Side = "B"
		}
		got := consequences(tc.c, tc.ctx)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: consequences = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// structural is for non-inline elements, the element itself as well as a
// children-moved parent's children (backlog B34): an inline span that moves
// 20 px is not a structural change, a block that moves 20 px is.
func TestStructuralSkipsInlineElement(t *testing.T) {
	span := causeNode(1, [4]float64{0, 0, 100, 20}, func(n *schema.Node) { n.T, n.D = "span", "inline" })
	div := causeNode(2, [4]float64{0, 0, 100, 20}, nil)
	moved := &layoutdiff.Delta{DY: 20}
	if got := consequences(layoutdiff.Cause{Side: "A", Node: span, Other: span, D: moved}, Context{VWA: 1280, VWB: 1280}); slices.Contains(got, "structural") {
		t.Errorf("inline span moved 20 px: consequences = %v, want no structural", got)
	}
	if got := consequences(layoutdiff.Cause{Side: "A", Node: div, Other: div, D: moved}, Context{VWA: 1280, VWB: 1280}); !slices.Contains(got, "structural") {
		t.Errorf("block div moved 20 px: consequences = %v, want structural", got)
	}
}

// The hard set is always Report with weight 3; a KB-expected soft consequence
// is Info and down-weighted.
func TestConsequenceTiers(t *testing.T) {
	hard := layoutdiff.Cause{Side: "B", Node: causeNode(20, [4]float64{0, 0, 10, 10}, nil), Kinds: []string{"hidden-in-B"}}
	a := tierOf(hard, nil, []string{"visibility"}, "", Context{})
	if a.Tier != schema.TierReport || a.Weight != 3 {
		t.Errorf("hard consequence: tier %v weight %v; want report/3", a.Tier, a.Weight)
	}
	soft := layoutdiff.Cause{Side: "B", Node: causeNode(21, [4]float64{0, 0, 10, 10}, nil), Kinds: []string{"text-shifted"}}
	a = tierOf(soft, nil, []string{"content-moved"}, "", Context{})
	if a.Tier != schema.TierReport || a.Weight != 2 {
		t.Errorf("soft consequence: tier %v weight %v; want report/2", a.Tier, a.Weight)
	}
	a = tierOf(soft, &KB{Expected: true}, []string{"content-moved"}, "", Context{})
	if a.Tier != schema.TierInfo || a.Weight != 1 {
		t.Errorf("KB-expected: tier %v weight %v; want info/1", a.Tier, a.Weight)
	}
}

// The image-replacement exception (Task 53): a hidden box whose content is
// pushed a whole viewport beyond it is deliberate hiding, not a cut-off. It
// is not `clipped`, and a cause whose only consequence is that hiding is Info.
func TestImageReplacementDemotion(t *testing.T) {
	ctx := Context{VWA: 1280, VWB: 1280}
	// The Mozilla social icons: the icon text sits 9 999 px to the left,
	// hidden by its box.
	replaced := layoutdiff.Cause{
		Side:  "B",
		Node:  overflowNodeOF(30, 9999, 0, "hidden/visible"),
		Kinds: []string{"overflow-x"},
	}
	got := consequences(replaced, ctx)
	if !slices.Equal(got, []string{"overflow"}) {
		t.Errorf("image replacement: consequences = %v, want [overflow]", got)
	}
	a := tierOf(replaced, nil, got, "", ctx)
	if a.Tier != schema.TierInfo || a.Weight != 1 {
		t.Errorf("image replacement: tier %v weight %v; want info/1", a.Tier, a.Weight)
	}

	// The near miss: the same hidden box, but the content is only just
	// beyond the viewport — that is a cut-off, and it stays Report.
	cut := layoutdiff.Cause{
		Side:  "B",
		Node:  overflowNodeOF(31, 1279, 0, "hidden/visible"),
		Kinds: []string{"overflow-x"},
	}
	got = consequences(cut, ctx)
	if !slices.Equal(got, []string{"clipped"}) {
		t.Errorf("near miss: consequences = %v, want [clipped]", got)
	}
	a = tierOf(cut, nil, got, "", ctx)
	if a.Tier != schema.TierReport || a.Weight != 3 {
		t.Errorf("near miss: tier %v weight %v; want report/3", a.Tier, a.Weight)
	}

	// Something else changed too: the hiding is not the whole cause, so it
	// stays Report.
	mixed := layoutdiff.Cause{
		Side:  "B",
		Node:  overflowNodeOF(32, 9999, 0, "hidden/visible"),
		Kinds: []string{"overflow-x", "columns"},
	}
	got = consequences(mixed, ctx)
	a = tierOf(mixed, nil, got, "", ctx)
	if a.Tier != schema.TierReport {
		t.Errorf("mixed cause: tier %v; want report", a.Tier)
	}

	// A hard consequence is never demoted, whatever else is true.
	hard := layoutdiff.Cause{
		Side:  "B",
		Node:  overflowNodeOF(33, 9999, 0, "hidden/visible"),
		Kinds: []string{"overflow-x", "hidden-in-B"},
	}
	got = consequences(hard, ctx)
	a = tierOf(hard, nil, got, "", ctx)
	if a.Tier != schema.TierReport {
		t.Errorf("hard consequence: tier %v; want report", a.Tier)
	}
}

// WebKit measures no overflow under a tight line-height where the others do:
// overflow-y and nothing else, on an unchanged box, is Info. Whatever else
// changed, or a box that clips or scrolls, keeps the cause in Report.
func TestVerticalOverflowAloneDemotion(t *testing.T) {
	ctx := Context{VWA: 1280, VWB: 1280}
	for _, tc := range []struct {
		name  string
		mode  string
		kinds []string
		d     *layoutdiff.Delta
		want  schema.Tier
	}{
		{"alone", "visible/visible", []string{"overflow-y"}, &layoutdiff.Delta{Ovf: "y"}, schema.TierInfo},
		{"horizontal", "visible/visible", []string{"overflow-x"}, &layoutdiff.Delta{Ovf: "x"}, schema.TierReport},
		{"with a wrap", "visible/visible", []string{"wrap", "overflow-y"}, &layoutdiff.Delta{Ovf: "y", DLN: 1}, schema.TierReport},
		{"another size", "visible/visible", []string{"overflow-y"}, &layoutdiff.Delta{Ovf: "y", DH: 4}, schema.TierReport},
		{"another place", "visible/visible", []string{"overflow-y"}, &layoutdiff.Delta{Ovf: "y", DY: 4}, schema.TierReport},
		{"clipped", "visible/hidden", []string{"overflow-y"}, &layoutdiff.Delta{Ovf: "y"}, schema.TierReport},
		{"scrollbar", "visible/auto", []string{"overflow-y"}, &layoutdiff.Delta{Ovf: "y"}, schema.TierReport},
		{"no delta", "visible/visible", []string{"overflow-y"}, nil, schema.TierReport},
	} {
		dx, dy := 0.0, 7.0
		if tc.name == "horizontal" {
			dx, dy = 7, 0
		}
		c := layoutdiff.Cause{Side: "A", Node: overflowNodeOF(50, dx, dy, tc.mode), Other: overflowNodeOF(51, 0, 0, tc.mode), Kinds: tc.kinds, D: tc.d}
		if a := tierOf(c, nil, consequences(c, ctx), "layout", ctx); a.Tier != tc.want {
			t.Errorf("%s: tier %v; want %v", tc.name, a.Tier, tc.want)
		}
	}
}

// A media box whose only difference is how it is drawn, removed by the
// line-height probe, is the engines' own line-box metrics: Info, low weight.
// It was 4414 of the 6142 Report causes on the 457-site crawl (Task 76).
func TestLineHeightOnMediaDemotion(t *testing.T) {
	ctx := Context{VWA: 1280, VWB: 1280}
	box := [4]float64{379.5, 3671.5, 20, 56}
	media := func(tag string) layoutdiff.Cause {
		return layoutdiff.Cause{Side: "B", Kinds: []string{"appearance"},
			Node: causeNode(40, box, func(n *schema.Node) { n.T = tag })}
	}
	svg := media("svg")
	if a := tierOf(svg, nil, []string{"appearance"}, "lh", ctx); a.Tier != schema.TierInfo || a.Weight != 1 {
		t.Errorf("line-height on an svg: tier %v weight %v; want info/1", a.Tier, a.Weight)
	}
	// The probe did not blame the line box: the rule does not fire.
	if a := tierOf(svg, nil, []string{"appearance"}, "font", ctx); a.Tier != schema.TierReport {
		t.Errorf("font mechanism: tier %v; want report", a.Tier)
	}
	// Not a media element: an appearance change on a div is somebody's box.
	if a := tierOf(media("div"), nil, []string{"appearance"}, "lh", ctx); a.Tier != schema.TierReport {
		t.Errorf("a div: tier %v; want report", a.Tier)
	}
	// A second kind or consequence means more than the drawing changed.
	mixed := media("img")
	mixed.Kinds = []string{"appearance", "width"}
	if a := tierOf(mixed, nil, []string{"appearance"}, "lh", ctx); a.Tier != schema.TierReport {
		t.Errorf("appearance+width: tier %v; want report", a.Tier)
	}
	if a := tierOf(media("img"), nil, []string{"appearance", "clipped"}, "lh", ctx); a.Tier != schema.TierReport {
		t.Errorf("appearance+clipped: tier %v; want report", a.Tier)
	}
	// The same shape drawn in another colour is the engine's drawing, not
	// what was loaded or when (backlog B28): it stays in Report.
	img := media("img")
	recolored := ctx
	recolored.Recolored = map[int]bool{img.Node.UID: true}
	if a := tierOf(img, nil, []string{"appearance"}, "lh", recolored); a.Tier != schema.TierReport {
		t.Errorf("recoloured img: tier %v; want report", a.Tier)
	}
	if a := tierOf(img, nil, []string{"appearance"}, "lh", ctx); a.Tier != schema.TierInfo {
		t.Errorf("img not recoloured: tier %v; want info", a.Tier)
	}
}
