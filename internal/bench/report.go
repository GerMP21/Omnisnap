package bench

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/fsutil"
)

// ReportSchema names the report format (bench/report.schema.json).
const ReportSchema = "bench-report/1"

// Report is one benchmark run: what was measured, on what, and the results
// per set. Apart from Date and the measured times, two scorings of the same
// bundles with the same binary give the same report.
type Report struct {
	Schema   string `json:"schema"`
	Date     string `json:"date"`
	Omnisnap Build  `json:"omnisnap"`
	// Capture lists the builds that captured the bundles, when any of them
	// is not the scoring build (reuse-benchmark-captures).
	Capture []CaptureEntry `json:"capture,omitempty"`
	Command string         `json:"command"`
	Machine Machine        `json:"machine"`
	Engines []Engine       `json:"engines"`
	Runs    int            `json:"runs"`
	// Workers is how many sites were scored at once, when more than one:
	// the diff-and-triage times were then measured in parallel.
	Workers int         `json:"workers,omitempty"`
	Sets    []SetReport `json:"sets"`
}

// Build identifies the code that produced the numbers.
type Build struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	// Dirty marks a tree with uncommitted changes: its numbers come from
	// code that no commit holds.
	Dirty bool `json:"dirty"`
}

// Machine is where the run took place.
type Machine struct {
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	CPU      string `json:"cpu"`
	CPUs     int    `json:"cpus"`
	MemoryMB int64  `json:"memoryMB"`
	CI       bool   `json:"ci"`
}

// SetReport is one set's results.
type SetReport struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Source   string   `json:"source"`
	Manifest string   `json:"manifestSha256"`
	Cases    int      `json:"cases"`
	Missing  []string `json:"missing"`
	// Metrics are the first run's: what a user sees on one run.
	Metrics   Metrics      `json:"metrics"`
	Worst     *Worst       `json:"worst,omitempty"`
	Stability Stability    `json:"stability"`
	Timing    Timing       `json:"timing"`
	Results   []CaseResult `json:"results"`
	// Mutation is a mutation set's provenance, and RunDates each run's
	// first and last session dates ("2026-12-16 to 2026-12-17").
	Mutation *MutationInfo `json:"mutation,omitempty"`
	RunDates []string      `json:"runDates,omitempty"`
	// Precision is a labelled set's precision, from its labels.json.
	Precision *LabelledPrecision `json:"precision,omitempty"`
}

// CaseResult is one case's score in each run.
type CaseResult struct {
	ID       string      `json:"id"`
	Kind     Kind        `json:"kind"`
	Category string      `json:"category,omitempty"`
	Missing  bool        `json:"missing,omitempty"`
	Runs     []CaseScore `json:"runs,omitempty"`
	Stable   *bool       `json:"stable,omitempty"`
	Engine   string      `json:"engine,omitempty"`
	Expect   []string    `json:"expect,omitempty"`
	Budget   *int        `json:"budget,omitempty"`
	Split    string      `json:"split,omitempty"`
	Source   string      `json:"source"`
	Origin   Origin      `json:"origin"`
	Ref      string      `json:"ref,omitempty"`
}

// SetResult builds a set's report from its outcomes over runs runs.
func SetResult(set *Set, outcomes []CaseOutcome, runs int) SetReport {
	labelled := len(set.Labels) > 0
	r := SetReport{Name: set.Name, Version: set.Version, Source: set.Source, Manifest: set.Hash,
		Cases: len(set.Cases), Missing: []string{}}
	var perRun []Metrics
	for i := 0; i < runs; i++ {
		perRun = append(perRun, Aggregate(outcomes, i, labelled))
	}
	if len(perRun) > 0 {
		r.Metrics = perRun[0]
	}
	r.Worst = WorstOf(perRun)
	r.Stability = StabilityOf(outcomes, runs)
	r.Timing = TimingOf(outcomes)
	for _, o := range outcomes {
		c := o.Case
		cr := CaseResult{ID: c.ID, Kind: c.Kind, Category: c.Category, Missing: o.Missing, Runs: o.Runs,
			Engine: string(c.Engine), Expect: c.Expect, Budget: c.Budget, Split: c.Split,
			Source: c.Provenance.Source, Origin: c.Provenance.Origin, Ref: c.Provenance.Ref}
		if o.Missing {
			r.Missing = append(r.Missing, c.ID)
		} else if runs > 1 {
			stable := len(o.Changes) == 0
			cr.Stable = &stable
		}
		r.Results = append(r.Results, cr)
	}
	return r
}

// BuildInfo identifies the running binary: the commit Go stamped into it
// and whether its tree was modified, or the repository's when it has none
// (go run). The version is `git describe` of that commit: Go's own stamp is
// a pseudo-version naming the next patch release, which does not exist.
func BuildInfo(repo string) Build {
	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	b := Build{}
	stamped := ""
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "(devel)" {
			stamped = v
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				b.Commit = s.Value
			case "vcs.modified":
				b.Dirty = s.Value == "true"
			}
		}
	}
	if b.Commit == "" {
		b.Commit = git("rev-parse", "HEAD")
		b.Dirty = git("status", "--porcelain", "--untracked-files=no") != ""
	}
	if b.Commit != "" {
		b.Version = git("describe", "--tags", "--always", b.Commit)
	}
	switch {
	case b.Version != "":
	case stamped != "":
		b.Version = stamped
	default:
		b.Version = "dev"
	}
	return b
}

// ThisMachine describes the machine the command runs on.
func ThisMachine() Machine {
	m := Machine{OS: runtime.GOOS, Arch: runtime.GOARCH, CPUs: runtime.NumCPU(),
		CI: os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != ""}
	m.CPU = procField("/proc/cpuinfo", "model name")
	if kb := procField("/proc/meminfo", "MemTotal"); kb != "" {
		if n, err := strconv.ParseInt(strings.Fields(kb)[0], 10, 64); err == nil {
			m.MemoryMB = n / 1024
		}
	}
	if m.CPU == "" {
		m.CPU = "unknown"
	}
	return m
}

// procField reads the first "key: value" line of a /proc file.
func procField(path, key string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// NewReport starts a report dated now.
func NewReport(command string, build Build, machine Machine, engines []Engine, runs int, now time.Time) *Report {
	return &Report{Schema: ReportSchema, Date: now.UTC().Format(time.RFC3339), Omnisnap: build,
		Command: command, Machine: machine, Engines: engines, Runs: runs}
}

// JSON encodes a report as it is written to report.json.
func (r *Report) JSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, fmt.Errorf("bench: report: %w", err)
	}
	return buf.Bytes(), nil
}

// Score scores bundles already on disk (`omnisnap-lab bench score`): every
// run under bundles, every case of the set at setDir, workers sites at once.
// repo is where the fallback version and commit are read.
func Score(setDir, bundles, command, repo string, now time.Time, workers int) (*Report, error) {
	set, err := Load(setDir)
	if err != nil {
		return nil, err
	}
	runs, err := RunDirs(bundles)
	if err != nil {
		return nil, err
	}
	outcomes, engines, err := ScoreBundlesParallel(set, runs, workers)
	if err != nil {
		return nil, err
	}
	build := BuildInfo(repo)
	r := NewReport(command, build, ThisMachine(), engines, len(runs), now)
	if workers > 1 {
		r.Workers = workers
	}
	if r.Capture, err = CaptureEntries(set, runs, bundles, outcomes, build); err != nil {
		return nil, err
	}
	sr := SetResult(set, outcomes, len(runs))
	if set.Source == "labelled" {
		if sr.Precision, err = scoreLabels(setDir, outcomes); err != nil {
			return nil, err
		}
	}
	if set.Mutation != nil {
		sr.Mutation = set.Mutation
		for _, run := range runs {
			first, last, err := SessionDates(run)
			if err != nil {
				return nil, err
			}
			sr.RunDates = append(sr.RunDates, first+" to "+last)
		}
	}
	r.Sets = []SetReport{sr}
	return r, nil
}

// WriteReport writes report.json and report.md into dir.
func WriteReport(dir string, r *Report) error {
	r.finish()
	js, err := r.JSON()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, b := range map[string][]byte{"report.json": js, "report.md": r.Markdown()} {
		if err := fsutil.WriteAtomic(filepath.Join(dir, name), func(w io.Writer) error {
			_, err := w.Write(b)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
