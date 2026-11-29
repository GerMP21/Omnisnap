package triage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	kbassets "github.com/GerMP21/Omnisnap/assets/kb"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// TestKnowledgeBaseLoads: the shipped entries decode strictly (an unknown
// field is an error), ids and orders are unique, and each names a known rule
// with exactly its params.
func TestKnowledgeBaseLoads(t *testing.T) {
	entries, err := loadKB(kbassets.Files)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, e := range entries {
		ids = append(ids, e.ID)
		if i > 0 && entries[i-1].Order >= e.Order {
			t.Errorf("not sorted by order: %s before %s", entries[i-1].ID, e.ID)
		}
		if e.Fixture != "" {
			if _, err := os.Stat(filepath.Join("../../testdata/planted", e.Fixture+".html")); err != nil {
				t.Errorf("%s: fixture %s: %v", e.ID, e.Fixture, err)
			}
		}
	}
	if got := strings.Join(ids, ","); got != "K1,K2,K5,K8,K4" {
		t.Errorf("entries in order: %s, want K1,K2,K5,K8,K4 (the matcher's branch order)", got)
	}
}

func TestKnowledgeBaseRejects(t *testing.T) {
	good := map[string]any{"id": "K9", "revision": 1, "order": 1, "expected": true, "title": "t",
		"rule": "pitch-normal", "params": map[string]any{"minPitchDelta": 0.2},
		"explanation": "{pitchA:.2f} in {engineA}", "fix": "f"}
	cases := map[string]struct {
		edit func(m map[string]any)
		want string
	}{
		"unknown rule":        {func(m map[string]any) { m["rule"] = "nope" }, `unknown rule "nope"`},
		"unknown field":       {func(m map[string]any) { m["severity"] = 3 }, `unknown field "severity"`},
		"foreign placeholder": {func(m map[string]any) { m["fix"] = "{token}" }, "placeholder {token}"},
		"unknown verb":        {func(m map[string]any) { m["fix"] = "{pitchA:x}" }, "unknown verb"},
		"stray brace":         {func(m map[string]any) { m["fix"] = "a } b" }, "stray brace"},
		"missing param":       {func(m map[string]any) { m["params"] = map[string]any{} }, `needs param "minPitchDelta"`},
		"extra param":         {func(m map[string]any) { m["params"].(map[string]any)["slackPx"] = 2 }, `no param "slackPx"`},
		"no revision":         {func(m map[string]any) { delete(m, "revision") }, "revision"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			m := map[string]any{}
			b, _ := json.Marshal(good)
			_ = json.Unmarshal(b, &m)
			c.edit(m)
			b, _ = json.Marshal(m)
			_, err := loadKB(fstest.MapFS{"K9.json": {Data: b}})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want it to mention %q", err, c.want)
			}
		})
	}
	if _, err := loadKB(fstest.MapFS{"K9.json": {Data: mustJSON(good)}}); err != nil {
		t.Errorf("the good entry: %v", err)
	}
	dup := fstest.MapFS{"a.json": {Data: mustJSON(good)}, "b.json": {Data: mustJSON(good)}}
	if _, err := loadKB(dup); err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Errorf("duplicate id: %v", err)
	}
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// TestKBDataParity (align-specs-with-code, design Decision 6): the data-driven
// Match gives exactly what the matcher before it gave, on every cause of the
// golden planted pages and on a table of each branch's boundaries.
func TestKBDataParity(t *testing.T) {
	check := func(t *testing.T, name string, c layoutdiff.Cause, ctx Context) *KB {
		t.Helper()
		got, want := Match(c, ctx), legacyMatch(c, ctx)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got  %+v\n want %+v", name, got, want)
		}
		return want
	}

	t.Run("golden", func(t *testing.T) {
		entries, err := os.ReadDir(goldenDir)
		if err != nil {
			t.Fatal(err)
		}
		causes, matched := 0, map[string]int{}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			slug := e.Name()
			for _, eng := range []string{"firefox", "webkit"} {
				if _, err := os.Stat(filepath.Join(goldenDir, slug, eng+"-a.json")); err != nil {
					continue
				}
				A, A2, B, B2, _, _ := layoutdiff.PairRuns(
					layoutdiff.Prep(loadCapture(t, slug, "chrome-a.json"), "chrome"),
					layoutdiff.Prep(loadCapture(t, slug, "chrome-b.json"), "chrome"),
					layoutdiff.Prep(loadCapture(t, slug, eng+"-a.json"), eng),
					layoutdiff.Prep(loadCapture(t, slug, eng+"-b.json"), eng))
				m := layoutdiff.MatchTrees(A, B)
				res := layoutdiff.Analyze(A, B, m, layoutdiff.DynamicMask(A, A2), layoutdiff.DynamicMask(B, B2))
				ctx := Context{A: A, B: B}
				ctx.Engines.A, ctx.Engines.B = "chrome", eng
				for i, c := range res.Causes {
					causes++
					if kb := check(t, fmt.Sprintf("%s/%s cause %d", slug, eng, i), c, ctx); kb != nil {
						matched[kb.ID]++
					}
				}
			}
		}
		t.Logf("%d causes, matched %v", causes, matched)
		if causes == 0 || len(matched) == 0 {
			t.Fatalf("the golden suite gave %d causes and %d entries: nothing was compared", causes, len(matched))
		}
	})

	t.Run("boundaries", func(t *testing.T) {
		ctx := Context{}
		ctx.Engines.A, ctx.Engines.B = "chrome", "firefox"
		hits := map[string]int{}
		for name, c := range kbBoundaryCauses() {
			if kb := check(t, name, c, ctx); kb != nil {
				hits[kb.ID]++
			}
		}
		t.Logf("matched %v", hits)
		for _, id := range []string{"K1", "K2", "K4", "K5", "K8"} {
			if hits[id] == 0 {
				t.Errorf("no boundary case matches %s: the table does not reach that rule", id)
			}
		}
	})
}

// pitchNode is a block of four lines at pitch p with line-height lh.
func pitchNode(tag string, p float64, lh schema.LineHeight, ff string) *layoutdiff.Node {
	lt := []float64{0, p, 2 * p, 3 * p}
	return &layoutdiff.Node{N: &schema.Node{T: tag, B: [4]float64{0, 0, 300, 4 * p}, D: "block",
		Text: &schema.Text{TX: "lorem ipsum", LN: 4, TW: 280, LT: lt, LH: lh, FS: 16, FF: ff, FW: "400"}}}
}

func textNode(tag, tx string, ln int, tw, w float64) *layoutdiff.Node {
	return &layoutdiff.Node{N: &schema.Node{T: tag, B: [4]float64{0, 0, w, 20 * float64(ln)}, D: "block",
		Text: &schema.Text{TX: tx, LN: ln, TW: tw, LH: schema.LineHeight{PX: 20}, FS: 16, FF: "Arial", FW: "400"}}}
}

func boxNode(tag string, w, h float64) *layoutdiff.Node {
	return &layoutdiff.Node{N: &schema.Node{T: tag, B: [4]float64{0, 0, w, h}, D: "inline-block"}}
}

func cause(a, b *layoutdiff.Node, d layoutdiff.Delta, kinds ...string) layoutdiff.Cause {
	return layoutdiff.Cause{Side: "A", Node: a, Other: b, Kinds: kinds, D: &d}
}

// kbBoundaryCauses is one synthetic cause per branch and edge of each rule.
func kbBoundaryCauses() map[string]layoutdiff.Cause {
	out := map[string]layoutdiff.Cause{}
	frac := schema.LineHeight{PX: 22.5}
	normal := schema.LineHeight{Normal: true}
	// K1: |Δpitch| at, inside and outside 0.05 and 1 px; a whole line-height.
	for _, dp := range []float64{0.04, 0.05, 0.06, 0.5, 0.99, 1, 1.01} {
		for _, dh := range []float64{0, 2} {
			out["K1 dp="+ftoa(dp)+" dh="+ftoa(dh)] = cause(pitchNode("p", 22.5, frac, "Arial"),
				pitchNode("p", 22.5+dp, frac, "Arial"), layoutdiff.Delta{DH: dh}, "height")
		}
	}
	out["K1 whole lh"] = cause(pitchNode("p", 22, schema.LineHeight{PX: 22}, "Arial"),
		pitchNode("p", 22.5, schema.LineHeight{PX: 22}, "Arial"), layoutdiff.Delta{DH: 2}, "height")
	out["K1 other font"] = cause(pitchNode("p", 22.5, frac, "Arial"),
		pitchNode("p", 22.8, frac, "Helvetica"), layoutdiff.Delta{DH: 1}, "height")
	out["K1 other line count"] = cause(pitchNode("p", 22.5, frac, "Arial"),
		&layoutdiff.Node{N: &schema.Node{T: "p", B: [4]float64{0, 0, 300, 100}, D: "block",
			Text: &schema.Text{TX: "lorem ipsum", LN: 5, TW: 280, LT: []float64{0, 22.8, 45.6, 68.4, 91.2}, LH: frac, FS: 16, FF: "Arial", FW: "400"}}},
		layoutdiff.Delta{DH: 22, DLN: 1}, "height")
	// K2: line-height normal at, inside and outside 0.2 px.
	for _, dp := range []float64{0.19, 0.2, 0.21, 3} {
		out["K2 dp="+ftoa(dp)] = cause(pitchNode("p", 18, normal, "Arial"),
			pitchNode("p", 18+dp, normal, "Arial"), layoutdiff.Delta{DH: 4 * dp}, "height")
	}
	// K5: 24- and 25-character tokens, a URL, no line change.
	tok24, tok25 := strings.Repeat("a", 24), strings.Repeat("b", 25)
	long := "see " + strings.Repeat("c", 50) + " here"
	for name, tx := range map[string]string{"24": tok24, "25": tok25, "url": "go to https://x.io", "long": long} {
		for _, dln := range []int{0, 1} {
			out["K5 "+name+" dln="+itoa(dln)] = cause(textNode("div", tx, 1, 200, 300),
				textNode("div", tx, 1+dln, 200, 300), layoutdiff.Delta{DLN: dln, DH: 20 * float64(dln)}, "height")
		}
	}
	// K8: only dw, only dh, both, neither, and a non-control.
	for name, d := range map[string]layoutdiff.Delta{"dw": {DW: 4}, "dh": {DH: -2}, "both": {DW: 4, DH: -2}, "none": {}} {
		out["K8 select "+name] = cause(boxNode("select", 100, 20), boxNode("select", 100+d.DW, 20+d.DH), d, "width")
		out["K8 div "+name] = cause(boxNode("div", 100, 20), boxNode("div", 100+d.DW, 20+d.DH), d, "width")
	}
	// K4: the ratio at, inside and outside 0.95 and 1.05; the +2 px slack;
	// the td exemption; a line change; no "width" kind.
	for _, r := range []float64{0.949, 0.95, 0.9501, 0.951, 1.049, 1.0499, 1.05, 1.051} {
		tb := 200 * r
		out["K4 ratio="+ftoa(r)] = cause(textNode("div", "x", 1, 200, 300), textNode("div", "x", 1, tb, 300+tb-200),
			layoutdiff.Delta{DW: tb - 200}, "width")
	}
	for _, slack := range []float64{1.9, 2, 2.01, 2.1} {
		out["K4 slack="+ftoa(slack)] = cause(textNode("div", "x", 1, 200, 300), textNode("div", "x", 1, 196, 296-slack),
			layoutdiff.Delta{DW: -4 - slack}, "width")
		out["K4 td slack="+ftoa(slack)] = cause(textNode("td", "x", 1, 200, 300), textNode("td", "x", 1, 196, 200),
			layoutdiff.Delta{DW: -100}, "width")
	}
	out["K4 line change"] = cause(textNode("div", "x", 1, 200, 300), textNode("div", "x", 2, 196, 296),
		layoutdiff.Delta{DW: -4, DLN: 1}, "width")
	out["K4 height kind"] = cause(textNode("div", "x", 1, 200, 300), textNode("div", "x", 1, 196, 296),
		layoutdiff.Delta{DW: -4}, "height")
	// The early exits: side B, and no counterpart.
	c := cause(textNode("div", "x", 1, 200, 300), textNode("div", "x", 1, 196, 296), layoutdiff.Delta{DW: -4}, "width")
	c.Side = "B"
	out["side B"] = c
	c = cause(textNode("div", "x", 1, 200, 300), nil, layoutdiff.Delta{DW: -4}, "width")
	c.Other = nil
	out["no other"] = c
	return out
}

func ftoa(f float64) string { b, _ := json.Marshal(f); return string(b) }
func itoa(i int) string     { return ftoa(float64(i)) }
