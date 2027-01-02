package bench

import (
	"fmt"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Captures are the four captures one engine pair was compared on: the
// baseline's two runs and the engine's two (A2 and B2 may be nil). A cause's
// node id refers to the run the pipeline paired (layoutdiff.PairRuns), so the
// stability check needs all four to find it again.
type Captures struct {
	BaselineEngine string
	A, A2, B, B2   *schema.Capture
}

// pairedTrees rebuilds the two trees the pipeline compared, as Run does.
func (c Captures) pairedTrees(engine string) (A, B *layoutdiff.Tree) {
	prep := func(x *schema.Capture, id string) *layoutdiff.Tree {
		if x == nil {
			return nil
		}
		return layoutdiff.Prep(x, id)
	}
	A, _, B, _, _, _ = layoutdiff.PairRuns(prep(c.A, c.BaselineEngine), prep(c.A2, c.BaselineEngine),
		prep(c.B, engine), prep(c.B2, engine))
	return A, B
}

// Change is a Report cause present in one run and not in the other.
type Change struct {
	Run    int    `json:"run"` // the run it appeared in, or the first run it disappeared from
	Engine string `json:"engine"`
	Cause  string `json:"cause"`  // kinds@selector (side)
	Change string `json:"change"` // "appeared" or "disappeared"
}

// Unstable lists the Report causes that changed between the first run and
// each later one, for one case (capability benchmark-harness: a case is
// stable when its Report causes are the same in every run). runs[i] holds the
// pairs of run i+1, and caps[i] their captures, by engine.
func Unstable(runs [][]PairRun, caps []map[string]Captures) []Change {
	var out []Change
	if len(runs) < 2 {
		return nil
	}
	first := runs[0]
	for r := 1; r < len(runs); r++ {
		for _, p0 := range first {
			p1, ok := findPair(runs[r], p0.Engine)
			if !ok {
				out = append(out, Change{Run: r + 1, Engine: p0.Engine, Cause: "(the whole pair)", Change: "disappeared"})
				continue
			}
			appeared, disappeared := comparePair(p0, p1, caps[0][p0.Engine], caps[r][p0.Engine])
			for _, d := range appeared {
				out = append(out, Change{Run: r + 1, Engine: p0.Engine, Cause: d, Change: "appeared"})
			}
			for _, d := range disappeared {
				out = append(out, Change{Run: r + 1, Engine: p0.Engine, Cause: d, Change: "disappeared"})
			}
		}
		for _, p1 := range runs[r] {
			if _, ok := findPair(first, p1.Engine); !ok {
				out = append(out, Change{Run: r + 1, Engine: p1.Engine, Cause: "(the whole pair)", Change: "appeared"})
			}
		}
	}
	return out
}

func findPair(pairs []PairRun, engine string) (PairRun, bool) {
	for _, p := range pairs {
		if p.Engine == engine {
			return p, true
		}
	}
	return PairRun{}, false
}

// comparePair compares two runs' Report causes on one engine pair, element by
// element: kinds, side and the node the trees match (design decision 4).
// Causes without a node fall back to kinds and selector.
func comparePair(p0, p1 PairRun, c0, c1 Captures) (appeared, disappeared []string) {
	A0, B0 := c0.pairedTrees(p0.Engine)
	A1, B1 := c1.pairedTrees(p1.Engine)
	var mA, mB *layoutdiff.Match
	if A0 != nil && A1 != nil {
		mA = layoutdiff.MatchTrees(A0, A1)
	}
	if B0 != nil && B1 != nil {
		mB = layoutdiff.MatchTrees(B0, B1)
	}
	// key0 names a run-0 cause; key1 names a run-1 cause in run-0 terms.
	key0 := func(c pipeline.FindingsCause) string {
		if c.Node == nil {
			return "sel|" + kindsKey(c) + "|" + c.Selector
		}
		return fmt.Sprintf("node|%s|%s|%d", kindsKey(c), c.Side, *c.Node)
	}
	key1 := func(c pipeline.FindingsCause) string {
		if c.Node == nil {
			return "sel|" + kindsKey(c) + "|" + c.Selector
		}
		m := mB
		if c.Side == "A" {
			m = mA
		}
		if m != nil {
			if n, ok := m.RevPair[*c.Node]; ok {
				return fmt.Sprintf("node|%s|%s|%d", kindsKey(c), c.Side, n.UID)
			}
		}
		// No partner in the first run: it cannot be the same element.
		return fmt.Sprintf("only1|%s|%s|%d", kindsKey(c), c.Side, *c.Node)
	}
	count0, count1 := map[string]int{}, map[string]int{}
	name := map[string]string{}
	for _, c := range p0.Causes {
		if c.Tier == schema.TierReport {
			k := key0(c)
			count0[k]++
			name[k] = describe(c)
		}
	}
	for _, c := range p1.Causes {
		if c.Tier == schema.TierReport {
			k := key1(c)
			count1[k]++
			if _, ok := name[k]; !ok {
				name[k] = describe(c)
			}
		}
	}
	for k, n := range count1 {
		for i := count0[k]; i < n; i++ {
			appeared = append(appeared, name[k])
		}
	}
	for k, n := range count0 {
		for i := count1[k]; i < n; i++ {
			disappeared = append(disappeared, name[k])
		}
	}
	sort.Strings(appeared)
	sort.Strings(disappeared)
	return appeared, disappeared
}

func kindsKey(c pipeline.FindingsCause) string {
	k := append([]string(nil), c.Kinds...)
	sort.Strings(k)
	return strings.Join(k, "+")
}

func describe(c pipeline.FindingsCause) string {
	side := c.Side
	if side == "" {
		side = "?"
	}
	return fmt.Sprintf("%s@%s (side %s)", kindsKey(c), c.Selector, side)
}
