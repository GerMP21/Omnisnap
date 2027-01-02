package bench

import (
	"encoding/json"
	"image"
	_ "image/png" // screenshots
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/triage/evidence"
)

// A lab bundle is one directory per page holding <engine>-{a,b}.json, the
// each run's screenshot <engine>-{a,b}.png and probes
// <engine>-{a,b}.probes.json.gz (the crawler's layout, and testdata/golden/planted's). The helpers below
// read it and run the CLI's comparison on it; `omnisnap-lab diff`, `mutate`
// and `bench` share them, so every lab number comes from the same path.

// PageCaptures reads every <engine>-{a,b}.json in a page directory.
func PageCaptures(dir string) (map[string][2]*schema.Capture, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string][2]*schema.Capture{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, "-a.json") && !strings.HasSuffix(name, "-b.json") {
			continue
		}
		run := "a"
		if strings.HasSuffix(name, "-b.json") {
			run = "b"
		}
		engine := strings.TrimSuffix(strings.TrimSuffix(name, "-a.json"), "-b.json")
		c, err := ReadCapture(filepath.Join(dir, name))
		if err != nil || c == nil {
			continue
		}
		slot := out[engine]
		if run == "a" {
			slot[0] = c
		} else {
			slot[1] = c
		}
		out[engine] = slot
	}
	if len(out) == 0 {
		return nil, &os.PathError{Op: "read captures", Path: dir, Err: os.ErrNotExist}
	}
	return out, nil
}

// PickBaseline prefers a Blink engine (the plan's baseline rule) and otherwise
// takes the first id in sorted order, so a bundle diffed without flags is
// deterministic. A wanted id without a run a gives "".
func PickBaseline(caps map[string][2]*schema.Capture, want string) string {
	if want != "" {
		if c, ok := caps[want]; ok && c[0] != nil {
			return want
		}
		return ""
	}
	for _, id := range []string{"chrome", "chromium", "brave", "edge"} {
		if c, ok := caps[id]; ok && c[0] != nil {
			return id
		}
	}
	ids := SortedEngines(caps)
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// SortedEngines lists the engine ids of a page's captures in order.
func SortedEngines(caps map[string][2]*schema.Capture) []string {
	ids := make([]string, 0, len(caps))
	for id := range caps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Compare runs one engine pair through the CLI's pipeline. The two sides may
// live in different directories (a mutant's capture next to the clean
// baseline's). It returns the pipeline's pair and its findings form.
func Compare(dirA, dirB, slug, baselineID, engine string, a, a2, b, b2 *schema.Capture, all map[string][2]*schema.Capture) (pipeline.Pair, pipeline.FindingsPair) {
	var thirds []pipeline.ThirdCapture
	for id, c := range all {
		if id == baselineID || id == engine || c[0] == nil {
			continue
		}
		// Lab bundles have no host.json: the family comes from the id.
		thirds = append(thirds, pipeline.ThirdCapture{Engine: id, Family: discovery.FamilyOf(id), A: c[0], B: c[1]})
	}
	sort.Slice(thirds, func(i, j int) bool { return thirds[i].Engine < thirds[j].Engine })
	pair := pipeline.Run(pipeline.Inputs{
		SlugBase: slug + "@" + engine, BaselineEngine: baselineID, Engine: engine,
		BaselineFamily: discovery.FamilyOf(baselineID), EngineFamily: discovery.FamilyOf(engine),
		A: a, A2: a2, B: b, B2: b2, Thirds: thirds,
		EvidenceA: runEvidence(dirA, baselineID), EvidenceB: runEvidence(dirB, engine),
	})
	symptoms := make([]pipeline.Symptom, len(pair.Symptoms))
	for i, s := range pair.Symptoms {
		symptoms[i] = pipeline.Symptom{Selector: s.Selector, Kind: s.Kind}
	}
	warnings := pair.Warnings
	if b2 == nil {
		warnings = append(warnings, "one run: dynamic content not masked")
	}
	return pair, pipeline.FindingsPair{
		Engine: engine, Baseline: baselineID,
		Causes:   pipeline.CausesWithRefs(pair.Causes, pair.CauseRefs),
		Symptoms: symptoms, Warnings: warnings, Dynamic: pair.Dynamic,
		Blocked: pair.Blocked, Stats: pair.Stats, Features: pair.Features,
	}
}

// runEvidence reads the probes and the screenshot of one run of an engine.
func runEvidence(dir, engine string) func(run string) pipeline.Evidence {
	return func(run string) pipeline.Evidence {
		return pipeline.Evidence{Probes: ReadProbes(dir, engine, run), Image: ReadImage(dir, engine, run)}
	}
}

// ReadCapture reads one capture file.
func ReadCapture(path string) (*schema.Capture, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &schema.Capture{}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, err
	}
	return c, nil
}

// ReadImage reads <engine>-<run>.png, or nil.
func ReadImage(dir, engine, run string) image.Image {
	f, err := os.Open(filepath.Join(dir, engine+"-"+run+".png"))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// ReadProbes reads <engine>-<run>.probes.json.gz, or nil.
func ReadProbes(dir, engine, run string) map[string]*schema.Capture {
	f, err := os.Open(filepath.Join(dir, engine+"-"+run+".probes.json.gz"))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	m, err := evidence.ReadProbes(f)
	if err != nil {
		return nil
	}
	return m
}
