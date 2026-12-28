package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Engine is one engine a report measured.
type Engine struct {
	ID      string        `json:"id"`
	Family  schema.Family `json:"family"`
	Version string        `json:"version,omitempty"`
}

// RunDirs finds the runs in a bundle directory: run-1, run-2, … when they
// exist, otherwise the directory itself is the only run.
func RunDirs(bundles string) ([]string, error) {
	if _, err := os.Stat(bundles); err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	var runs []string
	for i := 1; ; i++ {
		dir := filepath.Join(bundles, fmt.Sprintf("run-%d", i))
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			break
		}
		runs = append(runs, dir)
	}
	if len(runs) == 0 {
		runs = []string{bundles}
	}
	return runs, nil
}

// ScoreBundles scores every case of a set from the bundles of each run
// (<run>/<case id>/), without launching a browser, one site at a time. A case
// whose directory is absent from any run is missing: listed, and left out of
// every metric.
func ScoreBundles(set *Set, runDirs []string) ([]CaseOutcome, []Engine, error) {
	return ScoreBundlesParallel(set, runDirs, 1)
}

// ScoreBundlesParallel is ScoreBundles with workers sites scored at once
// (reuse-benchmark-captures, design decision 6). The cases are grouped by
// site in manifest order, each group scored by one worker with its own
// engine map and mutant scorers; outcomes keep the manifest's order and the
// engine maps are merged in group order, so the result does not depend on
// which worker finished first.
func ScoreBundlesParallel(set *Set, runDirs []string, workers int) ([]CaseOutcome, []Engine, error) {
	if workers < 1 {
		workers = 1
	}
	var groups [][]int
	bySite := map[string]int{}
	for i, c := range set.Cases {
		site := caseSite(set, c)
		g, ok := bySite[site]
		if !ok {
			g = len(groups)
			bySite[site] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], i)
	}
	outcomes := make([]CaseOutcome, len(set.Cases))
	engineMaps := make([]map[string]Engine, len(groups))
	errs := make([]error, len(groups))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for g := range jobs {
				engines := map[string]Engine{}
				scorers := map[string]*MutantScorer{}
				for _, i := range groups[g] {
					o, err := scoreCaseOutcome(set, set.Cases[i], runDirs, engines, scorers)
					if err != nil {
						errs[g] = err
						break
					}
					outcomes[i] = o
				}
				engineMaps[g] = engines
			}
		}()
	}
	for g := range groups {
		jobs <- g
	}
	close(jobs)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, nil, err
		}
	}
	engines := map[string]Engine{}
	for _, m := range engineMaps {
		for _, id := range sortedKeys(m) {
			e := m[id]
			if have, ok := engines[id]; !ok || (have.Version == "" && e.Version != "") {
				engines[id] = e
			}
		}
	}
	for _, run := range runDirs {
		groupVersions(run, engines)
	}
	list := make([]Engine, 0, len(engines))
	for _, e := range engines {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return outcomes, list, nil
}

// scoreCaseOutcome scores one case in every run.
func scoreCaseOutcome(set *Set, c Case, runDirs []string, engines map[string]Engine, scorers map[string]*MutantScorer) (CaseOutcome, error) {
	o := CaseOutcome{Case: c, CaptureMS: map[string][]int64{}, DiffMS: map[string][]int64{}}
	var pairsByRun [][]PairRun
	var capsByRun []map[string]Captures
	for _, run := range runDirs {
		var cr CaseRun
		var pc map[string]Captures
		if set.Source == "mutation" && c.Kind == KindBug {
			// A mutant is scored from its captures with this build,
			// against the answer key its labels.json fixed at capture
			// (<run>/<site>/<mutant>/).
			var err error
			cr, pc, err = scoreMutant(filepath.Join(run, filepath.FromSlash(c.Page)), engines, scorers)
			if err != nil {
				o.Missing = true
				break
			}
		} else {
			dir := filepath.Join(run, c.ID)
			caps, err := PageCaptures(dir)
			if err != nil {
				o.Missing = true
				break
			}
			cr, pc, err = scorePage(dir, c.ID, caps, engines)
			if err != nil {
				return CaseOutcome{}, fmt.Errorf("bench: %s: %w", dir, err)
			}
		}
		// A mutant's capture and diff ran in its session and were not
		// timed: the time per page comes from the clean pages.
		if cr.Positives == nil {
			for e, ms := range cr.CaptureMS {
				o.CaptureMS[e] = append(o.CaptureMS[e], ms)
			}
			for _, p := range cr.Pairs {
				o.DiffMS[p.Engine] = append(o.DiffMS[p.Engine], p.DiffMS)
			}
		}
		var labels func(string) map[string]string
		if len(set.Labels) > 0 {
			labels = func(engine string) map[string]string { return set.LabelsFor(c.ID, engine) }
		}
		o.Runs = append(o.Runs, ScoreCase(c, cr, labels))
		if set.Source == "labelled" && len(o.Runs) == 1 {
			o.Baseline, o.Pairs = cr.Baseline, cr.Pairs
		}
		pairsByRun = append(pairsByRun, cr.Pairs)
		capsByRun = append(capsByRun, pc)
	}
	if o.Missing {
		o.Runs, o.CaptureMS, o.DiffMS = nil, nil, nil
	} else {
		o.Changes = Unstable(pairsByRun, capsByRun)
	}
	return o, nil
}

// scorePage compares every engine of one page with its baseline.
func scorePage(dir, slug string, caps map[string][2]*schema.Capture, engines map[string]Engine) (CaseRun, map[string]Captures, error) {
	baseline := PickBaseline(caps, "")
	if baseline == "" {
		return CaseRun{}, nil, fmt.Errorf("no baseline capture")
	}
	cr := CaseRun{Baseline: baseline, BaselineFamily: discovery.FamilyOf(baseline), CaptureMS: map[string]int64{}}
	pc := map[string]Captures{}
	for _, id := range SortedEngines(caps) {
		a := caps[id][0]
		if a == nil {
			continue
		}
		cr.CaptureMS[id] = a.Meta.MS
		if e, ok := engines[id]; !ok || (e.Version == "" && a.Meta.Version != "") {
			engines[id] = Engine{ID: id, Family: discovery.FamilyOf(id), Version: a.Meta.Version}
		}
		if id == baseline {
			continue
		}
		// Design decision 8: the time is taken around the whole call, so it
		// includes reading the screenshots and probes from disk.
		start := time.Now()
		pair, fp := Compare(dir, dir, slug, baseline, id, caps[baseline][0], caps[baseline][1], a, caps[id][1], caps)
		cr.Pairs = append(cr.Pairs, PairRun{Engine: id, Family: discovery.FamilyOf(id), Causes: fp.Causes, Runs: LabelRuns{Baseline: pair.RunA, Engine: pair.RunB},
			Intent: pair.Intent, DiffMS: time.Since(start).Milliseconds()})
		pc[id] = Captures{BaselineEngine: baseline, A: caps[baseline][0], A2: caps[baseline][1], B: a, B2: caps[id][1]}
	}
	return cr, pc, nil
}

// groupVersions fills engine versions the captures did not record from the
// bundle group's meta.json, as testdata/golden writes it.
func groupVersions(dir string, engines map[string]Engine) {
	b, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil {
		return
	}
	var meta struct {
		Engines map[string]struct {
			Version string `json:"version"`
		} `json:"engines"`
	}
	if json.Unmarshal(b, &meta) != nil {
		return
	}
	for id, e := range engines {
		if v := meta.Engines[id].Version; e.Version == "" && v != "" {
			e.Version = v
			engines[id] = e
		}
	}
}
