package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"strings"
	"sync"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/branded"
	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// fakeMachine has the given browsers installed; launching and capturing are
// simulated. It records every navigation as "<engine> <url>".
type fakeMachine struct {
	browsers   []discovery.Browser
	failNav    map[string]bool // engine id -> every navigation fails
	crash      map[string]bool // engine id -> every navigation crashes the browser
	panicOn    bool            // discovery panics (an internal error)
	pointer    string          // why WebKitGTK has no mouse
	cacheDir   string          // the browser cache for install/uninstall tests
	failLaunch map[string]bool // engine id -> launching it fails
	failURL    map[string]bool // url -> every navigation to it fails
	timeoutNav map[string]bool // engine id -> every navigation times out
	// cancel is called (once) when cancelAt happens: "launch <id>" or
	// "nav <id>", as a Ctrl-C at that moment.
	cancel   context.CancelFunc
	cancelAt string
	// templates holds the browsers with a fresh warmed template; a successful
	// warm adds one. failWarm makes a browser's warm fail.
	templates map[string]bool
	failWarm  map[string]bool
	// extract is what extract.js returns per engine id (default: a bare
	// html node).
	extract map[string]string
	// secondRun replaces extract from an engine's second navigation on.
	secondRun map[string]string

	mu       sync.Mutex
	navs     []string
	launched []string
	closed   []string
	log      []string // "warm <id>", "launch <id>", "close <id>", "nav <id> <url>" in order
	sized    []string // "<id> <w>x<h>" for every SetViewport, in order
	warmed   []string // warm calls, in order
	// neutralLaunches are the launches made with launchOptions.Neutral, in
	// order (a crash relaunch included).
	neutralLaunches []string
	// ownScreens are the launches made with launchOptions.BraveOwnScreen.
	ownScreens []string
	// templateLaunches are the launches that ran from a copy of a warmed
	// template.
	templateLaunches []string
	live             int // browsers launched and not closed
	maxLive          int // the most live at any launch
	sessions         int // sessions opened
	oomCalls         int // env.oom calls
}

func (m *fakeMachine) env() env {
	return env{
		find: func(context.Context) ([]discovery.Browser, error) {
			if m.panicOn {
				panic("boom")
			}
			return m.browsers, nil
		},
		cache:   func() (string, error) { return m.cacheDir, nil },
		pointer: func() string { return m.pointer },
		launch: func(ctx context.Context, b discovery.Browser, lo launchOptions) (engine, error) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.cancelIf("launch " + b.ID)
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("process: %w", err) // as spawnEnv does before Start
			}
			if m.failLaunch[b.ID] {
				return nil, fmt.Errorf("fake: %s exited before DevTools opened", b.ID)
			}
			m.launched = append(m.launched, b.ID)
			m.log = append(m.log, "launch "+b.ID)
			m.live++
			m.maxLive = max(m.maxLive, m.live)
			if lo.BraveOwnScreen {
				m.ownScreens = append(m.ownScreens, b.ID)
			}
			if lo.Neutral {
				m.neutralLaunches = append(m.neutralLaunches, b.ID)
				if b.Family == schema.FamilyBlink {
					// As startBlink: no template, a new profile with the
					// neutral settings.
					return &neutralFakeEngine{fakeEngine{m: m, id: b.ID}}, nil
				}
				return &fakeEngine{m: m, id: b.ID}, nil
			}
			if m.templates[b.ID] {
				// As startBlink: a browser with a fresh template runs from a copy.
				m.templateLaunches = append(m.templateLaunches, b.ID)
				return &warmFakeEngine{fakeEngine{m: m, id: b.ID}}, nil
			}
			return &fakeEngine{m: m, id: b.ID}, nil
		},
		oom: func() error {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.oomCalls++
			return nil
		},
		template: func(b discovery.Browser) *branded.Template {
			m.mu.Lock()
			defer m.mu.Unlock()
			if !m.templates[b.ID] {
				return nil
			}
			return &branded.Template{Browser: b.ID, Version: b.Version, Built: time.Now(), Dir: "/cache/templates/" + b.ID}
		},
		warm: func(ctx context.Context, b discovery.Browser, _ func(string, ...any)) (branded.Template, error) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.warmed = append(m.warmed, b.ID)
			m.log = append(m.log, "warm "+b.ID)
			m.cancelIf("warm " + b.ID)
			if err := ctx.Err(); err != nil {
				return branded.Template{}, err
			}
			if m.failWarm[b.ID] {
				return branded.Template{}, fmt.Errorf("warm %s: no page loaded", b.ID)
			}
			if m.templates == nil {
				m.templates = map[string]bool{}
			}
			m.templates[b.ID] = true
			return branded.Template{Browser: b.ID, Version: b.Version, Built: time.Now(), Dir: "/cache/templates/" + b.ID}, nil
		},
	}
}

// cancelIf fires the cancel hook at its moment; m.mu is held.
func (m *fakeMachine) cancelIf(at string) {
	if m.cancel != nil && m.cancelAt == at {
		m.cancel()
		m.cancelAt = ""
	}
}

func blink(id string) discovery.Browser {
	return discovery.Browser{ID: id, Name: id, Family: schema.FamilyBlink, Protocol: discovery.ProtocolCDP,
		Executable: "/usr/bin/" + id, Version: "157.0", Source: discovery.SourcePath}
}

func webkit(id string) discovery.Browser {
	return discovery.Browser{ID: id, Name: id, Family: schema.FamilyWebKit, Protocol: discovery.ProtocolClassic,
		Executable: "/usr/bin/" + id, Version: "2.50", Source: discovery.SourcePath}
}

func gecko(id string) discovery.Browser {
	return discovery.Browser{ID: id, Name: id, Family: schema.FamilyGecko, Protocol: discovery.ProtocolBiDi,
		Executable: "/usr/bin/" + id, Version: "160.0", Source: discovery.SourcePath}
}

type fakeEngine struct {
	m    *fakeMachine
	id   string
	dead bool // crashed: refuses new pages, as a real dead browser does
}

func (e *fakeEngine) NewSession(context.Context) (drivers.Session, error) {
	if e.dead {
		return nil, fmt.Errorf("cdp: connection closed: %w", drivers.ErrCrashed)
	}
	e.m.mu.Lock()
	e.m.sessions++
	e.m.mu.Unlock()
	return &fakeSession{e: e}, nil
}

func (e *fakeEngine) Close(context.Context) error {
	e.m.mu.Lock()
	defer e.m.mu.Unlock()
	e.m.closed = append(e.m.closed, e.id)
	e.m.log = append(e.m.log, "close "+e.id)
	e.m.live--
	return nil
}

// warmFakeEngine runs from a copy of a warmed template: it reports the warm
// profile and fakeComponents, as blinkEngine does.
type warmFakeEngine struct{ fakeEngine }

// fakeComponents are the components of every fake warmed template.
var fakeComponents = []schema.Component{{Name: "Trust Protection Lists", Version: "1.0.0.62"}}

func (e *warmFakeEngine) Profile() (schema.Profile, []schema.Component) {
	return schema.ProfileWarm, fakeComponents
}

// neutralFakeEngine is a Blink browser started by a neutral launch: it
// reports the neutral profile, as blinkEngine does.
type neutralFakeEngine struct{ fakeEngine }

func (e *neutralFakeEngine) Profile() (schema.Profile, []schema.Component) {
	return schema.ProfileNeutral, nil
}

type fakeSession struct{ e *fakeEngine }

func (s *fakeSession) Navigate(_ context.Context, url string) error {
	s.e.m.mu.Lock()
	s.e.m.navs = append(s.e.m.navs, s.e.id+" "+url)
	s.e.m.log = append(s.e.m.log, "nav "+s.e.id+" "+url)
	s.e.m.cancelIf("nav " + s.e.id)
	fail := s.e.m.failNav[s.e.id] || s.e.m.failURL[url]
	crash := s.e.m.crash[s.e.id]
	timeout := s.e.m.timeoutNav[s.e.id]
	s.e.m.mu.Unlock()
	if timeout {
		return fmt.Errorf("fake: %w: load did not finish", drivers.ErrTimeout)
	}
	if crash {
		s.e.dead = true
		return fmt.Errorf("cdp: connection closed: %w (EOF)", drivers.ErrCrashed)
	}
	if fail {
		return fmt.Errorf("fake: %w: net::ERR_CONNECTION_REFUSED", drivers.ErrNavigation)
	}
	return nil
}

// navsOf counts an engine's navigations.
func (m *fakeMachine) navsOf(id string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, nav := range m.navs {
		if strings.HasPrefix(nav, id+" ") {
			n++
		}
	}
	return n
}

func (s *fakeSession) WaitNetworkIdle(context.Context, time.Duration, time.Duration) error {
	return nil
}

func (s *fakeSession) Evaluate(_ context.Context, expr string) (string, error) {
	switch expr {
	case inject.Stabilize:
		return `{"ms":1,"finished":0,"frozen":0,"timersCleared":0,"scrolledTo":0,"pendingImages":0}`, nil
	case inject.Probes:
		return `{"installed":true}`, nil
	case inject.Extract:
		if x := s.e.m.secondRun[s.e.id]; x != "" && s.e.m.navsOf(s.e.id) > 1 {
			return x, nil
		}
		if x := s.e.m.extract[s.e.id]; x != "" {
			return x, nil
		}
		b, _ := json.Marshal(map[string]any{
			"meta": map[string]any{"url": "u", "title": "t", "ua": "UA", "vw": 1280, "vh": 800, "cw": 1280, "dpr": 1,
				"docW": 1280, "docH": 900, "nodes": 120, "truncated": false, "fonts": map[string]any{"loaded": []string{}, "failed": []string{}}},
			"root": map[string]any{"t": "html", "b": []float64{0, 0, 1280, 900}, "d": "block"},
		})
		return string(b), nil
	}
	if strings.HasPrefix(expr, "window.__omnisnapProbe.apply(") {
		return `{"id":"lh","lineHeightsPinned":1}`, nil
	}
	if strings.HasPrefix(expr, "window.__omnisnapProbe.revert()") {
		return "reverted", nil
	}
	if strings.Contains(expr, "measureText") {
		// Font probe: Firefox resolves sans-serif to another font.
		sans := `{"width":100,"font":"Liberation Sans"}`
		if s.e.id == "firefox" {
			sans = `{"width":104,"font":"DejaVu Sans"}`
		}
		return `{"sans-serif":` + sans + `,"serif":{"width":100,"font":"Liberation Serif"},"monospace":{"width":120,"font":"Noto Sans Mono"},"default":{"width":100,"font":"Liberation Sans"},"inlineHeight":24,"scripts":{"Japanese":{"width":80,"missing":false}}}`, nil
	}
	return "null", nil
}

func (s *fakeSession) AddPreloadScript(context.Context, string) error { return nil }
func (s *fakeSession) SetViewport(_ context.Context, w, h int, dpr float64) (drivers.Viewport, error) {
	s.e.m.mu.Lock()
	s.e.m.sized = append(s.e.m.sized, fmt.Sprintf("%s %dx%d", s.e.id, w, h))
	s.e.m.mu.Unlock()
	return drivers.Viewport{Width: w, Height: h, DPR: dpr}, nil
}
func (s *fakeSession) Screenshot(_ context.Context, clip drivers.Rect) ([]byte, error) {
	var buf bytes.Buffer
	err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, int(clip.Width), int(clip.Height))))
	return buf.Bytes(), err
}
func (s *fakeSession) FailedRequests() []drivers.FailedRequest {
	return []drivers.FailedRequest{{URL: "https://ads.example.net/t.js", Err: "net::ERR_BLOCKED_BY_CLIENT"}}
}
func (s *fakeSession) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Preload: true, NetworkIdle: true, FullPageScreenshot: true}
}
func (s *fakeSession) Close(context.Context) error { return nil }

// lines splits output into non-empty lines.
func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}
