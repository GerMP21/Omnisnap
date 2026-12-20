package bench

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// capturePackages are the packages a capture runs through; groundtruth and
// the lab are covered file by file (bench/capture-paths.txt).
var capturePackages = []string{"./internal/capture", "./internal/drivers/...", "./internal/discovery",
	"./internal/groundtruth/inject", "./assets/inject", "./internal/process"}

func TestCapturePathsCoverTheCaptureCode(t *testing.T) {
	root := filepath.Join("..", "..")
	cp, err := LoadCapturePaths(filepath.Join(root, CapturePathsFile))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", append([]string{"list", "-deps", "-f", "{{.ImportPath}}"}, capturePackages...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	const module = "github.com/GerMP21/Omnisnap/"
	for _, p := range strings.Fields(string(out)) {
		dir, ok := strings.CutPrefix(p, module)
		if !ok {
			continue
		}
		if !cp.Covers(dir) {
			t.Errorf("%s is imported by the capture code but bench/capture-paths.txt does not cover it", dir)
		}
	}
	for _, p := range []string{"internal/groundtruth/label.go", "cmd/omnisnap-lab/webkit_linux.go", "bench/sets/mutation/sites.json"} {
		if !cp.Match(p) {
			t.Errorf("%s is not listed", p)
		}
	}
	for _, p := range []string{"internal/triage/group.go", "internal/layoutdiff/match.go", "cmd/omnisnap-lab/bench.go", "README.md"} {
		if cp.Match(p) {
			t.Errorf("%s is listed, so a triage or docs change would block reuse", p)
		}
	}
}

func TestCapturePathExclusionsNeedAReason(t *testing.T) {
	f := filepath.Join(t.TempDir(), "paths.txt")
	if err := os.WriteFile(f, []byte("internal/capture/\n!internal/drivers/replaytest\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCapturePaths(f); err == nil || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("err = %v", err)
	}
}

// reuseRepo is a git repository with a triage file and a capture file, and
// mutation bundles captured at its first commit with Firefox 151.
type reuseRepo struct {
	t            *testing.T
	dir, bundles string
	first        string
	paths        *CapturePaths
}

func (r *reuseRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		r.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(out.String())
}

func (r *reuseRepo) commit(file, content string) string {
	r.t.Helper()
	p := filepath.Join(r.dir, file)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", file)
	return r.git("rev-parse", "HEAD")
}

func newReuseRepo(t *testing.T) *reuseRepo {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	r := &reuseRepo{t: t, dir: t.TempDir(), bundles: t.TempDir()}
	r.git("init", "-q")
	r.commit("internal/triage/group.go", "package triage\n")
	r.first = r.commit("internal/capture/capture.go", "package capture\n")
	paths := filepath.Join(t.TempDir(), "paths.txt")
	if err := os.WriteFile(paths, []byte("internal/capture/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var err error
	if r.paths, err = LoadCapturePaths(paths); err != nil {
		t.Fatal(err)
	}
	r.site("t-a.com", &groundtruth.CaptureBuild{Version: "v0.4.0", Commit: r.first})
	return r
}

// site writes a finished session with a Firefox clean capture.
func (r *reuseRepo) site(slug string, cb *groundtruth.CaptureBuild) {
	r.t.Helper()
	run := filepath.Join(r.bundles, "run-1")
	writeSessionWith(r.t, run, slug, cb)
	writeJSON(r.t, filepath.Join(run, slug, "firefox-a.json"), map[string]any{
		"meta": map[string]any{"engine": "firefox", "version": "151.0"}, "root": map[string]any{"t": "html", "b": []float64{0, 0, 1, 1}, "d": "block"},
	})
}

func (r *reuseRepo) check(machine map[string]string) (ReuseResult, string) {
	r.t.Helper()
	res, err := ReuseCheck(r.bundles, r.dir, r.paths, machine)
	if err != nil {
		r.t.Fatal(err)
	}
	var out bytes.Buffer
	res.Print(&out)
	return res, out.String()
}

func TestReuseCheckPassesATriageOnlyDiff(t *testing.T) {
	r := newReuseRepo(t)
	r.commit("internal/triage/group.go", "package triage // fixed\n")
	res, out := r.check(map[string]string{"firefox": "151.0"})
	if !res.OK() || !strings.Contains(out, "can be scored again") {
		t.Fatalf("%+v\n%s", res, out)
	}
}

func TestReuseCheckFailsOnACaptureChange(t *testing.T) {
	r := newReuseRepo(t)
	r.commit("internal/capture/capture.go", "package capture // changed\n")
	res, out := r.check(map[string]string{"firefox": "151.0"})
	if res.OK() || !strings.Contains(out, "changed: internal/capture/capture.go") {
		t.Fatalf("%+v\n%s", res, out)
	}
}

func TestReuseCheckFailsOnAnUpdatedEngine(t *testing.T) {
	r := newReuseRepo(t)
	res, out := r.check(map[string]string{"firefox": "152.0"})
	if res.OK() || !strings.Contains(out, "engine: firefox: captured 151.0, this machine 152.0") {
		t.Fatalf("%+v\n%s", res, out)
	}
}

func TestReuseCheckFailsOnSitesWithNoBuild(t *testing.T) {
	r := newReuseRepo(t)
	r.site("t-b.com", nil)
	res, out := r.check(map[string]string{"firefox": "151.0"})
	if res.OK() || res.Unrecorded != 1 || !strings.Contains(out, "bench stamp") {
		t.Fatalf("%+v\n%s", res, out)
	}
}

func TestReuseCheckFailsOnADirtyBuild(t *testing.T) {
	r := newReuseRepo(t)
	r.site("t-b.com", &groundtruth.CaptureBuild{Version: "v0.4.0", Commit: r.first, Dirty: true})
	res, out := r.check(map[string]string{"firefox": "151.0"})
	if res.OK() || !strings.Contains(out, "modified tree") {
		t.Fatalf("%+v\n%s", res, out)
	}
}

func TestReuseCheckFailsOnACommitNotInHistory(t *testing.T) {
	r := newReuseRepo(t)
	r.site("t-b.com", &groundtruth.CaptureBuild{Version: "v9", Commit: strings.Repeat("d", 40)})
	res, out := r.check(map[string]string{"firefox": "151.0"})
	if res.OK() || !strings.Contains(out, "not an ancestor of HEAD") {
		t.Fatalf("%+v\n%s", res, out)
	}
}
