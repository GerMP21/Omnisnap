//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/cli"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

const (
	// capture-through-dialogs-and-csp: a dialog used to cost Chrome or
	// WebKitGTK the page.
	alertPage = `<!doctype html><title>dialogs</title><body><script>
alert('welcome');
document.body.innerHTML = '<h1 id="built">' + (confirm('sure?') ? 'yes' : 'no') + '</h1><p>built after the dialogs</p>';
addEventListener('load', () => setTimeout(() => alert('late'), 300));
</script></body>`
	// align-browser-environment: Chrome and WebKitGTK used to say that they
	// have a touch screen, or no pointer at all.
	touchPage = `<!doctype html><title>pointer</title><style>
a { display: block; width: 200px; height: 30px; background: #06c } @media (pointer: coarse), (pointer: none) { a { width: 300px } }
@media (hover: none) { p { display: none } }
</style><body><h1>Heading</h1><p id="tip">Move over the link to see more.</p><a id="link" href="#">link</a></body>`
)

// TestPlantedProductPages runs the product on pages that the engines used to
// capture differently.
func TestPlantedProductPages(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e capture suite")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, map[string]string{"/alert": alertPage, "/touch": touchPage}[r.URL.Path])
	}))
	defer srv.Close()
	var ids []string
	baseline := ""
	for _, b := range installed(t) {
		switch b.ID {
		case "chrome", "chromium":
			if baseline != "" {
				continue
			}
			baseline = b.ID
		case "firefox", "webkitgtk", "wpe":
		default:
			continue
		}
		ids = append(ids, b.ID)
	}
	if baseline == "" || len(ids) < 2 {
		t.Skip("needs Chromium and another engine")
	}
	out := filepath.Join(t.TempDir(), "out")
	job, _ := json.Marshal(map[string]any{
		"pages":   []map[string]string{{"url": srv.URL + "/alert", "slug": "alert"}, {"url": srv.URL + "/touch", "slug": "touch"}},
		"engines": ids, "baseline": baseline, "output": out,
	})
	jobFile := filepath.Join(t.TempDir(), "job.json")
	if err := os.WriteFile(jobFile, job, 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := cli.Main([]string{"omnisnap", "run", jobFile, "--json", "--allow-small-pages"}, &stdout, &stderr); code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	for _, slug := range []string{"alert", "touch"} {
		if _, err := os.Stat(filepath.Join(out, slug, "failed.json")); err == nil {
			t.Errorf("%s is reported unreachable", slug)
		}
		caps := map[string][2]*schema.Capture{}
		for _, id := range ids {
			c, err := bench.ReadCapture(filepath.Join(out, slug, id+"-a.json"))
			if err != nil {
				t.Errorf("%s in %s: %v", slug, id, err)
				continue
			}
			caps[id] = [2]*schema.Capture{c, nil}
		}
		for _, id := range ids {
			if slug == "alert" || id == baseline || id == "wpe" || id == "webkitgtk" && process.PointerWarning() != "" {
				continue // WPE has no pointer (backlog B62)
			}
			if caps[baseline][0] == nil || caps[id][0] == nil {
				continue
			}
			dir := filepath.Join(out, slug)
			_, pair := bench.Compare(dir, dir, slug, baseline, id, caps[baseline][0], nil, caps[id][0], nil, caps)
			for _, c := range pair.Causes {
				t.Errorf("%s in %s: %s %v; want no cause", slug, id, c.Selector, c.Kinds)
			}
		}
	}
	for _, id := range ids {
		b, _ := os.ReadFile(filepath.Join(out, "alert", id+"-a.json"))
		if !bytes.Contains(b, []byte(`"id":"built"`)) {
			t.Errorf("%s: the page lacks what it built after the dialogs", id)
		}
	}
}
