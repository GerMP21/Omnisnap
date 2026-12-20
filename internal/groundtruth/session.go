package groundtruth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/GerMP21/Omnisnap/internal/fsutil"
)

// Benchmark sessions (capability mutation-benchmark): each site is captured
// clean in every engine and mutated in the same session, before the next site
// starts, so a site that changes between its clean captures and its mutants
// cannot be miscounted. The capture and the mutation are injected, so the
// resume policy is testable without a browser or the network.

// SessionFile is <out>/<slug>/session.json, written when a site's session
// ends. A site directory without it is an interrupted session.
const SessionFile = "session.json"

// Session outcomes.
const (
	SessionDone     = "done"
	SessionExcluded = "excluded"
)

// CaptureBuild is the lab build that captured a site's bundles
// (reuse-benchmark-captures): a later build may score them again only when
// `bench reuse-check` finds nothing on the capture side changed since it.
type CaptureBuild struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	// Dirty marks a build from a tree with uncommitted changes.
	Dirty bool `json:"dirty"`
	// Stamped marks a build recorded after the capture by `bench stamp`, from
	// the binary the owner says captured the site, not by the capture itself.
	Stamped bool `json:"stamped,omitempty"`
}

// SessionRecord is a finished site's session.json.
type SessionRecord struct {
	URL      string `json:"url"`
	Status   string `json:"status"`           // done or excluded
	Reason   string `json:"reason,omitempty"` // why an excluded site was left out
	Started  string `json:"started"`          // RFC 3339, UTC
	Finished string `json:"finished"`
	// Date is the session's day (UTC): the clean captures and the mutants of
	// the site share it.
	Date string `json:"date"`
	// Nodes is each engine's node count in its clean run a.
	Nodes map[string]int `json:"nodes,omitempty"`
	// Mutants is each mutated engine's tally, or why it has none.
	Mutants map[string]SessionMutants `json:"mutants,omitempty"`
	// Capture is the build that captured the site; absent in sessions
	// written before it was recorded.
	Capture *CaptureBuild `json:"capture,omitempty"`
}

// SessionMutants is one engine's mutation result in a session.
type SessionMutants struct {
	Mutants   int    `json:"mutants"`
	Effective int    `json:"effective"`
	Error     string `json:"error,omitempty"`
}

// SessionOutcome is what a site's session step reports.
type SessionOutcome struct {
	Excluded bool
	Reason   string
	Nodes    map[string]int
	Mutants  map[string]SessionMutants
}

// SessionStep captures one site clean and mutates it.
type SessionStep func(ctx context.Context, s Site) (SessionOutcome, error)

// SessionOptions describe one benchmark run.
type SessionOptions struct {
	Out   string
	Limit int // 0: every site
	Guard DiskGuard
	Now   func() time.Time // the clock; nil is time.Now
	// Build is written into every session.json as the capture build.
	Build *CaptureBuild
}

// SessionResult is a run's tally.
type SessionResult struct {
	Done, Excluded, Skipped, Restarted int
}

// ReadSession reads a site's session.json; ok is false when the session has
// not finished.
func ReadSession(out, slug string) (SessionRecord, bool, error) {
	b, err := os.ReadFile(filepath.Join(out, slug, SessionFile))
	if errors.Is(err, os.ErrNotExist) {
		return SessionRecord{}, false, nil
	}
	if err != nil {
		return SessionRecord{}, false, fmt.Errorf("groundtruth: %w", err)
	}
	var r SessionRecord
	if err := json.Unmarshal(b, &r); err != nil {
		return SessionRecord{}, false, fmt.Errorf("groundtruth: %s/%s: %w", slug, SessionFile, err)
	}
	return r, true, nil
}

// NodesAgree applies the spec's rule for clean captures: the engines' node
// counts may differ by at most 20% of the largest. It returns the reason when
// they do not.
func NodesAgree(nodes map[string]int) (string, bool) {
	lo, hi := -1, 0
	var loID, hiID string
	for id, n := range nodes {
		if lo < 0 || n < lo {
			lo, loID = n, id
		}
		if n > hi {
			hi, hiID = n, id
		}
	}
	if hi == 0 || float64(hi-lo) <= 0.2*float64(hi) {
		return "", true
	}
	return fmt.Sprintf("engines disagree: %s %d nodes, %s %d", loID, lo, hiID, hi), false
}

// RunSessions walks the sites in rank order. A site with a session.json is
// skipped; a site directory without one is an interrupted session, removed and
// started again whole. A step error leaves the site excluded with the error as
// its reason; a cancelled context stops the run with nothing written for the
// current site, so the next run starts it again.
func RunSessions(ctx context.Context, sites []Site, o SessionOptions, step SessionStep, logf func(format string, args ...any)) (SessionResult, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	if err := EnsureOut(o.Out); err != nil {
		return SessionResult{}, err
	}
	var res SessionResult
	plan := CrawlPlan(sites, CrawlOptions{Limit: o.Limit})
	for i, s := range plan {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		if _, done, err := ReadSession(o.Out, s.Slug); err != nil {
			return res, err
		} else if done {
			res.Skipped++
			continue
		}
		dir := filepath.Join(o.Out, s.Slug)
		if _, err := os.Stat(dir); err == nil {
			logf("[%d/%d] %s: interrupted session, starting it again", i+1, len(plan), s.Slug)
			if err := os.RemoveAll(dir); err != nil {
				return res, fmt.Errorf("groundtruth: %w", err)
			}
			res.Restarted++
		}
		d := o.Guard.Check(o.Out)
		if d.Err != nil {
			return res, d.Err
		}
		if d.Stop {
			return res, fmt.Errorf("groundtruth: sessions stopped: %.1f GB free, below the %.0f GB floor (finished sites are kept)", d.FreeGB, maxF(o.Guard.StopGB, 5))
		}
		if d.Warn {
			logf("warning: %.1f GB free; the run stops below %.0f GB", d.FreeGB, maxF(o.Guard.StopGB, 5))
		}
		logf("[%d/%d] %s", i+1, len(plan), s.URL)
		started := now().UTC()
		outcome, err := step(ctx, s)
		if ctx.Err() != nil {
			// Interrupted mid-site: leave no session.json, so the next run
			// discards the partial directory and starts the site again.
			return res, ctx.Err()
		}
		rec := SessionRecord{
			URL: s.URL, Status: SessionDone,
			Started: started.Format(time.RFC3339), Date: started.Format("2006-01-02"),
			Nodes: outcome.Nodes, Mutants: outcome.Mutants, Capture: o.Build,
		}
		switch {
		case err != nil:
			rec.Status, rec.Reason = SessionExcluded, err.Error()
		case outcome.Excluded:
			rec.Status, rec.Reason = SessionExcluded, outcome.Reason
		}
		rec.Finished = now().UTC().Format(time.RFC3339)
		if err := writeSession(dir, rec); err != nil {
			return res, err
		}
		if rec.Status == SessionExcluded {
			logf("  excluded: %s", rec.Reason)
			res.Excluded++
			continue
		}
		res.Done++
	}
	return res, nil
}

// WriteSession rewrites a finished site's session.json (bench stamp).
func WriteSession(out, slug string, rec SessionRecord) error {
	return writeSession(filepath.Join(out, slug), rec)
}

func writeSession(dir string, rec SessionRecord) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("groundtruth: %w", err)
	}
	return fsutil.WriteAtomic(filepath.Join(dir, SessionFile), func(w io.Writer) error {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(rec)
	})
}
