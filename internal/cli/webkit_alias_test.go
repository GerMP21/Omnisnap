package cli

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// align-specs-with-code group 5: `webkit` names this platform's WebKit.

func planIDs(p *plan) []string {
	var ids []string
	for _, b := range p.engines {
		ids = append(ids, b.ID)
	}
	return ids
}

func TestWebKitAliasResolves(t *testing.T) {
	cases := []struct {
		name    string
		goos    string
		found   []discovery.Browser
		engines []string
		want    []string // planned engines, baseline first
		job     []string // the job's engines after planning
		skipped string   // the reason recorded for webkit, "" for none
	}{
		{"linux prefers webkitgtk", "linux", []discovery.Browser{blink("chrome"), gecko("firefox"), webkit("webkitgtk"), webkit("wpe")},
			[]string{"chrome", "firefox", "webkit"}, []string{"chrome", "firefox", "webkitgtk"}, []string{"chrome", "firefox", "webkitgtk"}, ""},
		{"linux with wpe only", "linux", []discovery.Browser{blink("chrome"), webkit("wpe")},
			[]string{"chrome", "webkit"}, []string{"chrome", "wpe"}, []string{"chrome", "wpe"}, ""},
		{"darwin", "darwin", []discovery.Browser{blink("chrome"), webkit("safari")},
			[]string{"chrome", "webkit"}, []string{"chrome", "safari"}, []string{"chrome", "safari"}, ""},
		{"windows", "windows", []discovery.Browser{blink("chrome"), gecko("firefox")},
			[]string{"chrome", "firefox", "webkit"}, []string{"chrome", "firefox"}, []string{"chrome", "firefox", "webkit"}, "WebKit does not run on Windows"},
		{"linux without webkit", "linux", []discovery.Browser{blink("chrome")},
			[]string{"chrome", "webkit"}, []string{"chrome"}, []string{"chrome", "webkit"}, "no WebKit engine found (looked for webkitgtk, wpe)"},
		{"named twice", "linux", []discovery.Browser{blink("chrome"), webkit("webkitgtk")},
			[]string{"chrome", "webkitgtk", "webkit"}, []string{"chrome", "webkitgtk"}, []string{"chrome", "webkitgtk"}, ""},
		{"no alias leaves the job alone", "linux", []discovery.Browser{blink("chrome"), webkit("wpe")},
			[]string{"chrome", "wpe", "brave"}, []string{"chrome", "wpe"}, []string{"chrome", "wpe", "brave"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j := &schema.Job{Engines: slices.Clone(tc.engines), Output: t.TempDir()}
			p, err := makePlan(j, tc.found, tc.goos)
			if err != nil {
				t.Fatal(err)
			}
			if got := planIDs(p); !slices.Equal(got, tc.want) {
				t.Errorf("planned %v; want %v", got, tc.want)
			}
			if !slices.Equal(j.Engines, tc.job) {
				t.Errorf("job engines %v; want %v", j.Engines, tc.job)
			}
			reason := ""
			for _, s := range p.skipped {
				if s.Engine == "webkit" {
					reason = s.Reason
				}
			}
			if !strings.HasPrefix(reason, tc.skipped) || (tc.skipped == "" && reason != "") {
				t.Errorf("webkit skipped with %q; want %q", reason, tc.skipped)
			}
		})
	}
}

// The bundle and the progress stream carry the resolved id, never `webkit`.
func TestWebKitAliasInTheBundle(t *testing.T) {
	ids := webkitIDs(runtime.GOOS)
	if len(ids) == 0 {
		t.Skip("no WebKit engine on this platform")
	}
	want := ids[0]
	m := &fakeMachine{browsers: []discovery.Browser{blink("chrome"), webkit(want)}}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--engines", "chrome,webkit", "--json", "--out", out)
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	sc := bufio.NewScanner(strings.NewReader(stdout))
	for sc.Scan() {
		if strings.Contains(sc.Text(), `"webkit"`) {
			t.Errorf("progress event names webkit: %s", sc.Text())
		}
	}
	slug := slugFromURL("https://example.com/")
	for _, run := range []string{"a", "b"} {
		if _, err := os.Stat(filepath.Join(out, slug, want+"-"+run+".json")); err != nil {
			t.Errorf("capture %s-%s.json: %v", want, run, err)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(out, "*", "webkit-*.json")); len(m) != 0 {
		t.Errorf("captures named webkit: %v", m)
	}
	b, err := os.ReadFile(filepath.Join(out, "summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s schema.Summary
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	// "webkit" is also the WebKit family's name, so check the engine ids.
	if slices.Contains(s.Job.Engines, "webkit") {
		t.Errorf("summary job engines %v name webkit", s.Job.Engines)
	}
	for _, h := range s.Hosts {
		for _, e := range h.Engines {
			if e.ID == "webkit" {
				t.Errorf("host engine named webkit")
			}
		}
	}
	for _, r := range s.Results {
		if r.Engine.Engine != "chrome" && r.Engine.Engine != want {
			t.Errorf("result engine %q", r.Engine.Engine)
		}
	}
	if len(s.Results) == 0 {
		t.Error("no results")
	}
}
