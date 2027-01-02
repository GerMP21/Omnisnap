//go:build browsers

package drivers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/drivers"
)

// paintedShot is the session's full-page screenshot, except in Safari: on
// macOS runner VMs its window leaves out what the page draws outside its own
// layers (backlog B17), so it takes the element screenshots a capture falls
// back to. Tests of fixed elements, which the window does draw, call
// Screenshot.
func paintedShot(h harness, s drivers.Session) func(context.Context, drivers.Rect) ([]byte, error) {
	if es, ok := s.(drivers.ElementScreenshotter); ok && strings.HasPrefix(h.name, "safari") {
		return es.ElementScreenshot
	}
	return s.Screenshot
}

// fullPage settles the page at url and takes its full-page picture with shot.
func fullPage(ctx context.Context, t *testing.T, s drivers.Session, shot func(context.Context, drivers.Rect) ([]byte, error), url string) image.Image {
	t.Helper()
	if _, err := s.SetViewport(ctx, 1280, 800, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.Navigate(ctx, url); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Evaluate(ctx, inject.Stabilize); err != nil {
		t.Fatal(err)
	}
	raw, err := s.Evaluate(ctx, `JSON.stringify([
  Math.max(document.documentElement.scrollWidth, document.body.scrollWidth, innerWidth),
  Math.max(document.documentElement.scrollHeight, document.body.scrollHeight)])`)
	if err != nil {
		t.Fatal(err)
	}
	var size [2]float64
	if err := json.Unmarshal([]byte(raw), &size); err != nil {
		t.Fatal(err)
	}
	b, err := shot(ctx, drivers.Rect{Width: size[0], Height: size[1]})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// paint names what a pixel shows: the red of the test pages, no picture, or
// something else.
func paint(img image.Image, x, y int) string {
	if !(image.Point{X: x, Y: y}).In(img.Bounds()) {
		return "outside"
	}
	r, g, _, a := img.At(x, y).RGBA()
	switch {
	case a == 0:
		return "none"
	case r>>8 > 200 && g>>8 < 60:
		return "red"
	}
	return "other"
}

// TestConformancePictures: what a screen showed stays in the full-page
// picture, and what no screen showed is transparent
// (mark-uncaptured-picture-areas).
func TestConformancePictures(t *testing.T) {
	const page = `<!doctype html><style>body{margin:0;background:#fff}#f{background:#f00;height:60px}%s</style><div id="c"></div><div id="f"></div>`
	bodies := map[string]string{
		"/bar":     `body{height:1000px}#f{position:fixed;left:0;right:0;bottom:0}`,
		"/middle":  `body{height:1000px}#f{position:fixed;left:0;right:0;top:300px}`,
		"/lock":    `html,body{height:100%;overflow:hidden}#c{height:2400px}#f{position:fixed;left:0;right:0;top:0}`,
		"/wide":    `body{height:1600px}#f{position:absolute;left:1400px;top:100px;width:200px}`,
		"/regular": `body{height:2000px}#f{position:absolute;left:0;top:1500px;width:200px}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, page, bodies[r.URL.Path])
	}))
	defer srv.Close()
	for _, h := range harnesses(t) {
		t.Run(h.name, func(t *testing.T) {
			defer h.close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			s := h.newSess(t, ctx)
			defer closeSession(t, s)
			expect := func(name string, img image.Image, want map[image.Point][]string) {
				t.Helper()
				for p, colours := range want {
					got := paint(img, p.X, p.Y)
					ok := false
					for _, c := range colours {
						ok = ok || got == c
					}
					if !ok {
						t.Errorf("%s: %v is %q; want one of %v (picture %v)", name, p, got, colours, img.Bounds())
					}
				}
			}
			red, page := []string{"red"}, []string{"other"}
			expect("/bar", fullPage(ctx, t, s, s.Screenshot, srv.URL+"/bar"), map[image.Point][]string{
				{X: 100, Y: 735}: page, {X: 100, Y: 745}: red, {X: 100, Y: 795}: red, {X: 100, Y: 805}: page, {X: 100, Y: 995}: page,
			})
			expect("/middle", fullPage(ctx, t, s, s.Screenshot, srv.URL+"/middle"), map[image.Point][]string{
				{X: 100, Y: 295}: page, {X: 100, Y: 330}: red, {X: 100, Y: 530}: page, {X: 100, Y: 995}: page,
			})
			// An engine that photographs the document itself has a picture
			// below too.
			expect("/lock", fullPage(ctx, t, s, s.Screenshot, srv.URL+"/lock"), map[image.Point][]string{
				{X: 100, Y: 30}: red, {X: 100, Y: 100}: page, {X: 100, Y: 795}: page, {X: 100, Y: 830}: {"none", "other", "outside"},
			})
			wide := fullPage(ctx, t, s, s.Screenshot, srv.URL+"/wide")
			if wide.Bounds().Dx() != 1600 {
				t.Errorf("/wide: %v; want 1600 px wide", wide.Bounds())
			}
			expect("/wide", wide, map[image.Point][]string{
				{X: 1270, Y: 130}: page, {X: 1270, Y: 1590}: page, {X: 1450, Y: 130}: {"red", "none"},
			})
			regular := fullPage(ctx, t, s, paintedShot(h, s), srv.URL+"/regular")
			expect("/regular", regular, map[image.Point][]string{{X: 100, Y: 1530}: red, {X: 100, Y: 1470}: page})
			if o, ok := regular.(interface{ Opaque() bool }); ok && !o.Opaque() {
				t.Error("/regular: an ordinary page has transparent pixels")
			}
		})
	}
}
