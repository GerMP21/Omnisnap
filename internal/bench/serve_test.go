package bench

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPageHandlerServesOnlyListedPages(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"a.html": "<p>a", "secret.html": "<p>no"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := &Set{Pages: dir, Cases: []Case{{ID: "a", Page: "a.html"}, {ID: "r", Page: "https://example.org/"}}}
	h, err := PageHandler(s)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{"/a.html": 200, "/secret.html": 404, "/../a.html": 404} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s: %d; want %d", path, rec.Code, want)
		}
	}
	s.Cases = append(s.Cases, Case{ID: "x", Page: "../outside.html"})
	if _, err := PageHandler(s); err == nil {
		t.Error("a page outside the directory was accepted")
	}
}
