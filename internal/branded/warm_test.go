package branded

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeWarm is a warm browser whose navigations fail or succeed on demand.
type fakeWarm struct {
	profile string
	fail    bool
	navs    []string
	closed  bool
}

func (f *fakeWarm) Navigate(_ context.Context, url string) error {
	f.navs = append(f.navs, url)
	if f.fail {
		return errors.New("net::ERR_INTERNET_DISCONNECTED")
	}
	return nil
}
func (f *fakeWarm) WaitNetworkIdle(context.Context, time.Duration, time.Duration) error { return nil }
func (f *fakeWarm) ProfileDir() string                                                  { return f.profile }
func (f *fakeWarm) Close(context.Context) error                                         { f.closed = true; return nil }

func withFakeWarm(t *testing.T, f *fakeWarm) {
	t.Helper()
	orig := startWarm
	startWarm = func(context.Context, string) (warmBrowser, error) { return f, nil }
	t.Cleanup(func() { startWarm = orig })
}

func warmOpts(cache string) WarmOptions {
	return WarmOptions{Browser: "brave", Exe: "/usr/bin/brave", Version: "157.0.8103.78", Cache: cache,
		Settle: time.Millisecond, Now: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
}

// An offline warm saves nothing: a template without lists would count as
// fresh for 7 days (align-specs-with-code task 2.1).
func TestWarmWithNoPageLoadedSavesNothing(t *testing.T) {
	cache := t.TempDir()
	f := &fakeWarm{profile: t.TempDir(), fail: true}
	withFakeWarm(t, f)
	if _, err := Warm(context.Background(), warmOpts(cache)); err == nil {
		t.Fatal("Warm with every navigation failing returned no error")
	}
	if len(f.navs) != len(WarmPages) {
		t.Errorf("visited %v; want every warm page tried", f.navs)
	}
	if !f.closed {
		t.Error("the warming browser was not closed")
	}
	if m, _ := filepath.Glob(filepath.Join(cache, "templates", "brave-*")); len(m) != 0 {
		t.Errorf("templates written: %v", m)
	}
}

func TestWarmSavesTemplate(t *testing.T) {
	cache := t.TempDir()
	profile := t.TempDir()
	if err := os.WriteFile(filepath.Join(profile, "Local State"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "SingletonLock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	withFakeWarm(t, &fakeWarm{profile: profile})
	o := warmOpts(cache)
	tpl, err := Warm(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(tpl.Dir, "Local State")); err != nil {
		t.Errorf("profile file not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tpl.Dir, "SingletonLock")); err == nil {
		t.Error("SingletonLock copied into the template")
	}
	got, err := Find(cache, "brave", o.Version, o.Now.Add(time.Hour))
	if err != nil || got == nil || got.Dir != tpl.Dir {
		t.Errorf("Find = %+v, %v; want the new template", got, err)
	}
}

func TestWarmInterrupted(t *testing.T) {
	cache := t.TempDir()
	withFakeWarm(t, &fakeWarm{profile: t.TempDir()})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o := warmOpts(cache)
	o.Settle = time.Hour
	if _, err := Warm(ctx, o); !errors.Is(err, context.Canceled) {
		t.Fatalf("Warm after cancel = %v; want context.Canceled", err)
	}
	if m, _ := filepath.Glob(filepath.Join(cache, "templates", "brave-*")); len(m) != 0 {
		t.Errorf("templates written: %v", m)
	}
}

func TestWarmable(t *testing.T) {
	for id, want := range map[string]bool{"brave": true, "edge": true, "chrome": false, "opera": false, "vivaldi": false, "chromium": false} {
		if got := Warmable(id); got != want {
			t.Errorf("Warmable(%q) = %v; want %v", id, got, want)
		}
	}
}
