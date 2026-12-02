//go:build browsers && linux

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
)

// align-specs-with-code task 2.4: with an empty cache, a run that includes
// Brave or Edge warms it first, then captures from the new template. Linux
// only: the empty cache is an XDG_CACHE_HOME of the test's own. It visits
// example.com and wikipedia.org, so it needs the network.
func TestRunAutoWarmsRealBrowsers(t *testing.T) {
	found, err := discovery.Find(context.Background(), discovery.Options{})
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, b := range found {
		have[b.ID] = true
	}
	if !have["chrome"] {
		t.Skip("needs chrome as the baseline")
	}
	srv, err := groundtruth.Start("../../testdata/planted")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	for _, id := range []string{"brave", "edge"} {
		t.Run(id, func(t *testing.T) {
			if !have[id] {
				t.Skipf("%s is not installed", id)
			}
			cache := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", cache)
			out := t.TempDir()
			var stdout, stderr bytes.Buffer
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()
			start := time.Now()
			code := main0(ctx, []string{"omnisnap", srv.URL("01-card-width"), "--engines", "chrome," + id, "--out", out, "--json"}, &stdout, &stderr, defaultEnv())
			wall := time.Since(start)
			if code != ExitOK {
				t.Fatalf("exit %d\nstderr: %s", code, stderr.String())
			}
			var warm []string
			for _, l := range lines(stdout.String()) {
				schematest.Validate(t, "progress", []byte(l))
				var ev schema.WarmEvent
				if json.Unmarshal([]byte(l), &ev) == nil && ev.Type == schema.EventWarm {
					warm = append(warm, string(ev.Status)+" "+ev.Error)
				}
			}
			if len(warm) != 2 || warm[1] != "done " {
				t.Fatalf("warm events %q; want started then done", warm)
			}
			tpl, _ := filepath.Glob(filepath.Join(cache, "omnisnap", "templates", id+"-*"))
			if len(tpl) != 1 {
				t.Fatalf("templates %v; want one %s template", tpl, id)
			}
			t.Logf("%s: warmed and captured in %s (template %s)", id, wall.Round(time.Second), filepath.Base(tpl[0]))
		})
	}
}
