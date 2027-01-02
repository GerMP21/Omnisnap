package bench

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// stampRepo is a git repository holding a tiny Go program, so tests can build
// binaries with real VCS build information.
func stampRepo(t *testing.T) *reuseRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	r := &reuseRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q")
	r.commit("go.mod", "module example.invalid/lab\n\ngo 1.21\n")
	r.first = r.commit("main.go", "package main\n\nfunc main() {}\n")
	r.git("tag", "v0.4.0")
	return r
}

func (r *reuseRepo) build(name string, extra ...string) string {
	r.t.Helper()
	out := filepath.Join(r.t.TempDir(), name)
	cmd := exec.Command("go", append(append([]string{"build"}, extra...), "-o", out, ".")...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("go build: %v\n%s", err, b)
	}
	return out
}

// stampRun writes finished sessions started at the given times.
func stampRun(t *testing.T, started map[string]time.Time, capture map[string]*groundtruth.CaptureBuild) string {
	t.Helper()
	run := t.TempDir()
	for slug, at := range started {
		rec := groundtruth.SessionRecord{URL: "https://" + slug + "/", Status: groundtruth.SessionDone,
			Started: at.UTC().Format(time.RFC3339), Date: at.UTC().Format("2006-01-02"), Capture: capture[slug]}
		if err := groundtruth.WriteSession(run, slug, rec); err != nil {
			t.Fatal(err)
		}
	}
	return run
}

func TestStampRecordsTheBinarysBuild(t *testing.T) {
	r := stampRepo(t)
	bin := r.build("lab")
	later := time.Now().Add(time.Hour)
	run := stampRun(t, map[string]time.Time{"t-a.com": later, "t-b.com": later, "t-c.com": later}, nil)
	list := filepath.Join(t.TempDir(), "sites.txt")
	if err := os.WriteFile(list, []byte("# the redone sites\nt-a.com\nt-b.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sites, err := ReadSiteList(list)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Stamp(run, bin, r.dir, sites)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	for slug, want := range map[string]bool{"t-a.com": true, "t-b.com": true, "t-c.com": false} {
		rec, _, _ := groundtruth.ReadSession(run, slug)
		if got := rec.Capture != nil; got != want {
			t.Fatalf("%s stamped = %v, want %v", slug, got, want)
		}
		if want && (rec.Capture.Commit != r.first || !rec.Capture.Stamped || rec.Capture.Dirty || rec.Capture.Version != "v0.4.0") {
			t.Fatalf("%s: %+v", slug, rec.Capture)
		}
	}
	// With no list, every finished site; the stamped ones are refused.
	if _, err := Stamp(run, bin, r.dir, nil); err == nil || !strings.Contains(err.Error(), "already names build") {
		t.Fatalf("restamping: %v", err)
	}
}

func TestStampRefusesAModifiedTree(t *testing.T) {
	r := stampRepo(t)
	if err := os.WriteFile(filepath.Join(r.dir, "main.go"), []byte("package main\n\nfunc main() { println() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := r.build("lab")
	run := stampRun(t, map[string]time.Time{"t-a.com": time.Now().Add(time.Hour)}, nil)
	if _, err := Stamp(run, bin, r.dir, nil); err == nil || !strings.Contains(err.Error(), "modified tree") {
		t.Fatalf("err = %v", err)
	}
	if rec, _, _ := groundtruth.ReadSession(run, "t-a.com"); rec.Capture != nil {
		t.Fatal("a refused stamp wrote a build")
	}
}

func TestStampRefusesABinaryWithoutVCSInformation(t *testing.T) {
	r := stampRepo(t)
	bin := r.build("lab", "-buildvcs=false")
	run := stampRun(t, map[string]time.Time{"t-a.com": time.Now().Add(time.Hour)}, nil)
	if _, err := Stamp(run, bin, r.dir, nil); err == nil || !strings.Contains(err.Error(), "no VCS build information") {
		t.Fatalf("err = %v", err)
	}
}

func TestStampRefusesASiteOlderThanTheBinary(t *testing.T) {
	r := stampRepo(t)
	bin := r.build("lab")
	run := stampRun(t, map[string]time.Time{"t-a.com": time.Now().Add(time.Hour), "t-old.com": time.Now().Add(-48 * time.Hour)}, nil)
	_, err := Stamp(run, bin, r.dir, nil)
	if err == nil || !strings.Contains(err.Error(), "t-old.com: its session started") {
		t.Fatalf("err = %v", err)
	}
	if rec, _, _ := groundtruth.ReadSession(run, "t-a.com"); rec.Capture != nil {
		t.Fatal("a refused stamp wrote the other site")
	}
}

func TestStampRefusesASiteThatAlreadyNamesABuild(t *testing.T) {
	r := stampRepo(t)
	bin := r.build("lab")
	at := time.Now().Add(time.Hour)
	run := stampRun(t, map[string]time.Time{"t-a.com": at}, map[string]*groundtruth.CaptureBuild{"t-a.com": {Version: "v0.5.0", Commit: "abc"}})
	if _, err := Stamp(run, bin, r.dir, []string{"t-a.com"}); err == nil || !strings.Contains(err.Error(), "already names build") {
		t.Fatalf("err = %v", err)
	}
	if _, err := Stamp(run, bin, r.dir, []string{"t-missing.com"}); err == nil || !strings.Contains(err.Error(), "no finished session") {
		t.Fatalf("err = %v", err)
	}
}
