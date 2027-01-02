package bench

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// item is a list item with its own text, so the tree match can tell items
// apart by their text hash.
func item(s string, y float64) schema.Node {
	return schema.Node{T: "li", B: [4]float64{0, y, 100, 20}, D: "list-item",
		Text: &schema.Text{TX: s, TH: "h-" + s, LN: 1, TW: 50}}
}

// list is a capture of html > body > ul > the items.
func list(items ...schema.Node) *schema.Capture {
	ul := schema.Node{T: "ul", B: [4]float64{0, 0, 100, 100}, D: "block", K: items}
	body := schema.Node{T: "body", B: [4]float64{0, 0, 100, 100}, D: "block", K: []schema.Node{ul}}
	return &schema.Capture{
		Meta: schema.Meta{VW: 1280, VH: 800, CW: 1280, DocW: 100, DocH: 100, Nodes: 3 + len(items)},
		Root: schema.Node{T: "html", B: [4]float64{0, 0, 100, 100}, D: "block", K: []schema.Node{body}},
	}
}

func onNode(sel string, side string, uid int) pipeline.FindingsCause {
	c := cause(sel, sel, schema.TierReport)
	c.Side, c.Node = side, &uid
	return c
}

func caps(c *schema.Capture) map[string]Captures {
	return map[string]Captures{"firefox": {BaselineEngine: "chrome", A: c, B: c}}
}

// uids in list("one", "two", "three"): html 0, body 1, ul 2, items 3, 4, 5.
func TestUnstableCauseOnOneElement(t *testing.T) {
	c := list(item("one", 0), item("two", 20), item("three", 40))
	run1 := []PairRun{{Engine: "firefox", Causes: []pipeline.FindingsCause{onNode("li:nth-of-type(2)", "B", 4)}}}
	run2 := []PairRun{{Engine: "firefox", Causes: []pipeline.FindingsCause{
		onNode("li:nth-of-type(2)", "B", 4), onNode("li:nth-of-type(3)", "B", 5)}}}
	changes := Unstable([][]PairRun{run1, run2}, []map[string]Captures{caps(c), caps(c)})
	if len(changes) != 1 || changes[0].Change != "appeared" || changes[0].Run != 2 ||
		changes[0].Cause != "size@li:nth-of-type(3) (side B)" {
		t.Fatalf("changes %+v; want the third item's cause, appeared in run 2", changes)
	}
}

// The same element under another :nth-of-type, because a sibling came first
// in run 2, is the same cause: the runs are stable.
func TestStableWhenTheSelectorMoves(t *testing.T) {
	c1 := list(item("one", 0), item("two", 20), item("three", 40))
	c2 := list(item("new", 0), item("one", 20), item("two", 40), item("three", 60))
	run1 := []PairRun{{Engine: "firefox", Causes: []pipeline.FindingsCause{onNode("li:nth-of-type(2)", "B", 4)}}}
	run2 := []PairRun{{Engine: "firefox", Causes: []pipeline.FindingsCause{onNode("li:nth-of-type(3)", "B", 5)}}}
	if changes := Unstable([][]PairRun{run1, run2}, []map[string]Captures{caps(c1), caps(c2)}); len(changes) != 0 {
		t.Fatalf("changes %+v; want none", changes)
	}
	// And a cause on the new item, which has no partner in run 1, differs.
	run2[0].Causes = []pipeline.FindingsCause{onNode("li:nth-of-type(1)", "B", 3)}
	changes := Unstable([][]PairRun{run1, run2}, []map[string]Captures{caps(c1), caps(c2)})
	if len(changes) != 2 {
		t.Fatalf("changes %+v; want one appeared and one disappeared", changes)
	}
}

func TestUnstableNeedsTwoRuns(t *testing.T) {
	if Unstable([][]PairRun{{}}, nil) != nil {
		t.Fatal("one run has no changes to report")
	}
}
