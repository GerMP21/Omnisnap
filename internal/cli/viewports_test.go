package cli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// jobOf parses args as `omnisnap <args>` does and resolves the job.
func jobOf(t *testing.T, args ...string) (*schema.Job, error) {
	t.Helper()
	o, urls, err := parseArgs(args)
	if err != nil {
		return nil, err
	}
	j := jobFromURLs(urls)
	if err := o.apply(j); err != nil {
		return nil, err
	}
	return j, resolve(j)
}

func TestOneViewportKeepsTheSlugs(t *testing.T) {
	j, err := jobOf(t, "https://localhost:3000", "--viewport", "390x844")
	if err != nil {
		t.Fatal(err)
	}
	if want := (schema.Viewport{Width: 390, Height: 844, DeviceScaleFactor: 1}); *j.Viewport != want || j.Viewports != nil {
		t.Fatalf("viewport %+v, viewports %+v", j.Viewport, j.Viewports)
	}
	pages := pagesOf(j)
	if len(pages) != 1 || pages[0].Slug != "localhost-3000" || pages[0].Several {
		t.Fatalf("pages %+v", pages)
	}
}

func TestTwoViewportsGiveASlugEach(t *testing.T) {
	j, err := jobOf(t, "https://localhost:3000", "https://localhost:3000/pricing", "--viewport", "1280x800", "--viewport", "390x844")
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Viewports) != 2 || *j.Viewport != j.Viewports[0] {
		t.Fatalf("viewport %+v, viewports %+v", j.Viewport, j.Viewports)
	}
	var slugs []string
	for _, p := range pagesOf(j) {
		slugs = append(slugs, p.Slug)
		if !p.Several || !slugRe.MatchString(p.Slug) {
			t.Errorf("page %+v", p)
		}
	}
	want := []string{"localhost-3000--1280x800", "localhost-3000--390x844", "localhost-3000-pricing--1280x800", "localhost-3000-pricing--390x844"}
	if !reflect.DeepEqual(slugs, want) {
		t.Fatalf("slugs %v, want %v", slugs, want)
	}
	// resolve accepts its own output unchanged.
	again := *j
	if err := resolve(&again); err != nil || !reflect.DeepEqual(again.Viewports, j.Viewports) {
		t.Fatalf("second resolve: %v, %+v", err, again.Viewports)
	}
}

func TestViewportSuffix(t *testing.T) {
	for vp, want := range map[schema.Viewport]string{
		{Width: 390, Height: 844, DeviceScaleFactor: 1}:   "390x844",
		{Width: 390, Height: 844, DeviceScaleFactor: 3}:   "390x844-3x",
		{Width: 390, Height: 844, DeviceScaleFactor: 1.5}: "390x844-1.5x",
	} {
		if got := viewportName(vp); got != want {
			t.Errorf("%+v: %q, want %q", vp, got, want)
		}
	}
	long := strings.Repeat("a", 99) + "-"
	got := slugAt(long, schema.Viewport{Width: 1280, Height: 800, DeviceScaleFactor: 2})
	if len(got) > 100 || !strings.HasSuffix(got, "--1280x800-2x") || !slugRe.MatchString(got) {
		t.Fatalf("slug %q (%d characters)", got, len(got))
	}
}

func TestBadViewportsAreUsageErrors(t *testing.T) {
	nine := []string{"https://example.com/"}
	for i := 0; i < 9; i++ {
		nine = append(nine, "--viewport", strings.Replace("1280x8N0", "N", string(rune('0'+i)), 1))
	}
	for name, args := range map[string][]string{
		"out of bounds": {"https://example.com/", "--viewport", "3000x800"},
		"twice":         {"https://example.com/", "--viewport", "390x844", "--viewport", "390x844"},
		"nine":          nine,
		"not WxH":       {"https://example.com/", "--viewport", "1280", "--viewport", "390x844"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := jobOf(t, args...); !errors.Is(err, errUsage) {
				t.Fatalf("err %v, want a usage error", err)
			}
		})
	}
}

func TestSlugsMeetingAfterTheSuffix(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("a", 120)
	_, err := jobOf(t, long+"x", long+"y", "--viewport", "1280x800", "--viewport", "390x844")
	if !errors.Is(err, errUsage) || !strings.Contains(err.Error(), "both get the slug") {
		t.Fatalf("err %v, want the two URLs named", err)
	}
}

func TestViewportAndViewportsInOneFile(t *testing.T) {
	dir := t.TempDir()
	job := filepath.Join(dir, "job.json")
	both := `{"pages":[{"url":"https://example.com/"}],"viewport":{"width":1280,"height":800},"viewports":[{"width":390,"height":844}]}`
	if err := os.WriteFile(job, []byte(both), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readJob(job); !errors.Is(err, errUsage) || !strings.Contains(err.Error(), "give one") {
		t.Fatalf("job file: %v", err)
	}
	inProject(t, map[string]string{configName: `{"viewport":{"width":1280,"height":800},"viewports":[{"width":390,"height":844}]}`})
	o, _, _ := parseArgs([]string{"https://example.com/"})
	if _, err := applyConfig(o, jobFromURLs([]string{"https://example.com/"})); !errors.Is(err, errUsage) || !strings.Contains(err.Error(), "give one") {
		t.Fatalf("config file: %v", err)
	}
}

func TestViewportFlagReplacesTheJobsList(t *testing.T) {
	j := &schema.Job{Pages: []schema.PageRef{{URL: "https://example.com/"}},
		Viewports: []schema.Viewport{{Width: 390, Height: 844}, {Width: 768, Height: 1024}}}
	o, _, _ := parseArgs([]string{"--viewport", "1440x900"})
	if err := o.apply(j); err != nil {
		t.Fatal(err)
	}
	if err := resolve(j); err != nil {
		t.Fatal(err)
	}
	if j.Viewports != nil || j.Viewport.Width != 1440 {
		t.Fatalf("viewport %+v, viewports %+v", j.Viewport, j.Viewports)
	}
}

// A run at two viewports captures each page at both, in the same browsers,
// and writes one slug directory and one result per engine for each (page,
// viewport); --resume skips the finished ones.
func TestRunAtTwoViewports(t *testing.T) {
	m := &fakeMachine{browsers: []discovery.Browser{blink("chromium"), gecko("firefox")}}
	out := filepath.Join(t.TempDir(), "out")
	args := []string{"https://example.com/", "https://example.com/b", "--out", out, "--quiet", "--resume",
		"--viewport", "1280x800", "--viewport", "390x844"}
	if code, _, stderr := run(t, m, args...); code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	slugs := []string{"example.com--1280x800", "example.com--390x844", "example.com-b--1280x800", "example.com-b--390x844"}
	for _, slug := range slugs {
		if _, err := os.Stat(filepath.Join(out, slug, "chromium-a.json")); err != nil {
			t.Errorf("%s: %v", slug, err)
		}
	}
	if launches := strings.Count(strings.Join(m.log, "\n"), "launch chromium"); launches != 1 {
		t.Errorf("chromium launched %d times; want once for both viewports", launches)
	}
	for _, want := range []string{"chromium 1280x800", "chromium 390x844", "firefox 390x844"} {
		if !slices.Contains(m.sized, want) {
			t.Errorf("viewports set %v; want %q among them", m.sized, want)
		}
	}
	s := readSummary(t, out)
	if len(s.Results) != 4 || len(s.Pages) != 4 || len(s.Job.Viewports) != 2 {
		t.Fatalf("%d results, %d pages, job viewports %+v; want 4, 4, 2", len(s.Results), len(s.Pages), s.Job.Viewports)
	}
	for _, r := range s.Results {
		if r.Viewport == nil || !strings.HasSuffix(r.Page.Slug, "--"+viewportName(*r.Viewport)) {
			t.Errorf("result %s: viewport %+v", r.Page.Slug, r.Viewport)
		}
	}
	// Drop one (page, viewport): the resumed run captures only that one.
	if err := os.RemoveAll(filepath.Join(out, "example.com-b--390x844")); err != nil {
		t.Fatal(err)
	}
	m.navs = nil
	if code, _, stderr := run(t, m, args...); code != ExitOK {
		t.Fatalf("resumed run: exit %d; stderr %s", code, stderr)
	}
	if len(m.navs) != 4 {
		t.Errorf("resumed run navigations %v; want 4 (2 engines x 2 runs of one slug)", m.navs)
	}
}

// One viewport, given or not, keeps the slugs and adds no viewport to the
// results.
func TestRunAtOneViewport(t *testing.T) {
	m := &fakeMachine{browsers: []discovery.Browser{blink("chromium"), gecko("firefox")}}
	out := filepath.Join(t.TempDir(), "out")
	if code, _, stderr := run(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1", "--viewport", "390x844"); code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	s := readSummary(t, out)
	if len(s.Results) != 1 || s.Results[0].Page.Slug != "example.com" || s.Results[0].Viewport != nil || s.Job.Viewports != nil {
		t.Fatalf("results %+v, job viewports %+v", s.Results, s.Job.Viewports)
	}
}
