//go:build browsers

package drivers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/branded"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// surroundings is what a page can read about its visitor.
type surroundings struct {
	Pointer, AnyPointer, Hover, AnyHover bool
	Hovered                              int
	Languages                            []string
	Intl                                 string
	Screen, Viewport                     [2]int
}

const readSurroundings = `JSON.stringify({
  Pointer: matchMedia('(pointer: fine)').matches, AnyPointer: matchMedia('(any-pointer: fine)').matches,
  Hover: matchMedia('(hover: hover)').matches, AnyHover: matchMedia('(any-hover: hover)').matches,
  Hovered: [...document.querySelectorAll('*')].filter((e) => e.matches(':hover') || getComputedStyle(e).color === 'rgb(255, 0, 0)').length,
  Languages: navigator.languages, Intl: Intl.DateTimeFormat().resolvedOptions().locale,
  Screen: [screen.width, screen.height], Viewport: [innerWidth, innerHeight],
})`

// TestConformanceEnvironment: every engine tells a page about the same mouse,
// language and screen, whatever the system's language is
// (align-browser-environment).
func TestConformanceEnvironment(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the browsers follow the system here (SPEC-process.md)")
	}
	var mu sync.Mutex
	accept := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			mu.Lock()
			accept = r.Header.Get("Accept-Language")
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><style>body{margin:0}div{height:200px}*:hover{color:rgb(255,0,0)}</style>`+strings.Repeat(`<div>text</div>`, 10))
	}))
	defer srv.Close()
	for _, lang := range []string{"es_UY.UTF-8", "C.UTF-8"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("LANG", lang)
			t.Setenv("LC_ALL", "")
			t.Setenv("LANGUAGE", "")
			hs := harnesses(t)
			if lang == "C.UTF-8" { // the other Blink browsers, once
				hs = append(hs, otherBlinks(t)...)
			}
			for _, h := range hs {
				t.Run(h.name, func(t *testing.T) {
					defer h.close()
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
					defer cancel()
					s := h.newSess(t, ctx)
					defer closeSession(t, s)
					if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
						t.Fatal(err)
					}
					if err := s.Navigate(ctx, srv.URL+"/"); err != nil {
						t.Fatal(err)
					}
					if _, err := s.Screenshot(ctx, drivers.Rect{Width: 1280, Height: 2000}); err != nil {
						t.Fatal(err)
					}
					raw, err := s.Evaluate(ctx, readSurroundings)
					if err != nil {
						t.Fatal(err)
					}
					var got surroundings
					if err := json.Unmarshal([]byte(raw), &got); err != nil {
						t.Fatal(err)
					}
					wpe := strings.HasPrefix(h.name, "wpe")
					mouse := got.Pointer && got.AnyPointer && got.Hover && got.AnyHover
					noMouse := wpe || strings.HasPrefix(h.name, "webkit") && process.PointerWarning() != ""
					if !mouse && !noMouse {
						t.Errorf("no mouse: %s", raw)
					}
					if got.Hovered != 0 {
						t.Errorf("%d elements are hovered", got.Hovered)
					}
					mu.Lock()
					header := accept
					mu.Unlock()
					if len(got.Languages) == 0 || got.Languages[0] != "en-US" || got.Intl != "en-US" || !strings.HasPrefix(header, "en-US") {
						t.Errorf("languages %v, Intl %s, Accept-Language %q; want en-US", got.Languages, got.Intl, header)
					}
					// WPE has the viewport's screen.
					if got.Viewport != [2]int{1280, 800} || !wpe && got.Screen != [2]int{1920, 1200} {
						t.Errorf("viewport %v on a screen of %v; want 1280x800 on 1920x1200", got.Viewport, got.Screen)
					}
				})
			}
		})
	}
}

// otherBlinks are the installed Blink browsers that harnesses does not start.
func otherBlinks(t *testing.T) []harness {
	t.Helper()
	var out []harness
	for _, br := range discovered(t) {
		if br.Family != schema.FamilyBlink || br.ID == "chrome" {
			continue
		}
		p, err := process.StartBlinkWith(context.Background(), br.Executable, "", process.BlinkOptions{Switches: branded.ScreenSwitches(runtime.GOOS, br.ID)})
		if err != nil {
			t.Logf("%s does not start here: %v", br.ID, err)
			continue
		}
		b, err := cdp.Dial(context.Background(), p.WSURL)
		if err != nil {
			_ = p.Close(context.Background())
			t.Fatal(err)
		}
		out = append(out, harness{
			name: br.ID,
			newSess: func(t *testing.T, ctx context.Context) drivers.Session {
				s, err := b.NewSession(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return s
			},
			close: func() { _ = b.Close(); _ = p.Close(context.Background()) },
		})
	}
	return out
}
