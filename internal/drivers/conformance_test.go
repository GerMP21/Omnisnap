//go:build browsers

package drivers_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/drivers/bidi"
	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/selector"
)

// The conformance suite of SPEC-drivers.md: one set of scenarios run against
// every engine family installed on this machine. A driver that drifts from the
// others fails here, before capture is affected.

// conformanceServer serves layout-neutral pages: explicit sizes, no text that
// could wrap differently, so the geometry tree is the same in every engine.
func conformanceServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/fixed.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>
html,body{margin:0;padding:0}
#a{position:absolute;left:10px;top:20px;width:200px;height:100px;background:#eee}
#b{position:absolute;left:250px;top:20px;width:120px;height:300px;background:#ddd}
#c{position:absolute;left:10px;top:400px;width:360px;height:40px;background:#ccc}
</style></head><body><div id="a"></div><div id="b"></div><div id="c"></div></body></html>`)
	})
	// Text in every band of three viewports, and a black bar 20 px tall at
	// the top of each band, at x = 200 * band: the bars find each frame's
	// place, the text checks the engine painted it (backlog B17: Safari's window drew fills but no
	// text on macOS runner VMs).
	mux.HandleFunc("/text.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var b strings.Builder
		b.WriteString(`<!doctype html><html><head><style>html,body{margin:0;background:#fff}
.band{position:relative;height:800px}.bar{height:20px;width:100px;background:#000;position:relative}
p{margin:0;padding:20px 40px;font:bold 40px sans-serif;color:#000}</style></head><body>`)
		for i := range 3 {
			fmt.Fprintf(&b, `<div class="band"><div class="bar" style="left:%dpx"></div>`, 200*i)
			fmt.Fprintf(&b, `<p>Band %d: the quick brown fox</p><p>jumps over the lazy dog %d</p></div>`, i, i)
		}
		b.WriteString(`</body></html>`)
		fmt.Fprint(w, b.String())
	})
	mux.HandleFunc("/tall.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>html,body{margin:0}#tall{height:5000px;background:linear-gradient(red,blue)}</style></head><body><div id="tall"></div></body></html>`)
	})
	// A page that notes every change of its window's size.
	mux.HandleFunc("/window-size.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>html,body{margin:0}#tall{height:5000px;background:linear-gradient(red,blue)}</style></head><body><div id="tall"></div><script>
window.seen = [];
addEventListener('resize', () => seen.push('resize ' + innerWidth + 'x' + innerHeight));
matchMedia('(max-width: 700px)').addEventListener('change', (e) => seen.push('narrow ' + e.matches));
</script></body></html>`)
	})
	// The theme the page and a frame from another origin see
	// (pin-capture-color-scheme): 127.0.0.1 and localhost are two sites. The
	// page is reached through a redirect.
	mux.HandleFunc("/theme-redirect.html", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/theme.html", http.StatusFound)
	})
	mux.HandleFunc("/theme.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, port, _ := net.SplitHostPort(r.Host)
		fmt.Fprintf(w, `<!doctype html><html><body><script>
const theme = () => matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
window.themes = new Promise((resolve) => {
  addEventListener('message', (e) => resolve('page ' + theme() + ', frame ' + e.data));
});
</script><iframe src="http://localhost:%s/theme-frame.html"></iframe></body></html>`, port)
	})
	mux.HandleFunc("/sw/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><script>
window.fromWorker = navigator.serviceWorker.register('/sw/worker.js')
  .then(() => new Promise((r) => {
    if (navigator.serviceWorker.controller) r();
    navigator.serviceWorker.addEventListener('controllerchange', r);
  }))
  .then(() => fetch('/sw/greeting')).then((r) => r.text());
</script>`)
	})
	mux.HandleFunc("/sw/worker.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		fmt.Fprint(w, `addEventListener('install', () => skipWaiting());
addEventListener('activate', (e) => e.waitUntil(clients.claim()));
addEventListener('fetch', (e) => {
  if (e.request.url.endsWith('/greeting')) e.respondWith(new Response('written by the worker'));
});`)
	})
	mux.HandleFunc("/theme-frame.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><script>parent.postMessage(matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light', '*');</script>`)
	})
	// Pages that answer Omnisnap's own scrolling (fix-joined-screenshots): a
	// red header that turns fixed after 100 px, by each way pages do it, over
	// blue marks 20 px tall every 500 px; and the same marks with smooth
	// scrolling.
	for name, script := range map[string]string{
		"window":   `addEventListener('scroll', () => stick(scrollY > 100));`,
		"capture":  `addEventListener('scroll', () => stick(scrollY > 100), true);`,
		"observer": `new IntersectionObserver(([e]) => stick(e.boundingClientRect.top < 0)).observe(document.getElementById('top'));`,
		"added":    `addEventListener('scroll', () => { if (!document.getElementById('bar')) document.body.insertAdjacentHTML('beforeend', '<div id="bar" class="stuck"></div>'); });`,
		"smooth":   ``,
		"sticky":   ``,
		"fading":   `document.querySelector('header').innerHTML = '<div></div>';`,
	} {
		mux.HandleFunc("/scroll-"+name+".html", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			smooth := ""
			if name == "smooth" {
				smooth = "html{scroll-behavior:smooth}"
			}
			if name == "sticky" { // the header, and content further down (utexas.edu)
				smooth = "header,.mark{position:sticky;top:0}"
			}
			if name == "fading" { // a fixed box whose content answers style changes slowly (protothema.gr)
				smooth = "#top{height:100px!important}header{position:fixed;top:1px;left:0;right:0;height:60px!important;background:none!important}header *{height:60px;background:#f00;transition:all .5s}"
			}
			fmt.Fprintf(w, `<!doctype html><html><head><style>%s
html,body{margin:0;background:#fff}#top{height:1px}header{height:99px;background:#f00}
.stuck{position:fixed;top:0;left:0;right:0;height:60px;background:#f00}
.mark{height:20px;margin-bottom:480px;background:#00f}</style></head><body><div id="top"></div><header></header>%s
<script>const stick = (on) => document.querySelector('header').classList.toggle('stuck', on);%s</script></body></html>`,
				smooth, strings.Repeat(`<div class="mark"></div>`, 10), script)
		})
	}
	// Sections that stay transparent until an observer sees them, with smooth
	// scrolling (settle-scroll-revealed-content).
	mux.HandleFunc("/reveal.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html><head><style>html{scroll-behavior:smooth}body{margin:0}
section{height:700px;opacity:0}section.seen{opacity:1}</style></head><body>%s<script>
const io = new IntersectionObserver((es) => { for (const e of es) if (e.isIntersecting) e.target.classList.add('seen'); });
for (const s of document.querySelectorAll('section')) io.observe(s);</script></body></html>`,
			strings.Repeat("<section>text</section>", 30))
	})
	// A text that changes on a timer, a section revealed late by the scroll and
	// one that never changes (mark-self-moving-content).
	mux.HandleFunc("/moving.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>body{margin:0}div{height:300px}</style></head><body>
<div id="moving">0</div><div id="still">text</div><div style="height:1200px"></div><div id="revealed">text</div><script>
let n = 0; setInterval(() => { document.getElementById('moving').textContent = ++n; document.body.className = 'n' + n; }, 400);
new IntersectionObserver((es, io) => { if (es.some((e) => e.isIntersecting)) { io.disconnect(); setTimeout(() => es[0].target.classList.add('seen'), 500); } }).observe(document.getElementById('revealed'));
</script></body></html>`)
	})
	// A video whose size arrives a second after the page loads: a 16x24 blue
	// frame, VP8.
	mux.HandleFunc("/video.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><script>
addEventListener('load', () => document.body.insertAdjacentHTML('beforeend', '<video src="/late.webm" muted preload="auto" style="width:160px"></video>'));
</script></body></html>`)
	})
	// WebKitGTK can report a video as ready to play long before it knows its
	// size (hostinger.com). The page plays that part, 7 s late.
	mux.HandleFunc("/video-ready-first.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body style="margin:0"><video style="width:160px;height:150px;display:block"></video><script>
const v = document.querySelector('video');
let size = 0;
Object.defineProperty(v, 'readyState', { get: () => 4 });
Object.defineProperty(v, 'videoWidth', { get: () => size });
setTimeout(() => { size = 16; v.style.height = '240px'; }, 7000);
</script></body></html>`)
	})
	mux.HandleFunc("/late.webm", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second)
		b, _ := base64.StdEncoding.DecodeString(lateVideo)
		http.ServeContent(w, r, "late.webm", time.Time{}, bytes.NewReader(b))
	})
	// Pages override the DOM the injected scripts read (Tasks 87, 88): a form
	// control named "id" shadows the form's id, and its framework back-pointer
	// is a cycle (ui.com); a custom element redefines style (youtube.com's
	// <yt-attributed-string> returns a Symbol); named elements shadow
	// document.title and document.fonts.
	mux.HandleFunc("/hostile.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><title>Hostile</title></head><body>
<form id="real"><input name="id"><input name="tagName"><input name="getAttribute"></form>
<x-styled>custom element text</x-styled>
<form name="title"></form><img name="fonts" alt="">
<script>
for (const i of document.querySelectorAll('input')) { const fiber = { node: i }; fiber.self = fiber; i.__fiber = fiber; }
customElements.define('x-styled', class extends HTMLElement { get style() { return Symbol('style'); } });
</script></body></html>`)
	})
	// Same-tag siblings (change fix-selector-sibling-index): the first div is
	// display: none and the script between the two lists is a SKIP tag, yet
	// both count for nt as they do for :nth-of-type. The shadow root's
	// children and the host's light children are separate lists.
	mux.HandleFunc("/siblings.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>html,body{margin:0}div,p{height:10px}b{display:block;height:10px}</style></head><body>`+
			`<div id="list"><div hidden></div><div></div><script></script><div></div><p></p></div>`+
			`<x-host id="host"><b></b></x-host>`+
			`<script>document.getElementById('host').attachShadow({mode:'open'}).innerHTML='<b></b><b></b><slot></slot>';</script>`+
			`</body></html>`)
	})
	// A class with a non-breaking space (B12): HTML splits class names on
	// ASCII whitespace only, so "a&nbsp;b" is one class and "c" another.
	mux.HandleFunc("/classes.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><style>html,body{margin:0}</style></head><body>`+
			`<main id="m"><button class="a&nbsp;b c">x</button><button class="a b">y</button></main></body></html>`)
	})
	hang := make(chan struct{})
	mux.HandleFunc("/hang", func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-hang:
		case <-r.Context().Done():
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(func() { close(hang); srv.Close() })
	return srv
}

// harness is one engine family, launched once for the whole suite.
type harness struct {
	name    string
	newSess func(t *testing.T, ctx context.Context) drivers.Session
	close   func()
}

// harnesses returns the engines installed on this machine.
func harnesses(t *testing.T) []harness {
	t.Helper()
	var out []harness
	if blink, exe := startBlink(t); blink != nil {
		t.Logf("blink: %s", exe)
		br, err := cdp.Dial(context.Background(), blink.WSURL)
		if err != nil {
			t.Fatalf("dial CDP: %v", err)
		}
		out = append(out, harness{
			name: "blink (cdp)",
			newSess: func(t *testing.T, ctx context.Context) drivers.Session {
				s, err := br.NewSession(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return s
			},
			close: func() { _ = br.Close(); _ = blink.Close(context.Background()) },
		})
	}
	if gecko, exe := startGecko(t); gecko != nil {
		t.Logf("gecko: %s", exe)
		br, err := bidi.Dial(context.Background(), gecko.WSURL)
		if err != nil {
			t.Fatalf("dial BiDi: %v", err)
		}
		out = append(out, harness{
			name: "gecko (bidi)",
			newSess: func(t *testing.T, ctx context.Context) drivers.Session {
				s, err := br.NewSession(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return s
			},
			close: func() {
				_ = br.Close(context.Background())
				_ = gecko.Close(context.Background())
			},
		})
	}
	if h := webkitHarness(t); h != nil {
		out = append(out, *h)
	}
	if h := wpeHarness(t); h != nil {
		out = append(out, *h)
	}
	expectHarnesses(t, out)
	if len(out) == 0 {
		t.Skip("no engine installed: nothing to conform")
	}
	return out
}

// expectHarnesses fails when OMNISNAP_EXPECT_ENGINES (CI: what the runner
// image ships, e.g. "blink,gecko") names an engine that did not start: a
// missing engine otherwise passes as a skip.
func expectHarnesses(t *testing.T, got []harness) {
	t.Helper()
	want := os.Getenv("OMNISNAP_EXPECT_ENGINES")
	if want == "" {
		return
	}
	for _, name := range strings.Split(want, ",") {
		name = strings.TrimSpace(name)
		found := false
		for _, h := range got {
			if strings.HasPrefix(h.name, name+" ") {
				found = true
			}
		}
		if !found {
			t.Errorf("OMNISNAP_EXPECT_ENGINES has %s, but it did not start on this machine", name)
		}
	}
}

// startBlink tries every candidate until one launches. A broken wrapper earlier
// on PATH (a snap stub named chromium, a browser whose sandbox cannot start)
// must not fail the suite when a working Chrome is installed.
func startBlink(t *testing.T) (*process.Blink, string) {
	t.Helper()
	for _, exe := range candidates(t, "OMNISNAP_CHROME", schema.FamilyBlink, "google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "chrome") {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		b, err := process.StartBlink(ctx, exe, "")
		cancel()
		if err == nil {
			return b, exe
		}
		t.Logf("blink %s: %v (next candidate)", exe, err)
	}
	return nil, ""
}

func startGecko(t *testing.T) (*process.Gecko, string) {
	t.Helper()
	for _, exe := range candidates(t, "OMNISNAP_FIREFOX", schema.FamilyGecko, "firefox", "firefox-esr") {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		g, err := process.StartGecko(ctx, exe, "")
		cancel()
		if err == nil {
			return g, exe
		}
		t.Logf("gecko %s: %v (next candidate)", exe, err)
	}
	return nil, ""
}

// candidates lists every executable of the family: the env var wins, alone;
// else the names on PATH, then what discovery finds. Windows installs browsers
// outside PATH (the registry knows them) and macOS in app bundles, so PATH
// alone found no Blink on either runner (CI run 44658320035).
func candidates(t *testing.T, env string, family schema.Family, names ...string) []string {
	t.Helper()
	if p := os.Getenv(env); p != "" {
		return []string{p}
	}
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			add(p)
		}
	}
	for _, b := range discovered(t) {
		if b.Family == family {
			add(b.Executable)
		}
	}
	return out
}

var discoveredOnce struct {
	sync.Once
	found []discovery.Browser
	err   error
}

// discovered is this machine's browsers, found once for the suite.
func discovered(t *testing.T) []discovery.Browser {
	t.Helper()
	discoveredOnce.Do(func() {
		discoveredOnce.found, discoveredOnce.err = discovery.Find(context.Background(), discovery.Options{})
	})
	if discoveredOnce.err != nil {
		t.Logf("discovery: %v (PATH only)", discoveredOnce.err)
	}
	return discoveredOnce.found
}

func findExecutable(env string, names ...string) string {
	if p := os.Getenv(env); p != "" {
		return p
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// treeShape is the geometry that must agree across engines.
type treeShape struct {
	T  string      `json:"t"`
	ID string      `json:"id,omitempty"`
	B  [4]float64  `json:"b"`
	K  []treeShape `json:"k,omitempty"`
}

func shape(n schema.Node) treeShape {
	s := treeShape{T: n.T, ID: n.ID, B: n.B}
	for _, k := range n.K {
		s.K = append(s.K, shape(k))
	}
	return s
}

// positionTree is the part of a node that the sibling-position case checks.
type positionTree struct {
	T  string         `json:"t"`
	ID string         `json:"id,omitempty"`
	NT int            `json:"nt,omitempty"`
	SR schema.Flag    `json:"sr,omitempty"`
	K  []positionTree `json:"k,omitempty"`
}

func positions(n schema.Node) positionTree {
	p := positionTree{T: n.T, ID: n.ID, NT: n.NT, SR: n.SR}
	for _, k := range n.K {
		p.K = append(p.K, positions(k))
	}
	return p
}

func TestConformance(t *testing.T) {
	srv := conformanceServer(t)
	before := runtime.NumGoroutine()
	hs := harnesses(t)
	for _, h := range hs {
		t.Run(h.name, func(t *testing.T) {
			t.Run("viewport is exactly 1280x800", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				vp, err := s.SetViewport(ctx, 1280, 800, 1)
				if err != nil {
					t.Fatal(err)
				}
				if vp.Width != 1280 || vp.Height != 800 || vp.DPR != 1 {
					t.Errorf("SetViewport = %+v; want 1280x800 @1", vp)
				}
			})
			// Backlog B58: Chrome's stayed paused for good.
			t.Run("a service worker starts and serves the page", func(t *testing.T) {
				if strings.HasPrefix(h.name, "safari") {
					t.Skip("not checked in Safari")
				}
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/sw/"); err != nil {
					t.Fatal(err)
				}
				got, err := s.Evaluate(ctx, `Promise.race([window.fromWorker, new Promise((r) => setTimeout(() => r('no answer in 20 s'), 20000))])`)
				if err != nil {
					t.Fatal(err)
				}
				if want := "written by the worker"; got != want {
					t.Errorf("the page got %q; want %q", got, want)
				}
			})
			t.Run("pages see the light theme", func(t *testing.T) {
				if strings.HasPrefix(h.name, "safari") {
					t.Skip("safaridriver has no way to set the theme (SPEC-capture)")
				}
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				for _, path := range []string{"/theme.html", "/theme-redirect.html"} {
					if err := s.Navigate(ctx, srv.URL+path); err != nil {
						t.Fatal(err)
					}
					got, err := s.Evaluate(ctx, `window.themes`)
					if err != nil {
						t.Fatal(err)
					}
					if want := "page light, frame light"; got != want {
						t.Errorf("%s: %q; want %q", path, got, want)
					}
				}
			})
			t.Run("the full-page screenshot matches the page as measured", func(t *testing.T) {
				for _, name := range []string{"window", "capture", "observer", "added", "smooth", "sticky", "fading"} {
					t.Run(name, func(t *testing.T) {
						ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
						defer cancel()
						s := h.newSess(t, ctx)
						defer closeSession(t, s)
						if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
							t.Fatal(err)
						}
						if err := s.Navigate(ctx, srv.URL+"/scroll-"+name+".html"); err != nil {
							t.Fatal(err)
						}
						const height = 100 + 10*500
						raw, err := paintedShot(h, s)(ctx, drivers.Rect{Width: 1280, Height: height})
						if err != nil {
							t.Fatal(err)
						}
						img, err := png.Decode(bytes.NewReader(raw))
						if err != nil {
							t.Fatal(err)
						}
						// The first row of every run of red or blue at mid width.
						want := []string{"red 1"}
						for i := range 10 {
							want = append(want, fmt.Sprintf("blue %d", 100+500*i))
						}
						var got []string
						prev := ""
						for y := range img.Bounds().Dy() {
							r, g, b, _ := img.At(640, y).RGBA()
							c := ""
							switch {
							case r > 0xc000 && g < 0x4000 && b < 0x4000:
								c = "red"
							case b > 0xc000 && r < 0x4000 && g < 0x4000:
								c = "blue"
							}
							if c != "" && c != prev {
								got = append(got, fmt.Sprintf("%s %d", c, y))
							}
							prev = c
						}
						if fmt.Sprint(got) != fmt.Sprint(want) {
							t.Errorf("marks at %v\nwant %v", got, want)
						}
						left, err := s.Evaluate(ctx, `document.querySelectorAll('[data-omnisnap-fixed], [style]').length + ' ' + typeof window.__omnisnapHold + ' ' + typeof window.__omnisnapHideFixed + ' ' + scrollY`)
						if err != nil || left != "0 undefined undefined 0" {
							t.Errorf("left in the page: %q, %v; want nothing, at the top", left, err)
						}
					})
				}
			})
			t.Run("stabilize.js scrolls past every section", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
					t.Fatal(err)
				}
				if err := s.Navigate(ctx, srv.URL+"/reveal.html"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Evaluate(ctx, inject.Stabilize); err != nil {
					t.Fatal(err)
				}
				got, err := s.Evaluate(ctx, `document.querySelectorAll('section:not(.seen)').length + ' hidden, at ' + scrollY`)
				if err != nil || got != "0 hidden, at 0" {
					t.Errorf("after settling: %q, %v; want every section seen, at the top", got, err)
				}
			})
			t.Run("stabilize.js waits for a video's size", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/video.html"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Evaluate(ctx, inject.Stabilize); err != nil {
					t.Fatal(err)
				}
				// A browser without the codec reports an error instead.
				got, err := s.Evaluate(ctx, `(() => { const v = document.querySelector('video'); return v.error ? 'no codec' : 'height ' + v.offsetHeight; })()`)
				if err != nil {
					t.Fatal(err)
				}
				if got == "no codec" {
					t.Skip("this browser cannot play VP8")
				}
				if got != "height 240" {
					t.Errorf("after settling: %q; want the video's own height", got)
				}
			})
			t.Run("stabilize.js waits for the size of a video that says it is ready", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/video-ready-first.html"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Evaluate(ctx, inject.Stabilize); err != nil {
					t.Fatal(err)
				}
				got, err := s.Evaluate(ctx, `String(document.querySelector('video').offsetHeight)`)
				if err != nil {
					t.Fatal(err)
				}
				if got != "240" {
					t.Errorf("after settling the video is %s px tall; want 240", got)
				}
			})
			t.Run("only what moves by itself is marked", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/moving.html"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Evaluate(ctx, inject.Stabilize); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, inject.Extract)
				if err != nil {
					t.Fatal(err)
				}
				var c schema.Capture
				if err := json.Unmarshal([]byte(raw), &c); err != nil {
					t.Fatal(err)
				}
				var marked []string
				var walk func(n schema.Node)
				walk = func(n schema.Node) {
					if n.MV {
						marked = append(marked, n.T+"#"+n.ID)
					}
					for _, k := range n.K {
						walk(k)
					}
				}
				walk(c.Root)
				if fmt.Sprint(marked) != "[div#moving]" {
					t.Errorf("marked %v; want only div#moving", marked)
				}
			})
			t.Run("extract.js gives the same geometry tree", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
					t.Fatal(err)
				}
				if err := s.Navigate(ctx, srv.URL+"/fixed.html"); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, inject.Extract)
				if err != nil {
					t.Fatal(err)
				}
				var c schema.Capture
				if err := json.Unmarshal([]byte(raw), &c); err != nil {
					t.Fatalf("extract.js: %v", err)
				}
				got, _ := json.Marshal(shape(c.Root))
				// The page is layout-neutral: the three fixed boxes must be in
				// the same places, with the same nesting.
				// Both engines must produce this: the three boxes at their
				// exact positions, and the same ignored elements (no head, no
				// text). A driver that drops or moves a box fails the suite.
				want := `{"t":"html","b":[0,0,1280,0],"k":[{"t":"body","b":[0,0,1280,0],"k":[{"t":"div","id":"a","b":[10,20,200,100]},{"t":"div","id":"b","b":[250,20,120,300]},{"t":"div","id":"c","b":[10,400,360,40]}]}]}`
				if string(got) != want {
					t.Errorf("extract.js tree:\n%s\nwant\n%s", got, want)
				}
			})
			t.Run("extract.js counts same-tag siblings as CSS does", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/siblings.html"); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, inject.Extract)
				if err != nil {
					t.Fatal(err)
				}
				var c schema.Capture
				if err := json.Unmarshal([]byte(raw), &c); err != nil {
					t.Fatalf("extract.js: %v", err)
				}
				if len(c.Root.K) != 1 {
					t.Fatalf("root has %d children; want body only", len(c.Root.K))
				}
				got, _ := json.Marshal(positions(c.Root.K[0]))
				// The rendered divs are the 2nd and 3rd of three; p and the
				// host are unique. Under the shadow host every child records
				// its position in its own list: the shadow's b, b and slot,
				// then the light b, 1st of its kind among the light children.
				// The shadow's children carry sr, the light b does not.
				want := `{"t":"body","k":[{"t":"div","id":"list","k":[{"t":"div","nt":2},{"t":"div","nt":3},{"t":"p"}]},{"t":"x-host","id":"host","k":[{"t":"b","nt":1,"sr":1},{"t":"b","nt":2,"sr":1},{"t":"slot","nt":1,"sr":1},{"t":"b","nt":1}]}]}`
				if string(got) != want {
					t.Errorf("positions:\n%s\nwant\n%s", got, want)
				}
				// The light child's selector, built from the capture as reports
				// build it, selects that child in this engine.
				body := c.Root.K[0]
				if len(body.K) != 2 || len(body.K[1].K) != 4 {
					t.Fatalf("unexpected tree %s", got)
				}
				host := body.K[1]
				sel := selector.Segment(&body.K[1], body.K) + " > " + selector.Segment(&host.K[3], host.K)
				same, err := s.Evaluate(ctx, `document.querySelector(`+strconv.Quote(sel)+`) === document.getElementById('host').firstElementChild`)
				if err != nil || same != "true" {
					t.Errorf("%s selects the light child: %q, %v; want true", sel, same, err)
				}
				// A shadow child's selector, built as reports build it, names
				// the host: querySelector cannot reach into the shadow tree.
				chain := []*schema.Node{&c.Root, &body, &host, &host.K[0]}
				shadowSel := selector.Path(len(chain)-1,
					func(i int) (int, bool) { return i - 1, i > 0 },
					func(i int) *schema.Node { return chain[i] })
				if shadowSel != "x-host#host" {
					t.Errorf("the shadow child's selector is %q; want x-host#host", shadowSel)
				}
				same, err = s.Evaluate(ctx, `document.querySelector(`+strconv.Quote(shadowSel)+`) === document.getElementById('host')`)
				if err != nil || same != "true" {
					t.Errorf("%s selects the host: %q, %v; want true", shadowSel, same, err)
				}
			})
			t.Run("extract.js splits classes on ASCII whitespace only", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/classes.html"); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, inject.Extract)
				if err != nil {
					t.Fatal(err)
				}
				var c schema.Capture
				if err := json.Unmarshal([]byte(raw), &c); err != nil {
					t.Fatalf("extract.js: %v", err)
				}
				if len(c.Root.K) != 1 || len(c.Root.K[0].K) != 1 || len(c.Root.K[0].K[0].K) != 2 {
					t.Fatalf("unexpected tree %s", raw)
				}
				main := c.Root.K[0].K[0]
				if got, want := main.K[0].C, "a\u00a0b c"; got != want {
					t.Errorf("class = %q; want %q", got, want)
				}
				if got, want := main.K[1].C, "a b"; got != want {
					t.Errorf("class = %q; want %q", got, want)
				}
				// The selector built from the capture selects that button.
				sel := selector.Segment(&main, c.Root.K[0].K) + " > " + selector.Segment(&main.K[0], main.K)
				if want := "main#m > button.a\\a0 b.c:nth-of-type(1)"; sel != want {
					t.Errorf("selector = %q; want %q", sel, want)
				}
				same, err := s.Evaluate(ctx, `document.querySelector(`+strconv.Quote(sel)+`) === document.querySelector('button')`)
				if err != nil || same != "true" {
					t.Errorf("%s selects the first button: %q, %v; want true", sel, same, err)
				}
			})
			t.Run("the scripts survive a page that overrides the DOM", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if err := s.Navigate(ctx, srv.URL+"/hostile.html"); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, inject.Extract)
				if err != nil {
					t.Fatalf("extract on a clobbered page: %v", err)
				}
				var got struct {
					Meta struct {
						Title string `json:"title"`
					} `json:"meta"`
					Root json.RawMessage `json:"root"`
				}
				if err := json.Unmarshal([]byte(raw), &got); err != nil {
					t.Fatalf("extract output: %v", err)
				}
				if got.Meta.Title != "Hostile" {
					t.Errorf("meta.title = %q; want the document's title, not the form named title", got.Meta.Title)
				}
				if !strings.Contains(string(got.Root), `"id":"real"`) {
					t.Errorf("the form's id is not its attribute: %s", got.Root)
				}
				if _, err := s.Evaluate(ctx, inject.Probes); err != nil {
					t.Fatal(err)
				}
				applied, err := s.Evaluate(ctx, `window.__omnisnapProbe.apply("lh")`)
				if err != nil {
					t.Fatalf("line-height probe on a page whose element redefines style: %v", err)
				}
				if !strings.Contains(applied, `"lineHeightsPinned":`) {
					t.Errorf("probe result %s", applied)
				}
				if _, err := s.Evaluate(ctx, `window.__omnisnapProbe.revert()`); err != nil {
					t.Fatal(err)
				}
			})
			t.Run("full-page screenshot is docW x docH", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
					t.Fatal(err)
				}
				if err := s.Navigate(ctx, srv.URL+"/tall.html"); err != nil {
					t.Fatal(err)
				}
				raw, err := s.Evaluate(ctx, "JSON.stringify([document.documentElement.scrollWidth, document.documentElement.scrollHeight])")
				if err != nil {
					t.Fatal(err)
				}
				var doc [2]float64
				_ = json.Unmarshal([]byte(raw), &doc)
				shot, err := s.Screenshot(ctx, drivers.Rect{Width: doc[0], Height: doc[1]})
				if err != nil {
					t.Fatal(err)
				}
				img, err := png.Decode(bytes.NewReader(shot))
				if err != nil {
					t.Fatal(err)
				}
				if img.Bounds().Dx() != int(doc[0]) || img.Bounds().Dy() != int(doc[1]) {
					t.Errorf("screenshot %v; want %vx%v", img.Bounds(), doc[0], doc[1])
				}
			})
			t.Run("the full-page screenshot does not resize the page", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
					t.Fatal(err)
				}
				if err := s.Navigate(ctx, srv.URL+"/window-size.html"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Evaluate(ctx, "seen.length = 0"); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Screenshot(ctx, drivers.Rect{Width: 1280, Height: 5000}); err != nil {
					t.Fatal(err)
				}
				// Two frames later any late event has arrived; page scripts run again.
				got, err := s.Evaluate(ctx, "new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(JSON.stringify(seen)))))")
				if err != nil {
					t.Fatal(err)
				}
				if got != "[]" {
					t.Errorf("the page saw %s while its screenshot was taken; want nothing", got)
				}
			})
			t.Run("element screenshots stitch the page with its text", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				es, ok := s.(drivers.ElementScreenshotter)
				if !ok {
					t.Skip("this session has no element screenshots")
				}
				if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
					t.Fatal(err)
				}
				if err := s.Navigate(ctx, srv.URL+"/text.html"); err != nil {
					t.Fatal(err)
				}
				shot, err := es.ElementScreenshot(ctx, drivers.Rect{Width: 1280, Height: 2400})
				if err != nil {
					t.Fatal(err)
				}
				img, err := png.Decode(bytes.NewReader(shot))
				if err != nil {
					t.Fatal(err)
				}
				if b := img.Bounds(); b.Dx() != 1280 || b.Dy() != 2400 {
					t.Fatalf("element screenshot %v; want 1280x2400", b)
				}
				dark := func(x, y int) bool {
					r, g, b, _ := img.At(x, y).RGBA()
					return r>>8 < 96 && g>>8 < 96 && b>>8 < 96
				}
				for band := range 3 {
					top := 800 * band
					// The bar: dark at x = 200*band + 50, rows top..top+19, and
					// nowhere else in that row; white below it.
					for other := range 3 {
						if got := dark(200*other+50, top+10); got != (other == band) {
							t.Errorf("band %d: dark at x=%d, y=%d is %v: the frames did not stitch in place", band, 200*other+50, top+10, got)
						}
					}
					if dark(200*band+50, top+30) {
						t.Errorf("band %d: the bar runs past y=%d", band, top+20)
					}
					// The text: some dark pixels in its two lines (y top+20..top+220).
					n := 0
					for y := top + 25; y < top+215; y++ {
						for x := 40; x < 900; x++ {
							if dark(x, y) {
								n++
							}
						}
					}
					if n < 1000 {
						t.Errorf("band %d: %d dark pixels in the text; the element screenshot painted no text", band, n)
					}
				}
			})
			t.Run("typed errors", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				if _, err := s.Evaluate(ctx, "nope()"); !errors.Is(err, drivers.ErrScript) || !strings.Contains(err.Error(), "nope") {
					t.Errorf("script error = %v; want ErrScript with the page's message", err)
				}
				if s.Capabilities().NavigationErrors {
					closed := closedPort(t)
					if err := s.Navigate(ctx, closed); !errors.Is(err, drivers.ErrNavigation) {
						t.Errorf("navigation to %s = %v; want ErrNavigation", closed, err)
					}
				} else {
					// Classic drivers accept the command and render their own
					// error page; the capability says so (SPEC-drivers.md).
					t.Log("navigation errors: not reported by this driver")
				}
				if err := s.Navigate(ctx, srv.URL+"/tall.html"); err != nil {
					t.Fatal(err)
				}
				short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
				defer cancel()
				_, err := s.Evaluate(short, "new Promise(() => {})")
				if !errors.Is(err, drivers.ErrTimeout) && !errors.Is(err, drivers.ErrScript) {
					t.Errorf("hung script = %v; want ErrTimeout (or the driver's script timeout as ErrScript)", err)
				}
			})
			t.Run("capabilities are reported honestly", func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				s := h.newSess(t, ctx)
				defer closeSession(t, s)
				c := s.Capabilities()
				// By protocol, not engine: Safari, WebKitGTK and WPE all speak
				// WebDriver Classic (SPEC-drivers.md), which has no preload,
				// network-idle or full-page screenshot.
				switch {
				case strings.HasSuffix(h.name, "(classic)"):
					if c.Preload || c.NetworkIdle || c.FullPageScreenshot {
						t.Errorf("Classic capabilities = %+v; want all false", c)
					}
				default:
					if !c.Preload || !c.NetworkIdle || !c.FullPageScreenshot {
						t.Errorf("%s capabilities = %+v; want all true", h.name, c)
					}
				}
			})
		})
	}
	// Everything is closed: no goroutine may outlive its browser.
	for _, h := range hs {
		h.close()
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		// The stacks name the leaked goroutine; the count alone does not.
		var stacks bytes.Buffer
		_ = pprof.Lookup("goroutine").WriteTo(&stacks, 1)
		t.Errorf("%d goroutines after Close, %d before (Task 22: no leaks); live goroutines:\n%s", n, before, stacks.String())
	}
}

// closeWedged bounds how long closeSession waits for a session wedged by a
// hung script: WebDriver cannot cancel a script, so a Classic driver runs it
// to the session's script timeout (60 s, SPEC-drivers.md) before it can
// delete the session. The margin covers the driver's own reply.
const closeWedged = 75 * time.Second

func closeSession(t *testing.T, s drivers.Session) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), closeWedged)
	defer cancel()
	// Retry until the driver gives up on the script, so the session ends
	// cleanly. Interrupting it instead (restarting the driver) leaves Safari's
	// automation window open, and that window keeps a connection to the page
	// server: the leak the goroutine check below catches. The harnesses still
	// restart a driver that stays wedged past closeWedged.
	for {
		attempt, stop := context.WithTimeout(ctx, 10*time.Second)
		err := s.Close(attempt)
		stop()
		switch {
		case err == nil:
			return
		case !errors.Is(err, drivers.ErrTimeout):
			t.Errorf("session close: %v", err)
			return
		case ctx.Err() != nil:
			t.Logf("session still wedged after %v: %v", closeWedged, err)
			return
		}
	}
}

func closedPort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return "http://" + addr + "/"
}

// lateVideo is /late.webm (ffmpeg, lavfi color source, libvpx).
const lateVideo = `GkXfo59ChoEBQveBAULygQRC84EIQoKEd2VibUKHgQJChYECGFOAZwEAAAAAAAHTEU2bdLpNu4tTq4QVSalmU6yBoU27i1OrhBZUrmtTrIHGTbuMU6uEElTDZ1OsggEiTbuMU6uEHFO7a1OsggG97AEAAAAAAABZAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAVSalmoCrXsYMPQkBNgIRMYXZmV0GETGF2ZkSJiEBZAAAAAAAAFlSua9euAQAAAAAAAE7XgQFzxYgAAAAAAAAAAZyBACK1nIN1bmSIgQCGhVZfVlA4g4EBI+ODhAX14QDgkLCBELqBGJqBAlWwhFW5gQFV7oEA7AEAAAAAAAACAAASVMNn0HNzzWPAi2PFiAAAAAAAAAABZ8iYRaOHRU5DT0RFUkSHi0xhdmMgbGlidnB4Z8ihRaOIRFVSQVRJT05Eh5MwMDowMDowMC4xMDAwMDAwMDAAH0O2dcHngQCjvIEAAICwAgCdASoQABgAAEcIhYWIhYSIAgICdaoD+AIJwhUA/v9NEv/8WFfxYV/FhX/xYV/8/M7txfzmABxTu2uRu4+zgQC3iveBAfGCAXfwgQM=`
