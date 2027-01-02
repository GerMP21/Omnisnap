package triage

import (
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

func contentNode(hidden bool, hashes ...string) *layoutdiff.Node {
	n := &layoutdiff.Node{N: &schema.Node{T: "div", B: [4]float64{0, 0, 100, 100}}}
	for i, h := range hashes {
		n.Kids = append(n.Kids, &layoutdiff.Node{UID: i + 1, Parent: n,
			N: &schema.Node{T: "p", Hid: schema.Flag(hidden), Text: &schema.Text{TX: h, TH: h}}})
	}
	return n
}

// Backlog B57: the rules the owner approved on 2026-12-28.
func TestCausesThatAreNotLayout(t *testing.T) {
	hid := func(n *layoutdiff.Node) *layoutdiff.Node { n.N.Hid = true; return n }
	withHidden := func(shown, hidden string) *layoutdiff.Node {
		n := contentNode(false, shown)
		n.Kids = append(n.Kids, contentNode(true, hidden).Kids...)
		return n
	}
	height := []string{"height"}
	for _, tc := range []struct {
		name  string
		a, b  *layoutdiff.Node
		kinds []string
		ctx   Context
		why   string // "": the cause stays in Report
	}{
		{"another headline", contentNode(false, "one"), contentNode(false, "two"), height, Context{}, "different text"},
		{"the same text", contentNode(false, "one"), contentNode(false, "one"), height, Context{}, ""},
		{"the same texts in another order", contentNode(false, "one", "two"), contentNode(false, "two", "one"), height, Context{}, ""},
		{"a text only one side has", contentNode(false, "one", "two"), contentNode(false, "one"), height, Context{}, ""},
		{"a text the other side hides", contentNode(false, "one"), withHidden("two", "one"), height, Context{}, ""},
		{"hidden in both", hid(contentNode(true, "one")), hid(contentNode(true, "one")), height, Context{}, "hidden in both"},
		{"hidden in one", hid(contentNode(true, "one")), contentNode(false, "one"), height, Context{}, ""},
		{"displaced", contentNode(false, "one"), contentNode(false, "one"), []string{"appearance"}, Context{Displaced: map[int]int{0: -50}}, "moved 50 px"},
		{"displaced, and its height differs", contentNode(false, "one"), contentNode(false, "one"), []string{"appearance", "height"}, Context{Displaced: map[int]int{0: 50}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cons := []string{"structural"}
			if slices.Contains(tc.kinds, "appearance") {
				cons = []string{"appearance"}
			}
			for _, side := range []string{"A", "B"} {
				c := layoutdiff.Cause{Side: side, Node: tc.a, Other: tc.b, Kinds: tc.kinds}
				if side == "B" {
					c.Node, c.Other = tc.b, tc.a
				}
				got := tierOf(c, nil, cons, "", tc.ctx)
				want := schema.TierInfo
				if tc.why == "" {
					want = schema.TierReport
				}
				if got.Tier != want || !strings.Contains(got.NotLayout, tc.why) || tc.why == "" && got.NotLayout != "" {
					t.Errorf("side %s: %s, %q; want %s, %q", side, got.Tier, got.NotLayout, want, tc.why)
				}
				for k := range hard {
					if got := tierOf(c, nil, append([]string{k}, cons...), "", tc.ctx); got.Tier != schema.TierReport || got.NotLayout != "" {
						t.Errorf("side %s with %s: %s, %q; a hard consequence stays in Report", side, k, got.Tier, got.NotLayout)
					}
				}
			}
		})
	}
}

// The title says why, and the cause is not grouped with the same difference
// on an element whose text is the same.
func TestTheTitleSaysWhyItIsNotLayout(t *testing.T) {
	page := func(first string, h float64) *layoutdiff.Tree {
		root := schema.Node{T: "body", B: [4]float64{0, 0, 1000, 2000}}
		for i, th := range []string{first, "same"} {
			root.K = append(root.K, schema.Node{T: "p", B: [4]float64{0, float64(i * 500), 300, h},
				Text: &schema.Text{TX: th, TH: th, LN: int(h / 20)}})
		}
		return layoutdiff.Prep(&schema.Capture{Root: root, Meta: schema.Meta{VW: 1000}}, "")
	}
	A, B := page("one", 40), page("two", 80)
	d := layoutdiff.Delta{DH: 40, DLN: 2, Any: true}
	res := &layoutdiff.Analysis{D: map[int]layoutdiff.Delta{1: d, 2: d}}
	for i := 1; i <= 2; i++ {
		res.Causes = append(res.Causes, layoutdiff.Cause{Side: "A", Node: A.All[i], Other: B.All[i], Kinds: []string{"wrap"}, D: &d})
	}
	got := map[schema.Tier]string{}
	for _, c := range Build(res, A, B, "p", "firefox", Options{}) {
		got[c.Tier] = c.Title
	}
	if len(got) != 2 || !strings.HasSuffix(got[schema.TierInfo], "(the engines show different text)") || strings.Contains(got[schema.TierReport], "(") {
		t.Errorf("titles by tier: %v", got)
	}
}
