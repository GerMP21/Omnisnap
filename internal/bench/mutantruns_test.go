package bench

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// numberedPage is a page whose nodes are numbered by how many of them its
// banner has, which comes before everything else.
func numberedPage(engine string, banners int, change func(id string, n *schema.Node) (keep bool)) *schema.Capture {
	root := schema.Node{T: "body", D: "block", B: [4]float64{0, 0, 1280, 1000}}
	nodes := 1
	if banners > 0 {
		ads := schema.Node{T: "aside", D: "block", B: [4]float64{0, 900, 600, 40}}
		for i := range banners - 1 {
			ads.K = append(ads.K, schema.Node{T: "span", D: "block", B: [4]float64{float64(i) * 50, 900, 40, 40}})
		}
		root.K, nodes = append(root.K, ads), nodes+banners
	}
	for i := range 20 {
		n := schema.Node{T: "div", ID: fmt.Sprintf("item%d", i), D: "block", B: [4]float64{0, float64(i) * 45, 600, 40}}
		if change != nil && !change(n.ID, &n) {
			root.MutP = true
			continue
		}
		root.K, nodes = append(root.K, n), nodes+1
	}
	c := &schema.Capture{Root: root}
	c.Meta.Engine, c.Meta.Nodes = engine, nodes
	c.Meta.DocW, c.Meta.DocH = 1280, 1000
	return c
}

func scoreNumbered(t *testing.T, clean map[string]*schema.Capture, mutated *schema.Capture) (causes, positives []string) {
	t.Helper()
	dir := t.TempDir()
	for name, c := range clean {
		writeJSON(t, filepath.Join(dir, name+".json"), c)
	}
	mutated.Meta.Mutation = &schema.Mutation{Op: "hide", Engine: "firefox"}
	label, err := groundtruth.LabelMutant(clean["firefox-a"], mutated, nil)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewMutantScorer(dir, "p")
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.Score("firefox", filepath.Join(dir, "p~firefox~0"), mutated, label)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Pair.Causes {
		name := fmt.Sprintf("%s %s %v", c.Side, c.Selector, c.Kinds)
		causes = append(causes, name)
		if slices.Contains(v.Positives, c.ID) {
			positives = append(positives, name)
		}
	}
	return causes, positives
}

// settle-mutants-like-captures: the hidden element's cause names a node of the
// baseline's run b, which was the one compared.
func TestACauseIsLookedUpInTheComparedBaselineRun(t *testing.T) {
	hide := func(id string, _ *schema.Node) bool { return id != "item3" }
	causes, positives := scoreNumbered(t, map[string]*schema.Capture{
		"chrome-a": numberedPage("chrome", 3, nil), "chrome-b": numberedPage("chrome", 0, nil),
		"firefox-a": numberedPage("firefox", 0, nil), "firefox-b": numberedPage("firefox", 0, nil),
	}, numberedPage("firefox", 0, hide))
	if want := []string{"A div#item3 [only-in-chrome]"}; !slices.Equal(positives, want) {
		t.Errorf("positives %q of the causes %q; want %q", positives, causes, want)
	}
}

// A difference that the clean comparison has too was there before the bug, also
// when that comparison used another run than the mutant's: of the baseline
// (width, named on side A) or of the engine (an element of its own, on side B).
func TestACleanCauseIsLookedUpInTheComparedRuns(t *testing.T) {
	width := func(w float64, mut bool) func(string, *schema.Node) bool {
		return func(id string, n *schema.Node) bool {
			if id == "item5" {
				n.B[2], n.Mut = w, schema.Flag(mut)
			}
			return true
		}
	}
	missing := func(id string, _ *schema.Node) bool { return id != "item5" }
	for _, c := range []struct {
		name, cause string
		clean       map[string]*schema.Capture
	}{
		{"baseline", "A div#item5 [width]", map[string]*schema.Capture{
			"chrome-a": numberedPage("chrome", 3, nil), "chrome-b": numberedPage("chrome", 0, nil),
			"firefox-a": numberedPage("firefox", 0, width(300, false)), "firefox-b": numberedPage("firefox", 0, width(300, false)),
		}},
		{"engine", "B div#item5 [only-in-firefox]", map[string]*schema.Capture{
			"chrome-a": numberedPage("chrome", 0, missing), "chrome-b": numberedPage("chrome", 0, missing),
			"firefox-a": numberedPage("firefox", 3, width(300, false)), "firefox-b": numberedPage("firefox", 0, width(300, false)),
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			causes, positives := scoreNumbered(t, c.clean, numberedPage("firefox", 3, width(290, true)))
			if !slices.Contains(causes, c.cause) {
				t.Fatalf("causes %q; want one %q", causes, c.cause)
			}
			if slices.Contains(positives, c.cause) {
				t.Errorf("%q is positive; the clean page has it too", c.cause)
			}
		})
	}
}

// Each side is renumbered with its own runs; an element that run a does not
// have, and only its cause, is left out.
func TestInRunA(t *testing.T) {
	few, many := numberedPage("chrome", 0, nil), numberedPage("chrome", 3, nil)
	ref := func(side string, node int) groundtruth.CauseRef {
		return groundtruth.CauseRef{Side: side, Node: node, HasNode: true}
	}
	noNode := groundtruth.CauseRef{Side: "A"}
	refs := []groundtruth.CauseRef{ref("A", 1), ref("B", 1), ref("B", 4), noNode}
	for _, c := range []struct {
		name string
		a, b *layoutdiff.Match
		want []groundtruth.CauseRef
	}{
		{"run a on both sides", toRunA("a", few, many), toRunA("a", few, many), refs},
		{"run b of the baseline", toRunA("b", many, few), nil, []groundtruth.CauseRef{ref("A", 4), ref("B", 1), ref("B", 4), noNode}},
		{"run b of the engine", nil, toRunA("b", few, many), []groundtruth.CauseRef{ref("A", 1), ref("B", 1), noNode}},
	} {
		got := inRunA(refs, map[string]*layoutdiff.Match{"A": c.a, "B": c.b})
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v; want %v", c.name, got, c.want)
		}
	}
}
