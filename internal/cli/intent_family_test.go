package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// goldenExtract is what extract.js returned for a golden capture, with the
// own-text fields dropped: the fake screenshots are blank, and the painted
// check would fail a page whose text they do not show. Design intent reads
// boxes, not text.
func goldenExtract(t *testing.T, slug, engine string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../testdata/golden/planted", slug, engine+"-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	var strip func(n map[string]any)
	strip = func(n map[string]any) {
		for _, k := range []string{"tx", "th", "ln", "tw", "lt", "lh", "fs", "ff", "fw", "ws", "ti"} {
			delete(n, k)
		}
		kids, _ := n["k"].([]any)
		for _, k := range kids {
			if m, ok := k.(map[string]any); ok {
				strip(m)
			}
		}
	}
	root, _ := c["root"].(map[string]any)
	strip(root)
	b, _ := json.Marshal(map[string]any{"meta": c["meta"], "root": root})
	return string(b)
}

// B13: with Chrome, Brave, Edge, Firefox and WebKitGTK, the Chrome-Firefox
// result's design intent hears one engine per other family. Brave and Edge are
// Blink, Chrome's family, so they never keep a relation for it.
func TestIntentHearsOneEnginePerFamily(t *testing.T) {
	const slug = "16-card-cta-align"
	chrome, firefox, webkitX := goldenExtract(t, slug, "chrome"), goldenExtract(t, slug, "firefox"), goldenExtract(t, slug, "webkit")
	m := &fakeMachine{browsers: nil}
	m.browsers = append(m.browsers, blink("chrome"), blink("brave"), blink("edge"), gecko("firefox"), webkit("webkitgtk"))
	m.extract = map[string]string{"chrome": chrome, "brave": chrome, "edge": chrome, "firefox": firefox, "webkitgtk": webkitX}
	out := t.TempDir()
	code, _, stderr := run(t, m, "https://example.com/cards", "--out", out, "--allow-small-pages", "--max-browsers", "5")
	if code != ExitOK {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	s := readSummary(t, out)
	intents := 0
	for _, r := range s.Results {
		if r.Engine.Engine != "firefox" {
			continue
		}
		for _, v := range r.Intent {
			intents++
			if slices.Contains(v.KeptBy, "brave") || slices.Contains(v.KeptBy, "edge") {
				t.Errorf("%s keptBy %v names a Blink engine other than the baseline", v.Selector, v.KeptBy)
			}
			if !slices.Contains(v.KeptBy, "webkitgtk") {
				t.Errorf("%s keptBy %v; want webkitgtk, the WebKit opinion", v.Selector, v.KeptBy)
			}
		}
	}
	if intents == 0 {
		t.Fatal("no intent violation in the Chrome-Firefox result: the check proves nothing")
	}
}
