//go:build browsers

package drivers_test

import (
	"context"
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
)

// Pages that used to be captured in some engines only
// (capture-through-dialogs-and-csp).
const (
	dialogsPage = `<!doctype html><body><script>
alert('hello');
document.body.textContent = 'answers ' + confirm('sure?') + ' ' + prompt('name?');
addEventListener('load', () => setTimeout(() => { alert('late'); document.body.textContent += ' late'; }, 300));
addEventListener('beforeunload', (e) => { e.preventDefault(); e.returnValue = 'stay'; });
</script></body>`

	// The inline style is the page's own, and the policy blocks it.
	strictPage = `<!doctype html><html><head><link rel="stylesheet" href="/strict.css">
<style>p{margin-left:77px}</style></head><body><header></header><p>text in a font</p><div id="grows"></div><script>
window.own = [new CSSStyleSheet(), new CSSStyleSheet()];
document.adoptedStyleSheets = own;
const grows = document.getElementById('grows');
grows.style.height = '50px';
addEventListener('scroll', () => { grows.style.height = scrollY > 0 ? '400px' : '50px'; });
</script></body></html>`
	strictCSS = `body{margin:0;height:2400px;background:#fff}p{position:absolute;top:200px;margin:0;font:20px serif}
header{position:fixed;top:0;left:0;right:0;height:60px;background:#f00}
#grows{position:absolute;top:1000px;left:0;width:300px;background:#f00}`
)

func TestConformancePages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/dialogs":
			fmt.Fprint(w, dialogsPage)
		case "/strict":
			w.Header().Set("Content-Security-Policy", "style-src 'self'")
			fmt.Fprint(w, strictPage)
		case "/strict.css":
			w.Header().Set("Content-Type", "text/css")
			fmt.Fprint(w, strictCSS)
		default:
			fmt.Fprint(w, `<!doctype html><title>plain</title><p id="part">text</p>`)
		}
	}))
	defer srv.Close()
	for _, h := range harnesses(t) {
		t.Run(h.name, func(t *testing.T) {
			defer h.close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			s := h.newSess(t, ctx)
			defer closeSession(t, s)
			value := func(t *testing.T, expr string) string {
				t.Helper()
				got, err := s.Evaluate(ctx, expr)
				if err != nil {
					t.Fatalf("%s: %v", expr, err)
				}
				return got
			}
			open := func(t *testing.T, path string) {
				t.Helper()
				c, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()
				if err := s.Navigate(c, srv.URL+path); err != nil {
					t.Fatal(err)
				}
			}
			t.Run("dialogs are dismissed", func(t *testing.T) {
				open(t, "/dialogs")
				time.Sleep(time.Second)
				if got := value(t, `document.body.textContent`); got != "answers false null late" {
					t.Errorf("the page shows %q", got)
				}
				open(t, "/")
				if got := value(t, `document.title`); got != "plain" {
					t.Errorf("after a page that asks to stay, the tab shows %q", got)
				}
			})
			t.Run("an address that differs in its fragment is loaded", func(t *testing.T) {
				for _, path := range []string{"/#part", "/#part", "/#/other"} {
					open(t, path)
					if got := value(t, `typeof window.seen + ' ' + location.hash + ' ' + (window.seen = 'yes')`); got != "undefined "+path[1:]+" yes" {
						t.Errorf("%s: %q; want a page loaded from the start", path, got)
					}
				}
			})
			t.Run("a strict policy does not stop the styles", func(t *testing.T) {
				img := fullPage(ctx, t, s, s.Screenshot, srv.URL+"/strict")
				for p, want := range map[image.Point]string{
					{X: 640, Y: 30}: "red", {X: 640, Y: 830}: "other", {X: 640, Y: 1630}: "other", // the header, once
					{X: 100, Y: 1025}: "red", {X: 100, Y: 1200}: "other", // the element as measured
				} {
					if got := paint(img, p.X, p.Y); got != want {
						t.Errorf("%v is %q; want %q", p, got, want)
					}
				}
				if got := value(t, `document.getElementById('grows').getAttribute('style') + ' ' + document.getElementById('grows').offsetHeight`); got != "height: 50px; 50" {
					t.Errorf("the page's inline style afterwards: %q", got)
				}
				if got := value(t, `String(getComputedStyle(document.documentElement).scrollbarWidth)`); got != "none" && got != "undefined" {
					t.Errorf("scrollbar-width is %q", got)
				}
				const font = `getComputedStyle(document.querySelector('p')).fontFamily`
				const sheets = `[document.adoptedStyleSheets.length, own.map((s) => document.adoptedStyleSheets.indexOf(s))].join()`
				before := value(t, font+` + ' ' + `+sheets)
				if !strings.HasSuffix(before, " 3,0,1") {
					t.Errorf("the sheets are %q; want the page's two, first, and one of Omnisnap's", before)
				}
				value(t, inject.Probes)
				value(t, `window.__omnisnapProbe.apply('font')`)
				if got := value(t, font); !strings.Contains(got, "Noto Sans Mono") {
					t.Errorf("under the font probe the text has %q", got)
				}
				value(t, `window.__omnisnapProbe.revert()`)
				if got := value(t, font+` + ' ' + `+sheets); got != before {
					t.Errorf("after the probe %q; want %q", got, before)
				}
				if got := value(t, `getComputedStyle(document.querySelector('p')).marginLeft`); got != "0px" {
					t.Errorf("the page's blocked style applies: margin-left %s", got)
				}
			})
		})
	}
}
