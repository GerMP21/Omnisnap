package bench

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
)

// The mutation benchmark (capability mutation-benchmark): bugs injected into
// real, held-out sites by `omnisnap-lab session`. Its manifest is written after
// the run, because a mutant's expected elements are known only once it is
// labelled; its cases are scored from the labels the lab wrote.

// MutationSetPath is where the mutation set's manifest lives.
const MutationSetPath = "bench/sets/mutation/set.json"

// KindClean is a real page with no injected bug. Its Report causes are counted
// per page, unlabelled: natural engine differences on real pages are not
// known to be wrong, so they are never called false alarms.
const KindClean Kind = "clean"

// MutationQuota is the fewest effective mutants an operator needs in each
// engine pair for its recall to be reported without a mark.
const MutationQuota = 50

// MutationInfo traces a mutation set to its inputs: the site list, the
// training list it excludes, the injected script and the sessions.
type MutationInfo struct {
	Sites          string         `json:"sites"`          // the site list's path
	SitesSHA256    string         `json:"sitesSha256"`    // its bytes' hash: the list's version
	SitesGenerated string         `json:"sitesGenerated"` // when `sites` wrote it
	SitesRejected  map[string]int `json:"sitesRejected"`  // its rejection counts
	TrainingSHA256 string         `json:"trainingSha256"` // assets/model/training-sites.txt
	MutateJSSHA256 string         `json:"mutateJsSha256"` // internal/groundtruth/inject/mutate.js
	// Excluded are the sites a session left out, with the reason.
	Excluded map[string]string `json:"excluded"`
	// Ineffective counts mutants that moved nothing, by operator and engine:
	// counted, and left out of recall.
	Ineffective map[string]map[string]int `json:"ineffective"`
	// Sessions are the first and last session dates of the run the manifest
	// was built from.
	FirstSession string `json:"firstSession"`
	LastSession  string `json:"lastSession"`
}

// MutationInputs are the files a mutation set is traced to.
type MutationInputs struct {
	Sites    string // bench/sets/mutation/sites.json
	Training string // assets/model/training-sites.txt
	MutateJS string // internal/groundtruth/inject/mutate.js
}

// mutantLabel is the part of a mutant's labels.json the benchmark reads.
type mutantLabel struct {
	Op        string    `json:"op"`
	Effective bool      `json:"effective"`
	Positives []string  `json:"positives"`
	Causes    *[]string `json:"causes,omitempty"`
}

func readMutantLabel(dir string) (mutantLabel, error) {
	var l mutantLabel
	b, err := os.ReadFile(filepath.Join(dir, "labels.json"))
	if err != nil {
		return l, err
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return l, fmt.Errorf("%s/labels.json: %w", dir, err)
	}
	return l, nil
}

func fileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("bench: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// MutationSet builds the mutation set's manifest from one run's session
// directory (design decision 5 of benchmark-mutation-recall): one bug case per
// effective mutant, whose expected elements are its label's positive elements
// and whose category is its operator; one clean case per site that finished;
// the ineffective mutants and the excluded sites counted in the provenance.
func MutationSet(run string, in MutationInputs) (*Set, error) {
	set := &Set{
		Name: "mutation", Version: "1", Source: "mutation",
		Description: "Bugs injected by `omnisnap-lab mutate` into real sites that share no domain or brand with the training crawl, in Firefox and WebKit, compared with a clean Chrome capture from the same session. Written by `omnisnap-lab bench mutation-set` after the run.",
	}
	info := &MutationInfo{Sites: filepath.ToSlash(in.Sites), Excluded: map[string]string{}, Ineffective: map[string]map[string]int{}}
	var err error
	if info.SitesSHA256, err = fileSHA256(in.Sites); err != nil {
		return nil, err
	}
	if info.TrainingSHA256, err = fileSHA256(in.Training); err != nil {
		return nil, err
	}
	if info.MutateJSSHA256, err = fileSHA256(in.MutateJS); err != nil {
		return nil, err
	}
	var list groundtruth.SiteList
	b, err := os.ReadFile(in.Sites)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("bench: %s: %w", in.Sites, err)
	}
	info.SitesGenerated, info.SitesRejected = list.Generated, list.Rejected
	for _, site := range groundtruth.SortedSites(list.Sites) {
		rec, ok, err := groundtruth.ReadSession(run, site.Slug)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue // not reached, or interrupted: not in this run
		}
		if info.FirstSession == "" || rec.Date < info.FirstSession {
			info.FirstSession = rec.Date
		}
		if rec.Date > info.LastSession {
			info.LastSession = rec.Date
		}
		if rec.Status == groundtruth.SessionExcluded {
			info.Excluded[site.Slug] = rec.Reason
			continue
		}
		ref := filepath.ToSlash(in.Sites) + "#" + site.Slug
		set.Cases = append(set.Cases, Case{
			ID: site.Slug, Page: site.Slug, Kind: KindClean,
			Provenance: Provenance{Source: "mutation", Origin: OriginExternal, Ref: ref, Licence: "third-party page, captured and not redistributed"},
		})
		entries, err := os.ReadDir(filepath.Join(run, site.Slug))
		if err != nil {
			return nil, fmt.Errorf("bench: %w", err)
		}
		for _, e := range entries {
			if !e.IsDir() || !strings.HasPrefix(e.Name(), site.Slug+"~") {
				continue
			}
			parts := strings.Split(e.Name(), "~")
			if len(parts) != 3 {
				continue
			}
			engine := parts[1]
			l, err := readMutantLabel(filepath.Join(run, site.Slug, e.Name()))
			if errors.Is(err, os.ErrNotExist) {
				continue // the injection failed: no mutant
			}
			if err != nil {
				return nil, fmt.Errorf("bench: %w", err)
			}
			op := l.Op
			if op == "" {
				op = "unknown"
			}
			// A mutant the lab could not diff (no causes key) stays a case:
			// scoring finds no findings.json and lists it as missing.
			if !l.Effective {
				if info.Ineffective[op] == nil {
					info.Ineffective[op] = map[string]int{}
				}
				info.Ineffective[op][engine]++
				continue
			}
			set.Cases = append(set.Cases, Case{
				ID: e.Name(), Page: site.Slug + "/" + e.Name(), Kind: KindBug,
				Engine: discovery.FamilyOf(engine), Expect: l.Positives, Category: op,
				Provenance: Provenance{Source: "mutation", Origin: OriginExternal, Ref: ref, Licence: "third-party page, captured and not redistributed"},
			})
		}
	}
	sort.SliceStable(set.Cases, func(i, j int) bool { return set.Cases[i].ID < set.Cases[j].ID })
	if len(set.Cases) == 0 {
		return nil, fmt.Errorf("bench: %s has no finished session", run)
	}
	set.Mutation = info
	if err := set.Validate(); err != nil {
		return nil, err
	}
	return set, nil
}

// scoreMutant reads one run's mutant: the pair its findings.json holds (the
// mutant against the baseline's clean capture) and the cause ids its label
// marks positive. A mutant that moved nothing in this run has no positives,
// so it counts as missed there and its case as unstable. The captures it
// returns let the stability check match causes between runs.
func scoreMutant(dir string, engines map[string]Engine) (CaseRun, map[string]Captures, error) {
	l, err := readMutantLabel(dir)
	if err != nil {
		return CaseRun{}, nil, err
	}
	b, err := os.ReadFile(filepath.Join(dir, "findings.json"))
	if err != nil {
		return CaseRun{}, nil, err
	}
	var f pipeline.FindingsFile
	if err := json.Unmarshal(b, &f); err != nil {
		return CaseRun{}, nil, fmt.Errorf("%s/findings.json: %w", dir, err)
	}
	if len(f.Pairs) != 1 {
		return CaseRun{}, nil, fmt.Errorf("%s/findings.json: %d pairs, want 1", dir, len(f.Pairs))
	}
	p := f.Pairs[0]
	cr := CaseRun{Baseline: p.Baseline, BaselineFamily: discovery.FamilyOf(p.Baseline), CaptureMS: map[string]int64{}, Positives: map[string]bool{}}
	if l.Effective && l.Causes != nil {
		for _, id := range *l.Causes {
			cr.Positives[id] = true
		}
	}
	cr.Pairs = []PairRun{{Engine: p.Engine, Family: discovery.FamilyOf(p.Engine), Causes: p.Causes}}
	page := filepath.Dir(dir)
	caps := Captures{BaselineEngine: p.Baseline}
	caps.A, _ = ReadCapture(filepath.Join(page, p.Baseline+"-a.json"))
	caps.A2, _ = ReadCapture(filepath.Join(page, p.Baseline+"-b.json"))
	caps.B, _ = ReadCapture(filepath.Join(dir, p.Engine+"-a.json"))
	if caps.B != nil {
		if e, ok := engines[p.Engine]; !ok || (e.Version == "" && caps.B.Meta.Version != "") {
			engines[p.Engine] = Engine{ID: p.Engine, Family: discovery.FamilyOf(p.Engine), Version: caps.B.Meta.Version}
		}
	}
	return cr, map[string]Captures{p.Engine: caps}, nil
}

// SessionDates are the first and last session dates in one run's directory.
func SessionDates(run string) (first, last string, err error) {
	entries, err := os.ReadDir(run)
	if err != nil {
		return "", "", fmt.Errorf("bench: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		rec, ok, err := groundtruth.ReadSession(run, e.Name())
		if err != nil {
			return "", "", err
		}
		if !ok {
			continue
		}
		if first == "" || rec.Date < first {
			first = rec.Date
		}
		if rec.Date > last {
			last = rec.Date
		}
	}
	if first == "" {
		return "", "", fmt.Errorf("bench: %s has no finished session", run)
	}
	return first, last, nil
}
