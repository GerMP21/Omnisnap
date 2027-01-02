package bench

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// CaptureFile is <bundles>/capture.json: the build `bench run` captured
// with. Mutation sessions record theirs in each site's session.json instead.
const CaptureFile = "capture.json"

// CaptureBuild is b as a capture build.
func (b Build) CaptureBuild() groundtruth.CaptureBuild {
	return groundtruth.CaptureBuild{Version: b.Version, Commit: b.Commit, Dirty: b.Dirty}
}

// WriteCaptureBuild writes <bundles>/capture.json.
func WriteCaptureBuild(bundles string, b groundtruth.CaptureBuild) error {
	if err := os.MkdirAll(bundles, 0o755); err != nil {
		return fmt.Errorf("bench: %w", err)
	}
	return fsutil.WriteAtomic(filepath.Join(bundles, CaptureFile), func(w io.Writer) error {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(b)
	})
}

// ReadCaptureBuild reads <bundles>/capture.json; nil when there is none.
func ReadCaptureBuild(bundles string) (*groundtruth.CaptureBuild, error) {
	b, err := os.ReadFile(filepath.Join(bundles, CaptureFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	var cb groundtruth.CaptureBuild
	if err := json.Unmarshal(b, &cb); err != nil {
		return nil, fmt.Errorf("bench: %s: %w", filepath.Join(bundles, CaptureFile), err)
	}
	return &cb, nil
}

// CaptureEntry is one build that captured some of a report's case runs
// (report.json's capture field). An entry with an empty commit counts the
// case runs whose bundles name no build.
type CaptureEntry struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Dirty   bool   `json:"dirty"`
	Stamped bool   `json:"stamped,omitempty"`
	// CaseRuns counts case runs: a case captured in two runs counts twice.
	CaseRuns int `json:"caseRuns"`
}

// CaptureEntries lists the builds that captured the scored case runs, or nil
// when the scoring build captured every one of them. A case's build is its
// site's session.json, else the bundles' capture.json.
func CaptureEntries(set *Set, runs []string, bundles string, outcomes []CaseOutcome, scoring Build) ([]CaptureEntry, error) {
	top, err := ReadCaptureBuild(bundles)
	if err != nil {
		return nil, err
	}
	sessions := map[string]*groundtruth.CaptureBuild{} // run/site -> build
	count := map[groundtruth.CaptureBuild]int{}
	for _, o := range outcomes {
		if o.Missing {
			continue
		}
		site := caseSite(set, o.Case)
		for _, run := range runs {
			key := filepath.Join(run, site)
			cb, seen := sessions[key]
			if !seen {
				if rec, ok, err := groundtruth.ReadSession(run, site); err != nil {
					return nil, err
				} else if ok {
					cb = rec.Capture
				}
				sessions[key] = cb
			}
			if cb == nil {
				cb = top
			}
			if cb == nil {
				cb = &groundtruth.CaptureBuild{}
			}
			count[*cb]++
		}
	}
	own := scoring.CaptureBuild()
	var out []CaptureEntry
	foreign := false
	for cb, n := range count {
		if cb.Commit != own.Commit || cb.Dirty != own.Dirty || cb.Stamped {
			foreign = true
		}
		out = append(out, CaptureEntry{Version: cb.Version, Commit: cb.Commit, Dirty: cb.Dirty, Stamped: cb.Stamped, CaseRuns: n})
	}
	if !foreign {
		return nil, nil
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Commit != b.Commit {
			return a.Commit < b.Commit
		}
		if a.Stamped != b.Stamped {
			return !a.Stamped
		}
		return !a.Dirty && b.Dirty
	})
	return out, nil
}

// caseSite is the directory of a case's site inside a run: a mutant lives
// under its page's directory (<site>/<mutant>), every other case in its own.
func caseSite(set *Set, c Case) string {
	if set.Source == "mutation" {
		site, _, _ := strings.Cut(c.Page, "/")
		return site
	}
	return c.ID
}
