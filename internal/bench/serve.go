package bench

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Remote reports a case whose page is a URL, captured where it lives.
func (c Case) Remote() bool {
	return strings.HasPrefix(c.Page, "http://") || strings.HasPrefix(c.Page, "https://")
}

// PageHandler serves a set's local pages from its pages directory, at
// /<page>. Pages are read once, up front, and only the pages the cases name
// are reachable: nothing else in the directory, or outside it, is served.
func PageHandler(s *Set) (http.Handler, error) {
	pages := map[string][]byte{}
	for _, c := range s.Cases {
		if c.Remote() {
			continue
		}
		if s.Pages == "" {
			return nil, fmt.Errorf("bench: case %q: a local page, and the set names no pages directory", c.ID)
		}
		name := filepath.ToSlash(filepath.Clean(c.Page))
		if strings.HasPrefix(name, "../") || filepath.IsAbs(c.Page) {
			return nil, fmt.Errorf("bench: case %q: page %q is outside the pages directory", c.ID, c.Page)
		}
		b, err := os.ReadFile(filepath.Join(s.Pages, name))
		if err != nil {
			return nil, fmt.Errorf("bench: case %q: %w", c.ID, err)
		}
		pages["/"+name] = b
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType(r.URL.Path))
		_, _ = w.Write(b)
	}), nil
}

func contentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	}
	return "application/octet-stream"
}
