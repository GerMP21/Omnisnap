package merge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// makeBundle writes a small bundle for one host.
func makeBundle(t *testing.T, dir, hostID, osName, engine string, report int, mutate func(*schema.Summary)) Bundle {
	t.Helper()
	vp := schema.Viewport{Width: 1280, Height: 800, DeviceScaleFactor: 1}
	j := schema.Job{Pages: []schema.PageRef{{URL: "https://example.com/", Slug: "home"}}, Viewport: &vp}
	s := schema.NewSummary("dev", j)
	s.Generated = time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	s.Hosts = []schema.Host{{Machine: schema.Machine{OS: osName, Arch: "amd64", ID: hostID}}}
	s.Results = []schema.Result{{
		Host:     schema.Machine{OS: osName, Arch: "amd64", ID: hostID},
		Page:     schema.ResultPage{Slug: "home", URL: "https://example.com/"},
		Baseline: schema.ResultBaseline{Engine: "chrome", Version: "157"},
		Engine:   schema.ResultEngine{Engine: engine, Family: schema.FamilyBlink, Version: "157", Profile: schema.ProfileFresh},
		Status:   schema.StatusOK,
		Warnings: []string{},
		Stats:    schema.Stats{MatchRate: 1, Report: report, Info: 0},
		Shots: &schema.Shots{
			Baseline: schema.ShotRef{Src: "home/chrome-a.png", W: 1280, H: 900},
			Engine:   schema.ShotRef{Src: "home/" + engine + "-a.png", W: 1280, H: 900},
		},
		Findings: "home/findings.json",
		Causes:   []schema.Cause{},
		Intent:   []schema.IntentViolation{},
		Blocked:  schema.Sides{Baseline: []string{}, Engine: []string{}},
		Dynamic:  schema.Sides{Baseline: []string{}, Engine: []string{}},
	}}
	s.Pages = []schema.PageTotal{{Slug: "home", URL: "https://example.com/", Report: report}}
	if mutate != nil {
		mutate(&s)
	}
	if err := os.MkdirAll(filepath.Join(dir, "home"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"chrome-a.png", engine + "-a.png", "findings.json"} {
		if err := os.WriteFile(filepath.Join(dir, "home", f), []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return Bundle{Dir: dir, Summary: s}
}

func TestMergeThreeHosts(t *testing.T) {
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 2, nil)
	w := makeBundle(t, t.TempDir(), "windows", "windows", "edge", 1, nil)
	mac := makeBundle(t, t.TempDir(), "macos", "darwin", "safari", 3, nil)
	out := t.TempDir()
	m, err := Merge([]Bundle{u, w, mac}, Options{Out: out, RenameHosts: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Summary.Hosts) != 3 || len(m.Summary.Results) != 3 {
		t.Fatalf("hosts %d, results %d; want 3 and 3", len(m.Summary.Hosts), len(m.Summary.Results))
	}
	// Sorted by page, host, engine: macos, ubuntu, windows.
	if got := []string{m.Summary.Results[0].Host.ID, m.Summary.Results[1].Host.ID, m.Summary.Results[2].Host.ID}; strings.Join(got, ",") != "macos,ubuntu,windows" {
		t.Errorf("host order %v", got)
	}
	r := m.Summary.Results[0]
	if r.Shots.Baseline.Src != "macos/home/chrome-a.png" || r.Findings != "macos/home/findings.json" {
		t.Errorf("paths not rewritten: %+v, %q", r.Shots, r.Findings)
	}
	// Page totals sum across hosts.
	if len(m.Summary.Pages) != 1 || m.Summary.Pages[0].Report != 6 {
		t.Errorf("pages %+v; want one page with 6 Report causes", m.Summary.Pages)
	}
	// Every page file is copied once, under its host.
	if len(m.Copies) != 9 {
		t.Errorf("%d copies; want 9", len(m.Copies))
	}
	for _, c := range m.Copies {
		if !strings.HasPrefix(c.Dst, out) {
			t.Errorf("copy %s outside the output", c.Dst)
		}
	}
}

// Backlog B55: a result may show an engine's second run. Its picture comes
// along and the merged report points at it.
func TestMergeKeepsTheSecondRunsPicture(t *testing.T) {
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 1, func(s *schema.Summary) {
		s.Results[0].Shots.Engine.Src = "home/firefox-b.png"
	})
	if err := os.WriteFile(filepath.Join(u.Dir, "home", "firefox-b.png"), []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	mac := makeBundle(t, t.TempDir(), "macos", "darwin", "safari", 1, nil)
	out := t.TempDir()
	m, err := Merge([]Bundle{u, mac}, Options{Out: out})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range m.Summary.Results {
		if r.Engine.Engine == "firefox" && r.Shots.Engine.Src != "ubuntu/home/firefox-b.png" {
			t.Errorf("engine shot %q", r.Shots.Engine.Src)
		}
	}
	if !slices.ContainsFunc(m.Copies, func(c Copy) bool { return c.Dst == filepath.Join(out, "ubuntu", "home", "firefox-b.png") }) {
		t.Errorf("the second run's picture is not copied: %v", m.Copies)
	}
}

// backlog B32: inputs with different engines, outputs and tool versions merge
// to byte-identical summaries in every order. The merged job lists every
// host's engines in the order first seen (inputs by host id), names the merge
// as its output, and the tool is the newest.
func TestMergeOrderIndependent(t *testing.T) {
	with := func(engines []string, output, version string) func(*schema.Summary) {
		return func(s *schema.Summary) {
			s.Job.Engines = engines
			s.Job.Output = output
			s.Tool.Version = version
		}
	}
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 2, with([]string{"chrome", "firefox"}, "ubuntu-out", "0.3.0-rc.10"))
	w := makeBundle(t, t.TempDir(), "windows", "windows", "edge", 1, with([]string{"chrome", "edge"}, "win-out", "0.3.0-rc.2"))
	mac := makeBundle(t, t.TempDir(), "macos", "darwin", "safari", 3, with([]string{"chrome", "safari", "firefox"}, "mac-out", "0.3.0"))
	var first []byte
	for _, order := range [][]Bundle{{u, w, mac}, {mac, u, w}, {w, mac, u}, {w, u, mac}} {
		m, err := Merge(order, Options{Out: "merged"})
		if err != nil {
			t.Fatal(err)
		}
		j, _ := json.Marshal(m.Summary)
		if first == nil {
			first = j
			if got := strings.Join(m.Summary.Job.Engines, ","); got != "chrome,safari,firefox,edge" {
				t.Errorf("merged engines %s; want chrome,safari,firefox,edge (macos, ubuntu, windows)", got)
			}
			if m.Summary.Job.Output != "merged" {
				t.Errorf("merged output %q; want the merge's own", m.Summary.Job.Output)
			}
			if m.Summary.Tool.Version != "0.3.0" {
				t.Errorf("merged tool %q; want the newest, 0.3.0", m.Summary.Tool.Version)
			}
			continue
		}
		if string(j) != string(first) {
			t.Errorf("merge is order-dependent:\n%s\n%s", first, j)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		lo, hi string
	}{
		{"0.3.0-rc.2", "0.3.0"},
		{"0.3.0-rc.2", "0.3.0-rc.10"},
		{"0.2.9", "0.3.0-rc.1"},
		{"0.3.0", "0.10.0"},
		{"0.3.0-rc.1", "0.3.0-rc.1.1"},
		{"0.3.0-1", "0.3.0-rc"},
		{"0.1.0", "dev"},    // numbers before words: a source build sorts after releases
		{"0.3.0", "v0.3.0"}, // equal versions: the whole string decides, so the order is total
	} {
		if compareVersions(c.lo, c.hi) >= 0 || compareVersions(c.hi, c.lo) <= 0 {
			t.Errorf("compareVersions(%q, %q) = %d, reverse %d; want %q before %q", c.lo, c.hi, compareVersions(c.lo, c.hi), compareVersions(c.hi, c.lo), c.lo, c.hi)
		}
	}
	if compareVersions("0.3.0", "0.3.0") != 0 {
		t.Error("a version is not equal to itself")
	}
}

// backlog B33: a renamed id is never an input's own nor one already given.
func TestRenameHostsReservesInputIDs(t *testing.T) {
	a1 := makeBundle(t, filepath.Join(t.TempDir(), "1"), "a", "linux", "firefox", 1, nil)
	a2 := makeBundle(t, filepath.Join(t.TempDir(), "2"), "a", "linux", "firefox", 1, nil)
	a3 := makeBundle(t, filepath.Join(t.TempDir(), "3"), "a-2", "linux", "firefox", 1, nil)
	m, err := Merge([]Bundle{a3, a2, a1}, Options{Out: "out", RenameHosts: true})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, h := range m.Summary.Hosts {
		ids = append(ids, h.ID)
	}
	if got := strings.Join(ids, ","); got != "a,a-2,a-3" {
		t.Errorf("hosts %s; want a,a-2,a-3", got)
	}
	dst := map[string]bool{}
	for _, c := range m.Copies {
		if dst[c.Dst] {
			t.Errorf("two copies to %s", c.Dst)
		}
		dst[c.Dst] = true
	}
	if len(dst) != 9 {
		t.Errorf("%d destinations; want 9 (three files per host)", len(dst))
	}
}

// backlog B33: Apply refuses a plan that writes one destination twice, before
// writing anything.
func TestApplyRefusesADuplicateDestination(t *testing.T) {
	src := t.TempDir()
	out := t.TempDir()
	one, two := filepath.Join(src, "one"), filepath.Join(src, "two")
	_ = os.WriteFile(one, []byte("one"), 0o644)
	_ = os.WriteFile(two, []byte("two"), 0o644)
	dst := filepath.Join(out, "h", "f")
	_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	_ = os.WriteFile(dst, []byte("before"), 0o644)
	err := Apply(Merged{Copies: []Copy{{Src: one, Dst: dst}, {Src: two, Dst: dst}}}, out, func(string, schema.Summary) error {
		t.Error("summary written for a refused plan")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), one) || !strings.Contains(err.Error(), two) {
		t.Errorf("err = %v; want both sources named", err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "before" {
		t.Errorf("destination is %q; want it unchanged", b)
	}
}

func TestMergeConflicts(t *testing.T) {
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 1, nil)
	other := makeBundle(t, t.TempDir(), "windows", "windows", "edge", 1, nil)
	other.Summary.Job.Viewport.Width = 1024
	if _, err := Merge([]Bundle{u, other}, Options{Out: "out"}); err == nil || !strings.Contains(err.Error(), "job") {
		t.Errorf("different job: err = %v; want a job conflict", err)
	}
	dup := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 1, nil)
	if _, err := Merge([]Bundle{u, dup}, Options{Out: "out"}); err == nil || !strings.Contains(err.Error(), "ubuntu") {
		t.Errorf("duplicate host: err = %v; want a host-id conflict", err)
	}
	m, err := Merge([]Bundle{u, dup}, Options{Out: "out", RenameHosts: true})
	if err != nil {
		t.Fatal(err)
	}
	ids := m.Summary.Hosts[0].ID + "," + m.Summary.Hosts[1].ID
	if ids != "ubuntu,ubuntu-2" {
		t.Errorf("renamed hosts %q; want ubuntu,ubuntu-2", ids)
	}
}

func TestApplyWritesFilesAndSummary(t *testing.T) {
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 1, nil)
	out := t.TempDir()
	m, err := Merge([]Bundle{u}, Options{Out: out})
	if err != nil {
		t.Fatal(err)
	}
	var wrote schema.Summary
	if err := Apply(m, out, func(dir string, s schema.Summary) error {
		wrote = s
		b, _ := json.Marshal(s)
		return os.WriteFile(filepath.Join(dir, "summary.json"), b, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"ubuntu/home/chrome-a.png", "ubuntu/home/findings.json", "summary.json"} {
		if _, err := os.Stat(filepath.Join(out, p)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	if len(wrote.Results) != 1 {
		t.Errorf("summary callback got %d results", len(wrote.Results))
	}
	// Inputs untouched.
	if _, err := os.Stat(filepath.Join(u.Dir, "summary.json")); err != nil {
		t.Error(err)
	}
}

// settle-public-surface-questions group 5 (backlog B7 row 3): two bundles from
// the same <os>-<arch>, run with --host-id, merge without --rename-hosts and
// keep their ids; the job's hostId is per machine, not a job difference.
func TestMergeTwoLinuxMachinesByHostID(t *testing.T) {
	withID := func(id string) func(*schema.Summary) {
		return func(s *schema.Summary) { s.Job.HostID = id }
	}
	ci := makeBundle(t, t.TempDir(), "ci-runner", "linux", "firefox", 1, withID("ci-runner"))
	laptop := makeBundle(t, t.TempDir(), "laptop", "linux", "firefox", 2, withID("laptop"))
	m, err := Merge([]Bundle{ci, laptop}, Options{Out: "out"})
	if err != nil {
		t.Fatal(err)
	}
	if ids := m.Summary.Hosts[0].ID + "," + m.Summary.Hosts[1].ID; ids != "ci-runner,laptop" {
		t.Errorf("hosts %q; want ci-runner,laptop", ids)
	}
	if m.Summary.Job.HostID != "" {
		t.Errorf("merged job hostId %q; want none (each host has its own)", m.Summary.Job.HostID)
	}
}

// settle-public-surface-questions group 9: bundles captured at two viewports
// merge into one row per (page, viewport), each result keeping its viewport;
// a bundle at other viewports is a different job.
func TestMergeTwoViewports(t *testing.T) {
	narrow := schema.Viewport{Width: 390, Height: 844, DeviceScaleFactor: 1}
	twoViewports := func(s *schema.Summary) {
		wide := *s.Job.Viewport
		s.Job.Viewports = []schema.Viewport{wide, narrow}
		var results []schema.Result
		var pages []schema.PageTotal
		for _, vp := range s.Job.Viewports {
			slug := "home--" + map[int]string{1280: "1280x800", 390: "390x844"}[vp.Width]
			for _, r := range s.Results {
				r.Viewport = &vp
				r.Page.Slug = slug
				results = append(results, r)
			}
			pages = append(pages, schema.PageTotal{Slug: slug, URL: "https://example.com/", Report: s.Results[0].Stats.Report})
		}
		s.Results, s.Pages = results, pages
	}
	u := makeBundle(t, t.TempDir(), "ubuntu", "linux", "firefox", 2, twoViewports)
	mac := makeBundle(t, t.TempDir(), "macos", "darwin", "safari", 1, twoViewports)
	for _, b := range []Bundle{u, mac} {
		for _, slug := range []string{"home--1280x800", "home--390x844"} {
			if err := os.MkdirAll(filepath.Join(b.Dir, slug), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(b.Dir, slug, "chrome-a.png"), []byte("png"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	m, err := Merge([]Bundle{u, mac}, Options{Out: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Summary.Pages) != 2 || m.Summary.Pages[0].Slug != "home--1280x800" || m.Summary.Pages[1].Slug != "home--390x844" {
		t.Fatalf("pages %+v; want one per viewport", m.Summary.Pages)
	}
	if m.Summary.Pages[1].Report != 3 {
		t.Errorf("narrow page totals %+v; want 3 Report causes across the hosts", m.Summary.Pages[1])
	}
	if len(m.Summary.Results) != 4 || len(m.Summary.Job.Viewports) != 2 {
		t.Fatalf("%d results, job viewports %+v", len(m.Summary.Results), m.Summary.Job.Viewports)
	}
	for _, r := range m.Summary.Results {
		if r.Viewport == nil || (r.Page.Slug == "home--390x844") != (r.Viewport.Width == 390) {
			t.Errorf("result %s on %s: viewport %+v", r.Page.Slug, r.Host.ID, r.Viewport)
		}
	}

	one := makeBundle(t, t.TempDir(), "windows", "windows", "edge", 1, nil)
	if _, err := Merge([]Bundle{u, one}, Options{Out: t.TempDir()}); err == nil {
		t.Error("a bundle at one viewport merged with one at two; want a job conflict")
	}
}
