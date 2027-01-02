package groundtruth

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sessionSites() []Site {
	return []Site{
		{Slug: "t-a.com", URL: "https://a.com/", Rank: 1},
		{Slug: "t-b.com", URL: "https://b.com/", Rank: 2},
		{Slug: "t-c.com", URL: "https://c.com/", Rank: 3},
	}
}

func roomyGuard() DiskGuard {
	return DiskGuard{Free: func(string) (uint64, error) { return 100 << 30, nil }}
}

// writePage stands in for a site's clean captures and mutants.
func writePage(t *testing.T, out, slug, name string) {
	t.Helper()
	dir := filepath.Join(out, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunSessionsResumesAnInterruptedRun(t *testing.T) {
	out := t.TempDir()
	calls := map[string]int{}
	ctx, cancel := context.WithCancel(context.Background())
	// Run 1: site a finishes; site b is interrupted after its clean captures
	// and before its mutants.
	step := func(ctx context.Context, s Site) (SessionOutcome, error) {
		calls[s.Slug]++
		writePage(t, out, s.Slug, "chrome-a.json")
		if s.Slug == "t-b.com" {
			cancel()
			return SessionOutcome{}, ctx.Err()
		}
		writePage(t, out, s.Slug, "t-a.com~firefox~0")
		return SessionOutcome{Nodes: map[string]int{"chrome": 100, "firefox": 98}}, nil
	}
	res, err := RunSessions(ctx, sessionSites(), SessionOptions{Out: out, Guard: roomyGuard()}, step, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("run 1: err %v, want context.Canceled", err)
	}
	if res.Done != 1 {
		t.Fatalf("run 1: %+v", res)
	}
	if _, ok, _ := ReadSession(out, "t-b.com"); ok {
		t.Fatal("the interrupted site has a session.json")
	}

	// Run 2 resumes: a is not captured again, b starts again from an empty
	// directory, c runs.
	day := time.Date(2026, 12, 16, 23, 59, 0, 0, time.UTC)
	step2 := func(ctx context.Context, s Site) (SessionOutcome, error) {
		calls[s.Slug]++
		if _, err := os.Stat(filepath.Join(out, s.Slug, "chrome-a.json")); err == nil {
			t.Errorf("%s: the partial captures of the interrupted session were kept", s.Slug)
		}
		writePage(t, out, s.Slug, "chrome-a.json")
		return SessionOutcome{}, nil
	}
	res, err = RunSessions(context.Background(), sessionSites(), SessionOptions{Out: out, Guard: roomyGuard(), Now: func() time.Time { return day }}, step2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Done != 2 || res.Skipped != 1 || res.Restarted != 1 {
		t.Fatalf("run 2: %+v", res)
	}
	if calls["t-a.com"] != 1 || calls["t-b.com"] != 2 || calls["t-c.com"] != 1 {
		t.Fatalf("captures per site: %v", calls)
	}
	rec, ok, err := ReadSession(out, "t-b.com")
	if err != nil || !ok {
		t.Fatalf("t-b.com: %v %v", ok, err)
	}
	if rec.Status != SessionDone || rec.Date != "2026-12-16" || rec.Started != rec.Finished {
		t.Errorf("t-b.com session: %+v", rec)
	}
}

func TestRunSessionsExcludesWithAReason(t *testing.T) {
	out := t.TempDir()
	step := func(ctx context.Context, s Site) (SessionOutcome, error) {
		switch s.Slug {
		case "t-a.com":
			return SessionOutcome{}, errors.New("chrome: navigation timeout")
		case "t-b.com":
			return SessionOutcome{Excluded: true, Reason: "engines disagree: firefox 50 nodes, chrome 100"}, nil
		}
		return SessionOutcome{}, nil
	}
	res, err := RunSessions(context.Background(), sessionSites(), SessionOptions{Out: out, Guard: roomyGuard()}, step, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Excluded != 2 || res.Done != 1 {
		t.Fatalf("%+v", res)
	}
	for slug, want := range map[string]string{"t-a.com": "chrome: navigation timeout", "t-b.com": "engines disagree: firefox 50 nodes, chrome 100"} {
		rec, ok, _ := ReadSession(out, slug)
		if !ok || rec.Status != SessionExcluded || rec.Reason != want {
			t.Errorf("%s: %+v", slug, rec)
		}
	}
	// An excluded site is listed, not retried.
	again, _ := RunSessions(context.Background(), sessionSites(), SessionOptions{Out: out, Guard: roomyGuard()}, step, nil)
	if again.Skipped != 3 {
		t.Errorf("rerun: %+v", again)
	}
}

func TestRunSessionsStopsOnALowDisk(t *testing.T) {
	out := t.TempDir()
	g := DiskGuard{Free: func(string) (uint64, error) { return 1 << 30, nil }}
	_, err := RunSessions(context.Background(), sessionSites(), SessionOptions{Out: out, Guard: g},
		func(context.Context, Site) (SessionOutcome, error) {
			t.Error("a site ran")
			return SessionOutcome{}, nil
		}, nil)
	if err == nil {
		t.Fatal("no error below the disk floor")
	}
}

func TestNodesAgree(t *testing.T) {
	for _, c := range []struct {
		nodes map[string]int
		ok    bool
	}{
		{map[string]int{"chrome": 100, "firefox": 80, "webkitgtk": 90}, true}, // 20%: allowed
		{map[string]int{"chrome": 100, "firefox": 79}, false},
		{map[string]int{"chrome": 100}, true},
		{map[string]int{}, true},
	} {
		reason, ok := NodesAgree(c.nodes)
		if ok != c.ok {
			t.Errorf("%v: ok %v, want %v (%s)", c.nodes, ok, c.ok, reason)
		}
		if !ok && reason == "" {
			t.Errorf("%v: no reason", c.nodes)
		}
	}
}

func TestRunSessionsRecordsTheCaptureBuild(t *testing.T) {
	out := t.TempDir()
	build := &CaptureBuild{Version: "v0.3.0-12-ge202b5f", Commit: "e202b5fa54472efd0688d6040c6c6bbfd2b64484"}
	step := func(ctx context.Context, s Site) (SessionOutcome, error) { return SessionOutcome{}, nil }
	if _, err := RunSessions(context.Background(), sessionSites()[:1], SessionOptions{Out: out, Guard: roomyGuard(), Build: build}, step, nil); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := ReadSession(out, "t-a.com")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if rec.Capture == nil || *rec.Capture != *build {
		t.Fatalf("capture = %+v, want %+v", rec.Capture, build)
	}
}

func TestASessionWrittenBeforeCaptureBuildsStillReads(t *testing.T) {
	out := t.TempDir()
	writePage(t, out, "t-a.com", "chrome-a.json")
	old := `{"url":"https://a.com/","status":"done","started":"2026-12-17T02:03:43Z","finished":"2026-12-17T02:04:05Z","date":"2026-12-17","nodes":{"chrome":44}}`
	if err := os.WriteFile(filepath.Join(out, "t-a.com", SessionFile), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := ReadSession(out, "t-a.com")
	if err != nil || !ok || rec.Status != SessionDone {
		t.Fatalf("rec=%+v ok=%v err=%v", rec, ok, err)
	}
	if rec.Capture != nil {
		t.Fatalf("capture = %+v, want none", rec.Capture)
	}
}
