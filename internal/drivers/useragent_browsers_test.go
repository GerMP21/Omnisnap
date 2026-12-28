//go:build browsers

package drivers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// identityPage says what the page can read about its browser.
const identityPage = `(async () => JSON.stringify({
  ua: navigator.userAgent, webdriver: navigator.webdriver, languages: navigator.languages, platform: navigator.platform,
  worker: await window.worker, frames: await window.frameAgents,
  hints: await navigator.userAgentData.getHighEntropyValues(
    ['architecture', 'bitness', 'formFactors', 'fullVersionList', 'model', 'platformVersion', 'uaFullVersion', 'wow64']),
}))()`

type identity struct {
	UA        string          `json:"ua"`
	Worker    string          `json:"worker"`
	Frames    []string        `json:"frames"`
	Webdriver bool            `json:"webdriver"`
	Languages json.RawMessage `json:"languages"`
	Platform  string          `json:"platform"`
	Hints     json.RawMessage `json:"hints"`
}

// TestConformanceBlinkUserAgent compares, for every Blink browser
// installed, a session of the driver with the same browser left alone
// (backlog B56): only the word HeadlessChrome differs, in every request of the
// page, of a frame from another origin and of a dedicated worker, and in
// navigator.userAgent there.
func TestConformanceBlinkUserAgent(t *testing.T) {
	var mu sync.Mutex
	headers := map[string]http.Header{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		headers[r.URL.Path] = r.Header.Clone()
		mu.Unlock()
		_, port, _ := net.SplitHostPort(r.Host)
		switch r.URL.Path {
		case "/page":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<!doctype html><script>
window.frameAgents = new Promise((r) => {
  const got = {};
  addEventListener('message', (e) => { got[e.data[0]] = e.data[1]; if (got.frame && got.inner) r([got.frame, got.inner]); });
});
window.worker = new Promise((r) => { new Worker('/worker.js').onmessage = (e) => r(e.data); });
</script><iframe src="http://localhost:%s/frame"></iframe>`, port)
		case "/worker.js":
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprint(w, `fetch('/from-worker').then(() => postMessage(navigator.userAgent))`)
		case "/frame", "/inner": // the inner one is from the page's own origin again
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<!doctype html><script>top.postMessage([%q, navigator.userAgent], '*')</script>`, r.URL.Path[1:])
			if r.URL.Path == "/frame" {
				fmt.Fprintf(w, `<iframe src="http://127.0.0.1:%s/inner"></iframe>`, port)
			}
		default:
			w.Header().Set("Content-Type", "text/html")
		}
	}))
	defer srv.Close()
	taken := func() map[string]http.Header {
		mu.Lock()
		defer mu.Unlock()
		h := headers
		headers = map[string]http.Header{}
		return h
	}
	tested := 0
	for _, br := range discovered(t) {
		if br.Family != schema.FamilyBlink {
			continue
		}
		t.Run(br.ID, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			p, err := process.StartBlink(ctx, br.Executable, "")
			if err != nil {
				t.Skipf("%s does not start here: %v", br.ID, err)
			}
			defer func() { _ = p.Close(context.Background()) }()
			tested++
			var plain, sent identity
			if err := json.Unmarshal([]byte(rawIdentity(ctx, t, p.WSURL, srv.URL+"/page")), &plain); err != nil {
				t.Fatal(err)
			}
			plainHeaders := taken()
			if !strings.Contains(plain.UA, "HeadlessChrome/") {
				t.Fatalf("%s left alone sends %q: nothing to test", br.ID, plain.UA)
			}
			b, err := cdp.Dial(ctx, p.WSURL)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = b.Close() }()
			s, err := b.NewSession(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer closeSession(t, s)
			if err := s.Navigate(ctx, srv.URL+"/page"); err != nil {
				t.Fatal(err)
			}
			raw, err := s.Evaluate(ctx, identityPage)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(raw), &sent); err != nil {
				t.Fatal(err)
			}
			want := strings.ReplaceAll(plain.UA, "HeadlessChrome/", "Chrome/")
			if sent.UA != want || sent.Worker != want {
				t.Errorf("page %q, worker %q; want %q", sent.UA, sent.Worker, want)
			}
			if !slices.Equal(sent.Frames, []string{want, want}) {
				t.Errorf("a frame from another site and one within it read %q; want %q", sent.Frames, want)
			}
			if string(sent.Hints) != string(plain.Hints) {
				t.Errorf("hints\n  %s\nwant\n  %s", sent.Hints, plain.Hints)
			}
			if !sent.Webdriver {
				t.Error("navigator.webdriver is hidden")
			}
			if string(sent.Languages) != string(plain.Languages) || sent.Platform != plain.Platform {
				t.Errorf("languages %s, platform %s; want %s, %s", sent.Languages, sent.Platform, plain.Languages, plain.Platform)
			}
			got := taken()
			for _, path := range []string{"/page", "/frame", "/inner", "/worker.js", "/from-worker"} {
				if got[path] == nil {
					t.Errorf("no request for %s", path)
					continue
				}
				if ua := got[path].Get("User-Agent"); ua != want {
					t.Errorf("%s: user agent %q", path, ua)
				}
				for _, h := range []string{"Sec-Ch-Ua", "Sec-Ch-Ua-Platform", "Sec-Ch-Ua-Mobile"} {
					if g, w := got[path].Get(h), plainHeaders[path].Get(h); g != w {
						t.Errorf("%s: %s is %q; want %q", path, h, g, w)
					}
				}
			}
		})
	}
	if tested == 0 {
		t.Skip("no Blink browser installed")
	}
}

// rawIdentity opens url in the browser without the driver, which would change
// the user agent, and evaluates identityPage there.
func rawIdentity(ctx context.Context, t *testing.T, wsURL, url string) string {
	t.Helper()
	ws, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ws.CloseNow() }()
	ws.SetReadLimit(-1)
	id := 0
	call := func(session, method string, params, out any) error {
		id++
		msg := map[string]any{"id": id, "method": method, "params": params}
		if session != "" {
			msg["sessionId"] = session
		}
		b, _ := json.Marshal(msg)
		if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
			return err
		}
		for {
			_, b, err := ws.Read(ctx)
			if err != nil {
				return err
			}
			var m struct {
				ID     int             `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  json.RawMessage `json:"error"`
			}
			if err := json.Unmarshal(b, &m); err != nil {
				return err
			}
			if m.ID != id {
				continue
			}
			if m.Error != nil {
				return fmt.Errorf("%s: %s", method, m.Error)
			}
			return json.Unmarshal(m.Result, out)
		}
	}
	var target struct {
		TargetID string `json:"targetId"`
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := call("", "Target.createTarget", map[string]any{"url": url}, &target); err != nil {
		t.Fatal(err)
	}
	if err := call("", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		var out struct {
			Result struct {
				Value string `json:"value"`
			} `json:"result"`
		}
		err := call(attached.SessionID, "Runtime.evaluate", map[string]any{"expression": identityPage, "awaitPromise": true, "returnByValue": true}, &out)
		if err == nil && strings.HasPrefix(out.Result.Value, "{") && strings.Contains(out.Result.Value, `"worker"`) {
			return out.Result.Value
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the page did not answer")
	return ""
}
