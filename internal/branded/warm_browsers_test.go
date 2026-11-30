//go:build browsers

package branded_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/branded"
	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/process"
)

// The branded checks. A fresh branded browser has no filter lists and blocks
// nothing; a warmed template does (SPEC-branded.md, Task 65). Edge is the
// exception: its tracking prevention is off under --headless, so it is
// measured with a window (Task 68).

func findBrowser(t *testing.T, id string) (discovery.Browser, bool) {
	t.Helper()
	found, err := discovery.Find(context.Background(), discovery.Options{})
	if err != nil {
		t.Fatalf("discovery: %v", err)
	}
	for _, b := range found {
		if b.ID == id {
			return b, true
		}
	}
	return discovery.Browser{}, false
}

// trackerServer serves testdata/branded over HTTP.
func trackerServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir, err := filepath.Abs("../../testdata/branded")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv
}

// launchHow is how blockedCount starts the browser: from a copy of a
// template, with a window, or through the neutral launch (NeutralLaunch's
// settings in a new profile, headed when visible). The zero value is a fresh
// headless profile.
type launchHow struct {
	template string
	visible  bool
	neutral  bool
}

// blockedCount opens the tracker page and counts the requests the browser
// itself refused (net::ERR_BLOCKED_BY_CLIENT), with their URLs for the log.
func blockedCount(t *testing.T, b discovery.Browser, page string, how launchHow) (int, []string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var p *process.Blink
	var err error
	switch {
	case how.neutral:
		switches, prefs := branded.NeutralLaunch(b.ID)
		o := process.BlinkOptions{Switches: switches, Prefs: prefs}
		if how.visible {
			p, err = process.StartBlinkVisibleWith(ctx, b.Executable, "", o)
		} else {
			p, err = process.StartBlinkWith(ctx, b.Executable, "", o)
		}
	case how.visible:
		p, err = process.StartBlinkVisible(ctx, b.Executable, "")
	case how.template != "":
		p, err = process.StartBlinkTemplate(ctx, b.Executable, "", how.template)
	default:
		p, err = process.StartBlink(ctx, b.Executable, "")
	}
	if err != nil {
		return 0, nil, fmt.Errorf("start %s: %w", b.ID, err)
	}
	defer func() { _ = p.Close(context.Background()) }()
	c, err := cdp.Dial(ctx, p.WSURL)
	if err != nil {
		return 0, nil, fmt.Errorf("dial %s: %w", b.ID, err)
	}
	defer func() { _ = c.Close() }()
	s, err := c.NewSession(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("session: %w", err)
	}
	if err := s.Navigate(ctx, page); err != nil {
		return 0, nil, fmt.Errorf("navigate: %w", err)
	}
	// Let the subresources finish; offline they fail, and that is not a block.
	_ = s.WaitNetworkIdle(ctx, 300*time.Millisecond, 15*time.Second)
	var blocked []string
	for _, f := range s.FailedRequests() {
		if strings.Contains(strings.ToUpper(f.Err), "BLOCKED_BY_CLIENT") {
			blocked = append(blocked, f.URL)
		}
	}
	return len(blocked), blocked, nil
}

func TestWarmTemplateBlocksTrackers(t *testing.T) {
	b, ok := findBrowser(t, "brave")
	if !ok {
		t.Skip("Brave is not installed")
	}
	srv := trackerServer(t)
	fresh, freshURLs, err := blockedCount(t, b, srv.URL+"/trackers.html", launchHow{})
	if err != nil {
		t.Fatal(err)
	}
	if fresh != 0 {
		t.Errorf("fresh Brave blocked %d request(s); the spike measured 0", fresh)
	}
	cache := t.TempDir()
	if _, err := branded.Warm(context.Background(), branded.WarmOptions{
		Browser: "brave", Exe: b.Executable, Version: b.Version, Cache: cache,
		Logf: t.Logf,
	}); err != nil {
		t.Skipf("warm failed (the lists need the network): %v", err)
	}
	tpl, err := branded.Find(cache, "brave", b.Version, time.Now())
	if err != nil || tpl == nil {
		t.Fatalf("no fresh template after Warm: %v", err)
	}
	warmed, warmedURLs, err := blockedCount(t, b, srv.URL+"/trackers.html", launchHow{template: tpl.Dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Brave %s: fresh blocked %d %v, warmed blocked %d %v", b.Version, fresh, freshURLs, warmed, warmedURLs)
	if warmed == 0 {
		t.Fatal("warmed Brave blocked nothing; the template has no filter lists")
	}
}

func TestEdgeTrackingPrevention(t *testing.T) {
	b, ok := findBrowser(t, "edge")
	if !ok {
		t.Skip("Edge is not installed")
	}
	srv := trackerServer(t)
	headless, headlessURLs, err := blockedCount(t, b, srv.URL+"/trackers.html", launchHow{})
	if err != nil {
		t.Fatal(err)
	}
	visible, visibleURLs, err := blockedCount(t, b, srv.URL+"/trackers.html", launchHow{visible: true})
	if err != nil {
		// A runner without a desktop cannot answer the headed question; the log
		// says so instead of turning the lane red.
		t.Skipf("headed Edge: %v", err)
	}
	t.Logf("Edge %s: blocked headless %d %v, headed %d %v", b.Version, headless, headlessURLs, visible, visibleURLs)
	if headless != 0 {
		t.Logf("Edge blocked %d headless; the spike measured 0", headless)
	}
	if visible == 0 {
		t.Skip("Edge blocked nothing headed either; do not claim Edge support yet (Task 68)")
	}
}

// implement-neutral-profile task 3.1 (design decision 4): the neutral launch
// turns the blocking off, and only for that run. Brave from a warmed template
// blocks, a neutral Brave blocks nothing, and the template still blocks
// afterwards (nothing was written back). Edge is measured headed, as
// TestEdgeTrackingPrevention does; an Edge that blocks nothing as shipped
// cannot be judged, and the test says so instead of passing.
func TestNeutralLaunchLoadsTrackers(t *testing.T) {
	srv := trackerServer(t)
	page := srv.URL + "/trackers.html"
	t.Run("brave", func(t *testing.T) {
		b, ok := findBrowser(t, "brave")
		if !ok {
			t.Skip("Brave is not installed")
		}
		cache := t.TempDir()
		if _, err := branded.Warm(context.Background(), branded.WarmOptions{
			Browser: "brave", Exe: b.Executable, Version: b.Version, Cache: cache, Logf: t.Logf,
		}); err != nil {
			t.Skipf("warm failed (the lists need the network): %v", err)
		}
		tpl, err := branded.Find(cache, "brave", b.Version, time.Now())
		if err != nil || tpl == nil {
			t.Fatalf("no fresh template after Warm: %v", err)
		}
		before, beforeURLs, err := blockedCount(t, b, page, launchHow{template: tpl.Dir})
		if err != nil {
			t.Fatal(err)
		}
		neutral, neutralURLs, err := blockedCount(t, b, page, launchHow{neutral: true})
		if err != nil {
			t.Fatal(err)
		}
		// A fresh profile also blocks nothing until it fetches its lists, so
		// the settings are proven on the lists themselves: the template's
		// profile with NeutralLaunch's preferences merged in (design decision
		// 3: the entry turns the blocking off, the same browser blocks without
		// it). The product never launches this; only the test does.
		withPrefs := templateWithNeutralPrefs(t, tpl.Dir, "brave")
		lists, listsURLs, err := blockedCount(t, b, page, launchHow{template: withPrefs})
		if err != nil {
			t.Fatal(err)
		}
		after, afterURLs, err := blockedCount(t, b, page, launchHow{template: tpl.Dir})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("Brave %s: warmed blocked %d %v, neutral %d %v, warmed with the neutral prefs %d %v, warmed again %d %v",
			b.Version, before, beforeURLs, neutral, neutralURLs, lists, listsURLs, after, afterURLs)
		if lists != 0 {
			t.Errorf("the template with the neutral prefs blocked %d request(s) %v; want 0", lists, listsURLs)
		}
		if before == 0 {
			t.Fatal("the warmed template blocked nothing, so neutral mode cannot be judged")
		}
		if neutral != 0 {
			t.Errorf("the neutral launch blocked %d request(s) %v; want 0", neutral, neutralURLs)
		}
		if after == 0 {
			t.Error("the template blocked nothing after the neutral run; want it unchanged")
		}
	})
	t.Run("edge", func(t *testing.T) {
		b, ok := findBrowser(t, "edge")
		if !ok {
			t.Skip("Edge is not installed")
		}
		shipped, shippedURLs, err := blockedCount(t, b, page, launchHow{visible: true})
		if err != nil {
			t.Skipf("headed Edge: %v", err) // no desktop on this runner
		}
		if shipped == 0 {
			t.Skipf("Edge %s blocked 0 headed as shipped: it cannot be judged on this machine", b.Version)
		}
		neutral, neutralURLs, err := blockedCount(t, b, page, launchHow{visible: true, neutral: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("Edge %s: headed as shipped blocked %d %v, neutral %d %v", b.Version, shipped, shippedURLs, neutral, neutralURLs)
		if neutral != 0 {
			t.Errorf("the neutral launch blocked %d request(s) %v; want 0 (NeutralLaunch's edge entry is still empty: see its comment)", neutral, neutralURLs)
		}
	})
}

// templateWithNeutralPrefs copies a template profile and merges the browser's
// NeutralLaunch preferences into the copy's Default/Preferences.
func templateWithNeutralPrefs(t *testing.T, template, id string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "profile")
	if err := process.CopyProfile(template, dir); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "Default", "Preferences")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var prefs map[string]any
	if err := json.Unmarshal(raw, &prefs); err != nil {
		t.Fatal(err)
	}
	_, neutral := branded.NeutralLaunch(id)
	mergePrefs(prefs, neutral)
	out, err := json.Marshal(prefs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, out, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// mergePrefs merges src into dst, key by key, nested objects included.
func mergePrefs(dst, src map[string]any) {
	for k, v := range src {
		if sv, ok := v.(map[string]any); ok {
			if dv, ok := dst[k].(map[string]any); ok {
				mergePrefs(dv, sv)
				continue
			}
		}
		dst[k] = v
	}
}
