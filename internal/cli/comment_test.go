package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

func mergedSummary(t *testing.T) schema.Summary {
	t.Helper()
	vp := schema.Viewport{Width: 1280, Height: 800, DeviceScaleFactor: 1}
	j := schema.Job{Pages: []schema.PageRef{{URL: "https://example.com/", Slug: "home"}}, Viewport: &vp}
	s := schema.NewSummary("1.0.0", j)
	s.Generated = time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	s.Hosts = []schema.Host{
		{Machine: schema.Machine{OS: "linux", Arch: "amd64", ID: "ubuntu"}},
		{Machine: schema.Machine{OS: "darwin", Arch: "arm64", ID: "macos"}},
	}
	mk := func(host, osName, engine string, report int, causes []schema.Cause) schema.Result {
		return schema.Result{
			Host:     schema.Machine{OS: osName, Arch: "amd64", ID: host},
			Page:     schema.ResultPage{Slug: "home", URL: "https://example.com/"},
			Baseline: schema.ResultBaseline{Engine: "chrome", Version: "157"},
			Engine:   schema.ResultEngine{Engine: engine, Family: schema.FamilyBlink, Profile: schema.ProfileFresh},
			Status:   schema.StatusOK, Warnings: []string{}, Stats: schema.Stats{Report: report, Info: 1, MatchRate: 1},
			Causes: causes, Intent: []schema.IntentViolation{},
			Blocked: schema.Sides{Baseline: []string{}, Engine: []string{}},
			Dynamic: schema.Sides{Baseline: []string{}, Engine: []string{}},
			Shots: &schema.Shots{
				Baseline: schema.ShotRef{Src: host + "/home/chrome-a.png", W: 1280, H: 800},
				Engine:   schema.ShotRef{Src: host + "/home/" + engine + "-a.png", W: 1280, H: 800},
			},
		}
	}
	kb := "K9"
	report := []schema.Cause{{
		ID: "x|width|div#target", Tier: schema.TierReport, Title: "Width differs",
		Kinds: []string{"width"}, Consequences: []string{"structural"}, Selector: "div#target",
		Boxes: schema.Boxes{Baseline: &[4]float64{8, 40, 300, 20}}, Delta: schema.Delta{DW: 12}, KB: &kb,
		KBDetail: &schema.KBEntry{ID: "K9", Title: "Width differs", Explanation: "the table is wider", Fix: "table-layout: fixed, or <wbr> breaks"},
		Evidence: schema.Evidence{}, Count: 2, Instances: []string{"div#target", "div#second"},
	}}
	info := []schema.Cause{{
		ID: "y|height|p", Tier: schema.TierInfo, Title: "Height differs",
		Kinds: []string{"height"}, Consequences: []string{}, Selector: "p",
		KB: nil, Evidence: schema.Evidence{}, Count: 1, Instances: []string{"p"},
	}}
	s.Results = []schema.Result{
		mk("macos", "darwin", "safari", 1, report),
		mk("ubuntu", "linux", "firefox", 1, append(append([]schema.Cause{}, report...), info...)),
	}
	s.Pages = []schema.PageTotal{{Slug: "home", URL: "https://example.com/", Report: 2, Info: 1}}
	s.Skipped = []schema.Skipped{{Host: "macos", Engine: "webkitgtk", Reason: "not installed"}}
	return s
}

// Task 80: one comment, identified by its hidden marker. It opens with a
// verdict and a row per page, lists each Report cause once with every browser
// that shows it and where it is, says what could not be checked, and links the
// report.
func TestRenderComment(t *testing.T) {
	s := mergedSummary(t)
	md := RenderComment(s, CommentLinks{Report: "https://ci/report", Run: "https://ci/run"})
	for _, want := range []string{
		commentMarker,
		"## Omnisnap: cross-browser layout check",
		"> [!WARNING]",
		"**1 layout issue on 1 of 1 page checked.**",
		"compared with Chrome on the same machine",
		"| [home](https://example.com/) | ⚠️ 1 issue in Safari on macOS, Firefox on Linux |",
		"### home",
		"**1. Width differs** at `div#target`",
		"**Where:** about 40 px from the top of the page",
		"- **Seen in** (compared with Chrome):\n  - Safari on macOS, Firefox on Linux: 12 px wider\n",
		"**What a visitor sees:** the surrounding layout shifts",
		"**Why:** the table is wider",
		"**Suggested fix:** table-layout: fixed, or &lt;wbr&gt; breaks",
		"**Same cause also affects:** `div#second`",
		"### Not checked",
		"| WebKitGTK on macOS | all pages | skipped: not installed |",
		"[Open the full report](https://ci/report)",
		"[workflow run](https://ci/run)",
		"Report only",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
	// The issue is listed once, not once per browser.
	if n := strings.Count(md, "Width differs"); n != 1 {
		t.Errorf("the issue appears %d times; want once", n)
	}
	// Info causes are counted, not listed.
	if strings.Contains(md, "Height differs") {
		t.Error("an Info cause appears in the PR comment")
	}
	if !strings.Contains(md, "also found 2 differences on this page that are normal browser behaviour") {
		t.Errorf("the Info count is missing:\n%s", md)
	}
	// Internal vocabulary stays in the report.
	for _, jargon := range []string{"comparison(s)", " info", "report cause", "(width)"} {
		if strings.Contains(md, jargon) {
			t.Errorf("comment uses internal wording %q", jargon)
		}
	}
	// One marker only: the Action upserts by it.
	if strings.Count(md, commentMarker) != 1 {
		t.Errorf("%d markers", strings.Count(md, commentMarker))
	}
}

// A failed capture is named in Not checked, and the page row says so (the
// e2e workflows grep for "| capture failed |").
func TestRenderCommentNotChecked(t *testing.T) {
	s := mergedSummary(t)
	s.Results[0].Status = schema.StatusFailed
	s.Results[1].Status = schema.StatusUnreachable
	md := RenderComment(s, CommentLinks{})
	for _, want := range []string{
		"> [!CAUTION]",
		"**Nothing was compared.**",
		"| [home](https://example.com/) | ❌ not checked |",
		"| Safari on macOS | home | capture failed |",
		"| Firefox on Linux | home | page could not be loaded (unreachable, or a bot check) |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
}

// No Report cause anywhere: one clear line, not an empty comment.
func TestRenderCommentClean(t *testing.T) {
	s := mergedSummary(t)
	for i := range s.Results {
		s.Results[i].Causes = nil
	}
	md := RenderComment(s, CommentLinks{})
	for _, want := range []string{"> [!TIP]", "**No layout issues found** on 1 page in 2 browsers.", "✅ no issues in 2 browsers"} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "### home") {
		t.Error("a page with no issues gets its own section")
	}
}

// A page whose engines loaded different states is flagged as unreliable.
func TestRenderCommentDiverged(t *testing.T) {
	s := mergedSummary(t)
	s.Results[0].Status = schema.StatusDiverged
	md := RenderComment(s, CommentLinks{})
	for _, want := range []string{"results may be unreliable", "Safari on macOS loaded a different version of this page"} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
}

func TestDescribeDelta(t *testing.T) {
	for _, c := range []struct {
		d    schema.Delta
		want string
	}{
		{schema.Delta{DW: 12}, "12 px wider"},
		{schema.Delta{DW: -3.4, DH: 40}, "3.4 px narrower, 40 px taller"},
		{schema.Delta{DLn: 2}, "2 more lines"},
		{schema.Delta{DLn: -1, DX: 4, DY: -20}, "1 fewer line, moved 4 px right and 20 px up"},
		{schema.Delta{DW: 0.2}, ""},
	} {
		if got := describeDelta(c.d); got != c.want {
			t.Errorf("describeDelta(%+v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestRenderCommentTruncates(t *testing.T) {
	s := mergedSummary(t)
	// Many pages and causes: the output exceeds the limit.
	for i := range 400 {
		r := s.Results[1]
		r.Page.Slug = "page-" + strings.Repeat("x", i%7) + "-" + string(rune('a'+i%26)) + "-" + itoa(i)
		s.Results = append(s.Results, r)
	}
	md := RenderComment(s, CommentLinks{Report: "https://ci/report", Limit: 2000})
	if len(md) > 2100 {
		t.Errorf("comment is %d bytes; want <= 2100 with the truncation note", len(md))
	}
	if !strings.Contains(md, "truncated") || !strings.Contains(md, "https://ci/report") {
		t.Errorf("truncated comment has no pointer to the report:\n%s", md[len(md)-200:])
	}
	if !strings.Contains(md, commentMarker) {
		t.Error("truncation removed the marker")
	}
}

// A merged summary with no results still explains itself.
func TestRenderCommentEmpty(t *testing.T) {
	s := mergedSummary(t)
	s.Results = nil
	md := RenderComment(s, CommentLinks{})
	if !strings.Contains(md, "Nothing was compared") || !strings.Contains(md, commentMarker) {
		t.Errorf("empty comment:\n%s", md)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// The Action writes `comment <dir> --report-url ...`; flag.Parse stops at the
// first non-flag, so both orders must work.
func TestRunCommentAcceptsEitherOrder(t *testing.T) {
	dir := t.TempDir()
	b, err := json.Marshal(mergedSummary(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--report-url", "https://ci/report", dir},
		{dir, "--report-url", "https://ci/report"},
	} {
		if code := runComment(args); code != ExitOK {
			t.Errorf("%v: exit %d, want %d", args, code, ExitOK)
		}
	}
}

// settle-public-surface-questions group 9: with several viewports each (page,
// viewport) is its own row, and the comment names the viewport next to the
// URL.
func TestRenderCommentTwoViewports(t *testing.T) {
	s := mergedSummary(t)
	narrow := schema.Viewport{Width: 390, Height: 844, DeviceScaleFactor: 3}
	wide := *s.Job.Viewport
	s.Job.Viewports = []schema.Viewport{wide, narrow}
	var results []schema.Result
	for _, vp := range s.Job.Viewports {
		for _, r := range s.Results {
			r.Viewport = &vp
			r.Page.Slug = "home--" + map[int]string{1280: "1280x800", 390: "390x844-3x"}[vp.Width]
			results = append(results, r)
		}
	}
	s.Results = results
	s.Pages = []schema.PageTotal{{Slug: "home--1280x800", URL: "https://example.com/"}, {Slug: "home--390x844-3x", URL: "https://example.com/"}}
	md := RenderComment(s, CommentLinks{})
	for _, want := range []string{
		"| [home--1280x800](https://example.com/) at 1280×800 | ⚠️ 1 issue in",
		"| [home--390x844-3x](https://example.com/) at 390×844 ×3 | ⚠️ 1 issue in",
		"### home--390x844-3x\n\n<https://example.com/> at 390×844 ×3\n",
		"**2 layout issues on 2 of 2 pages checked.**",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
}

// Change dedupe-shadow-tree-output (backlog B15): two Report causes of one
// result with the same title and selector (two elements inside one shadow
// tree, named by their host) are two rows; each still folds with its
// counterpart in the other browser.
func TestRenderCommentTwoCausesInOneComponent(t *testing.T) {
	s := mergedSummary(t)
	card := func(id string, dw float64) schema.Cause {
		return schema.Cause{
			ID: id, Tier: schema.TierReport, Title: "Width differs",
			Kinds: []string{"width"}, Consequences: []string{}, Selector: "main > my-card",
			Delta: schema.Delta{DW: dw}, Evidence: schema.Evidence{}, Count: 1, Instances: []string{"main > my-card"},
		}
	}
	s.Results[0].Causes = []schema.Cause{card("a|width|main > my-card", 12), card("a|width|main > my-card|2", 30)}
	s.Results[1].Causes = []schema.Cause{card("b|width|main > my-card", 12), card("b|width|main > my-card|2", 30)}
	md := RenderComment(s, CommentLinks{})
	for _, want := range []string{
		"**1. Width differs** at `main > my-card`",
		"**2. Width differs** at `main > my-card`",
		"- **Seen in** (compared with Chrome):\n  - Safari on macOS, Firefox on Linux: 12 px wider\n",
		"- **Seen in** (compared with Chrome):\n  - Safari on macOS, Firefox on Linux: 30 px wider\n",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
	if n := strings.Count(md, "Width differs"); n != 2 {
		t.Errorf("the component's causes appear %d times; want 2 (one row per cause):\n%s", n, md)
	}

	// Only one browser has the second cause: the first still folds.
	s.Results[0].Causes = s.Results[0].Causes[:1]
	md = RenderComment(s, CommentLinks{})
	if !strings.Contains(md, "  - Safari on macOS, Firefox on Linux: 12 px wider\n") ||
		!strings.Contains(md, "  - Firefox on Linux: 30 px wider\n") {
		t.Errorf("want the first cause in both browsers and the second in Firefox only:\n%s", md)
	}
}

// Backlog B39 to B44, from the comment on Corrosion-VST run 47356638015: one
// element in several browsers is one issue even when the titles differ, a
// missing element says where it is missing, the overview names browsers in
// one order, a launch failure is one line, the overflow line reads "N more
// issues", and a page on 127.0.0.1 is named by its path, without a dead link.
func TestRenderCommentReadsAsWritten(t *testing.T) {
	s := mergedSummary(t)
	const local = "http://127.0.0.1:8787/wiki/"
	s.Pages = []schema.PageTotal{{Slug: "127.0.0.1-8787-wiki", URL: local}}
	side := func(title string, kinds []string, d schema.Delta) schema.Cause {
		return schema.Cause{
			ID: title, Tier: schema.TierReport, Title: title, Kinds: kinds,
			Consequences: []string{"structural"}, Selector: "div.sidebar",
			Boxes: schema.Boxes{Baseline: &[4]float64{0, 64, 200, 600}}, Delta: d,
			Evidence: schema.Evidence{}, Count: 1, Instances: []string{"div.sidebar"},
		}
	}
	missing := schema.Cause{
		ID: "input", Tier: schema.TierReport, Title: "Only in Chrome", Kinds: []string{"only-in-chrome"},
		Consequences: []string{"presence"}, Selector: "body > input",
		Boxes: schema.Boxes{Baseline: &[4]float64{0, 0, 5, 3}}, Evidence: schema.Evidence{}, Count: 1,
		Instances: []string{"body > input"},
	}
	var extra []schema.Cause
	for i := 0; i < 6; i++ {
		c := side("Width differs", []string{"width"}, schema.Delta{DW: 3})
		c.Selector = "p.n" + string(rune('a'+i))
		c.Instances = []string{c.Selector}
		extra = append(extra, c)
	}
	for i := range s.Results {
		s.Results[i].Page = schema.ResultPage{Slug: "127.0.0.1-8787-wiki", URL: local}
	}
	// Safari's sidebar is only shorter; Firefox's is wider and overflows.
	s.Results[0].Causes = append([]schema.Cause{side("Height differs", []string{"height"}, schema.Delta{DH: -83})}, extra[:3]...)
	s.Results[1].Causes = append([]schema.Cause{
		side("Width differs + Overflows downwards", []string{"width", "overflow-y"}, schema.Delta{DW: 15, DH: -83}),
		missing,
	}, extra...)
	s.Skipped = []schema.Skipped{
		{Host: "ubuntu", Engine: "edge", Reason: "launch failed: process: browser exited before DevTools was ready: [4084:4084:1204/144328.188949:FATAL:sandbox/linux/suid/client/setuid_sandbox_host.cc:172] The SUID sandbox helper binary was found, but is not configured correctly. | [1204/144328.338600:ERROR:third_party/crashpad/crashpad/util/file/file_io_posix.cc:145] open /sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq: No such file or directory (2)"},
		{Host: "ubuntu", Engine: "chromium", Reason: "launch failed: process: browser exited before DevTools was ready:   di: 0000000000000f30  si: 0000000000000f30 | [end of stack trace]"},
		{Host: "macos", Engine: "webkitgtk", Reason: "first line | second line"},
	}
	md := RenderComment(s, CommentLinks{Report: "https://ci/report"})
	for _, want := range []string{
		"| `/wiki/` | ⚠️ 8 issues in Safari on macOS, Firefox on Linux |",
		"### /wiki/\n\n`" + local + "`\n",
		"**1. Height differs + Width differs + Overflows downwards** at `div.sidebar`",
		"  - Safari on macOS: 83 px shorter\n  - Firefox on Linux: 15 px wider, 83 px shorter\n",
		"**Missing in:** Firefox on Linux",
		"**Where:** at the top of the page",
		"…and 3 more issues on this page, in the full report (https://ci/report).",
		"| Edge on Linux | all pages | skipped: launch failed: the browser exited before it was ready (its sandbox could not start; `OMNISNAP_NO_SANDBOX=1` turns the sandbox off) |",
		"| Chromium on Linux | all pages | skipped: launch failed: the browser exited before it was ready |",
		"| WebKitGTK on macOS | all pages | skipped: first line |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("comment missing %q:\n%s", want, md)
		}
	}
	for _, unwanted := range []string{"](" + local, "<" + local + ">", "crashpad", "end of stack trace", "issues more"} {
		if strings.Contains(md, unwanted) {
			t.Errorf("comment has %q:\n%s", unwanted, md)
		}
	}
	if n := strings.Count(md, "at `div.sidebar`"); n != 1 {
		t.Errorf("the sidebar is %d issues; want one", n)
	}

	// Not checked names a local page by its path too: e2e-report.yml greps
	// for "| /bot-wall.html | page could not be loaded".
	s.Results[0].Status = schema.StatusUnreachable
	md = RenderComment(s, CommentLinks{})
	if !strings.Contains(md, "| Safari on macOS | /wiki/ | page could not be loaded (unreachable, or a bot check) |") {
		t.Errorf("Not checked does not name the local page by its path:\n%s", md)
	}
}

// Two local pages with one path (two ports) keep their slugs.
func TestNamePagesKeepsSlugsThatWouldClash(t *testing.T) {
	pages := []*pageView{
		{slug: "a", url: "http://127.0.0.1:8000/"},
		{slug: "b", url: "http://localhost:9000/"},
		{slug: "c", url: "http://[::1]:8000/docs/?lang=es"},
		{slug: "d", url: "https://example.com/pricing"},
	}
	namePages(pages)
	for i, want := range []string{"a", "b", "/docs/?lang=es", "d"} {
		if pages[i].name != want {
			t.Errorf("page %s named %q; want %q", pages[i].slug, pages[i].name, want)
		}
	}
	if pages[3].local {
		t.Error("example.com is not local")
	}
}
