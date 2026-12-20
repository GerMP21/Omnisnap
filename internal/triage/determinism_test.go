package triage

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Change make-findings-deterministic (backlog B47): ties pick the candidate
// met first in document order, on every run.

// tiedTypography is a div with two paragraphs of one line each, set in
// different typography, so neither outweighs the other.
func tiedTypography() *layoutdiff.Node {
	para := func(y float64, lh float64, ff string) schema.Node {
		return schema.Node{T: "p", B: [4]float64{0, y, 600, 20}, D: "block",
			Text: &schema.Text{TX: "x", LN: 1, TW: 100, LH: schema.LineHeight{PX: lh}, FS: 16, FF: ff, FW: "400"}}
	}
	root := schema.Node{T: "html", B: [4]float64{0, 0, 1280, 800}, D: "block", K: []schema.Node{
		{T: "body", B: [4]float64{0, 0, 1280, 800}, D: "block", K: []schema.Node{
			{T: "div", B: [4]float64{0, 0, 600, 60}, D: "block", K: []schema.Node{para(0, 24, "Serif A"), para(30, 18, "Sans B")}},
		}},
	}}
	tr := layoutdiff.Prep(&schema.Capture{Meta: schema.Meta{VW: 1280, VH: 800, CW: 1280, DPR: 1}, Root: root}, "chrome")
	for _, n := range tr.All {
		if n.N.T == "div" {
			return n
		}
	}
	panic("no div")
}

func TestDominantTypeTieGoesToTheFirstInDocumentOrder(t *testing.T) {
	div := tiedTypography()
	for run := 0; run < 50; run++ {
		lh, _, ff, _, ok := dominantType(div)
		if !ok || ff != "Serif A" || lh.PX != 24 {
			t.Fatalf("run %d: dominant %v %q; want the first paragraph's 24px Serif A", run, lh, ff)
		}
	}
}
