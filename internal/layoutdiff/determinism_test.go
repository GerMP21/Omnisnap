package layoutdiff

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Change make-findings-deterministic (backlog B47): the same captures give
// the same causes, in document order, on every run.

// sectionsPage is <body> with five sections, each holding a paragraph and,
// when extra, an aside that only this engine renders.
func sectionsPage(extra bool, engine string) *Tree {
	var sections []schema.Node
	for i := 0; i < 5; i++ {
		y := float64(i) * 100
		kids := []schema.Node{n("p", 0, y, 600, 20)}
		if extra {
			kids = append(kids, n("aside", 700, y, 200, 40))
		}
		sections = append(sections, n("section", 0, y, 1280, 90, kids...))
	}
	return Prep(capTree(n("html", 0, 0, 1280, 800, n("body", 0, 0, 1280, 800, sections...)), 1280, 800), engine)
}

// tableCellPage is two tables whose cells are sized differently in the other
// engine while each table keeps its width.
func tablesPage(cellW float64, engine string) *Tree {
	table := func(y float64) schema.Node {
		row := n("tr", 0, y, 600, 20, n("td", 0, y, cellW, 20), n("td", cellW, y, 600-cellW, 20))
		return n("table", 0, y, 600, 20, n("tbody", 0, y, 600, 20, row))
	}
	return Prep(capTree(n("html", 0, 0, 1280, 800, n("body", 0, 0, 1280, 800, table(0), table(100), table(200))), 1280, 800), engine)
}

func causeOrder(res *Analysis) string {
	var parts []string
	for _, c := range res.Causes {
		parts = append(parts, fmt.Sprintf("%s:%d:%s", c.Side, c.Node.UID, strings.Join(c.Kinds, "+")))
	}
	return strings.Join(parts, " ")
}

func TestOnlyInCausesComeInDocumentOrderOnEveryRun(t *testing.T) {
	a, b := sectionsPage(true, "chrome"), sectionsPage(false, "firefox")
	first := ""
	for run := 0; run < 50; run++ {
		res := Analyze(a, b, MatchTrees(a, b), nil, nil)
		got := causeOrder(res)
		if run == 0 {
			first = got
			last := -1
			n := 0
			for _, c := range res.Causes {
				if contains(c.Kinds, "only-in-chrome") {
					n++
					if c.Node.UID < last {
						t.Fatalf("only-in causes not in document order: %s", got)
					}
					last = c.Node.UID
				}
			}
			if n != 5 {
				t.Fatalf("%d only-in causes, want one per section: %s", n, got)
			}
			continue
		}
		if got != first {
			t.Fatalf("run %d gave another order:\n%s\nwant\n%s", run, got, first)
		}
	}
}

func TestTableColumnCausesComeInDocumentOrderOnEveryRun(t *testing.T) {
	a, b := tablesPage(200, "chrome"), tablesPage(420, "firefox")
	first := ""
	for run := 0; run < 50; run++ {
		got := causeOrder(Analyze(a, b, MatchTrees(a, b), nil, nil))
		if run == 0 {
			first = got
			if strings.Count(got, "columns") < 2 {
				t.Fatalf("want a columns cause per table: %s", got)
			}
			continue
		}
		if got != first {
			t.Fatalf("run %d gave another order:\n%s\nwant\n%s", run, got, first)
		}
	}
}
