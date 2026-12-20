package evidence

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Change make-findings-deterministic (backlog B47): the dominant font on a
// tie is the one met first in document order, on every run.
func TestDominantLineHeightKeyTieGoesToTheFirstInDocumentOrder(t *testing.T) {
	para := func(y float64, ff string) schema.Node {
		return schema.Node{T: "p", B: [4]float64{0, y, 600, 20}, D: "block",
			Text: &schema.Text{TX: "x", LN: 1, TW: 100, LH: schema.LineHeight{PX: 20}, FS: 16, FF: ff, FW: "400"}}
	}
	root := schema.Node{T: "html", B: [4]float64{0, 0, 1280, 800}, D: "block", K: []schema.Node{
		{T: "div", B: [4]float64{0, 0, 600, 60}, D: "block", K: []schema.Node{para(0, "Serif A"), para(30, "Sans B")}},
	}}
	tr := layoutdiff.Prep(&schema.Capture{Meta: schema.Meta{VW: 1280, VH: 800, CW: 1280, DPR: 1}, Root: root}, "chrome")
	var div *layoutdiff.Node
	for _, n := range tr.All {
		if n.N.T == "div" {
			div = n
		}
	}
	first := dominantLineHeightKey(div)
	if first == "" || first[len(first)-len("Serif A"):] != "Serif A" {
		t.Fatalf("dominant %q; want the first paragraph's Serif A", first)
	}
	for run := 1; run < 50; run++ {
		if got := dominantLineHeightKey(div); got != first {
			t.Fatalf("run %d: %q, want %q", run, got, first)
		}
	}
}
